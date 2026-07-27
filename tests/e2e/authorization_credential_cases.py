"""Run direct Agent2 authorization credential denial smoke cases."""

from __future__ import annotations

import argparse
import asyncio
import base64
import json
import sys
from dataclasses import dataclass
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any

ROOT_DIR = Path(__file__).resolve().parents[2]
if str(ROOT_DIR) not in sys.path:
    sys.path.insert(0, str(ROOT_DIR))

from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec
from google.protobuf.json_format import MessageToDict

from a2a.types import Task, TaskState

from agents.common.a2a_client import send_a2a_text
from agents.common.authorization_credential import (
    CREDENTIAL_ISSUER,
    CREDENTIAL_VERSION,
    REASON_AUTHORIZATION_ACTION_DENIED,
    REASON_AUTHORIZATION_DATA_DENIED,
    REASON_AUTHORIZATION_EXPIRED,
    REASON_AUTHORIZATION_FORGED,
    REASON_AUTHORIZATION_REQUIRED,
    REASON_AUTHORIZATION_TOOL_DENIED,
)
from agents.common.constants import (
    ACTION_QUERY_SALARY,
    AGENT_FINANCE,
    AGENT_RESEARCH,
    AUTHORIZATION_CREDENTIAL_METADATA,
    SALARY_DATA_RESOURCE,
    TOOL_SALARY_QUERY,
)
from agents.common.protocol import response_text


@dataclass(frozen=True)
class SmokeCase:
    """描述一个 Agent2 授权凭证拒绝路径。"""

    name: str
    metadata: dict[str, str]
    expected_reason: str


def parse_args() -> argparse.Namespace:
    """解析直接访问 Agent2 的授权凭证 smoke 参数。"""
    parser = argparse.ArgumentParser(description="Run authorization credential denial smoke cases.")
    parser.add_argument("--agent2-url", default="http://127.0.0.1:9002")
    parser.add_argument("--authorization-store", default="certs/development/authorization")
    return parser.parse_args()


async def main_async() -> None:
    """执行所有拒绝用例并输出不含凭证材料的 JSON 摘要。"""
    args = parse_args()
    private_key = _load_private_key(Path(args.authorization_store) / "authorization.key.pem")
    cases = _build_cases(private_key)

    summaries = []
    failures = []
    for case in cases:
        response = await send_a2a_text(args.agent2_url, "查询我的工资", case.metadata)
        summary = _summarize_response(case.name, response)
        summaries.append(summary)
        if summary["state"] != "TASK_STATE_FAILED" or summary["reason"] != case.expected_reason:
            failures.append(
                {
                    "case": case.name,
                    "expected_reason": case.expected_reason,
                    "actual": summary,
                }
            )

    print(json.dumps({"cases": summaries}, ensure_ascii=False, indent=2, sort_keys=True))
    if failures:
        raise RuntimeError(json.dumps({"failures": failures}, ensure_ascii=False, sort_keys=True))


def _build_cases(private_key) -> list[SmokeCase]:
    """构造缺失、伪造、过期、工具、动作和数据范围不匹配的拒绝用例。"""
    valid_token = _build_token(private_key, employee_id="E1001")
    expired_token = _build_token(private_key, employee_id="E1001", expires_delta=timedelta(minutes=-1))
    tool_mismatch_token = _build_token(private_key, employee_id="E1001", allowed_tools=["other_tool"])
    action_mismatch_token = _build_token(private_key, employee_id="E1001", allowed_actions=["other_action"])

    return [
        SmokeCase("missing_credential", _metadata(), REASON_AUTHORIZATION_REQUIRED),
        SmokeCase("forged_credential", _metadata(_forge_token(valid_token)), REASON_AUTHORIZATION_FORGED),
        SmokeCase("expired_credential", _metadata(expired_token), REASON_AUTHORIZATION_EXPIRED),
        SmokeCase("tool_mismatch", _metadata(tool_mismatch_token), REASON_AUTHORIZATION_TOOL_DENIED),
        SmokeCase("action_mismatch", _metadata(action_mismatch_token), REASON_AUTHORIZATION_ACTION_DENIED),
        SmokeCase(
            "data_scope_mismatch",
            _metadata(valid_token, target_employee_id="E1002"),
            REASON_AUTHORIZATION_DATA_DENIED,
        ),
    ]


def _metadata(token: str = "", *, target_employee_id: str = "E1001") -> dict[str, str]:
    """构造直接调用财务 Agent2 的工资查询 metadata。"""
    metadata = {
        "source_agent_id": AGENT_RESEARCH,
        "source_employee_id": "E1001",
        "target_agent_id": AGENT_FINANCE,
        "target_employee_id": target_employee_id,
        "action": ACTION_QUERY_SALARY,
    }
    if token:
        metadata[AUTHORIZATION_CREDENTIAL_METADATA] = token
    return metadata


def _load_private_key(path: Path):
    """读取本地开发授权中心私钥，仅用于构造负向 smoke token。"""
    key = serialization.load_pem_private_key(path.read_bytes(), password=None)
    if not isinstance(key, ec.EllipticCurvePrivateKey):
        raise RuntimeError("authorization private key is not ECDSA")
    return key


def _build_token(
    private_key,
    *,
    employee_id: str,
    expires_delta: timedelta = timedelta(minutes=5),
    allowed_tools: list[str] | None = None,
    allowed_actions: list[str] | None = None,
) -> str:
    """用本地开发授权私钥签发一个指定声明的 smoke token。"""
    now = datetime.now(UTC)
    payload = {
        "version": CREDENTIAL_VERSION,
        "issuer": CREDENTIAL_ISSUER,
        "subject_agent_id": AGENT_RESEARCH,
        "target_agent_id": AGENT_FINANCE,
        "allowed_tools": allowed_tools or [TOOL_SALARY_QUERY],
        "allowed_actions": allowed_actions or [ACTION_QUERY_SALARY],
        "data_scopes": [{"resource": SALARY_DATA_RESOURCE, "employee_ids": [employee_id]}],
        "issued_at": now.isoformat().replace("+00:00", "Z"),
        "expires_at": (now + expires_delta).isoformat().replace("+00:00", "Z"),
        "jti": "authz-smoke",
        "signature_algorithm": "ES256",
    }
    payload_bytes = json.dumps(payload, ensure_ascii=False, separators=(",", ":"), sort_keys=True).encode("utf-8")
    signature = private_key.sign(payload_bytes, ec.ECDSA(hashes.SHA256()))
    return ".".join((CREDENTIAL_VERSION, _b64encode(payload_bytes), _b64encode(signature)))


def _forge_token(token: str) -> str:
    """修改签名文本并保持 token 结构合法，用于触发伪造凭证拒绝。"""
    parts = token.split(".")
    if len(parts) != 3:
        raise RuntimeError("unexpected token format")
    signature = parts[2]
    replacement = "A" if signature[0] != "A" else "B"
    parts[2] = replacement + signature[1:]
    return ".".join(parts)


def _b64encode(data: bytes) -> str:
    """编码为无填充 base64url 文本。"""
    return base64.urlsafe_b64encode(data).decode("ascii").rstrip("=")


def _summarize_response(case_name: str, response: Any) -> dict[str, Any]:
    """提取 A2A 响应的任务状态、拒绝原因和文本摘要。"""
    task = _response_task(response)
    metadata: dict[str, Any] = {}
    if task.status.HasField("message") and task.status.message.metadata:
        metadata = MessageToDict(task.status.message.metadata, preserving_proto_field_name=True)
    return {
        "case": case_name,
        "state": TaskState.Name(task.status.state),
        "decision": metadata.get("decision", ""),
        "reason": metadata.get("reason", ""),
        "text": response_text(response),
    }


def _response_task(response: Any) -> Task:
    """从 A2A SDK 返回值中取得最终 Task。"""
    if isinstance(response, Task):
        return response
    if hasattr(response, "HasField") and response.HasField("task"):
        return response.task
    raise RuntimeError("A2A response does not contain a task")


def main() -> None:
    """运行授权凭证拒绝路径 smoke。"""
    asyncio.run(main_async())


if __name__ == "__main__":
    main()
