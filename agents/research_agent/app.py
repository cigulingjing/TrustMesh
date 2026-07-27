"""R&D Agent1 exposed as an A2A service."""

from __future__ import annotations

import argparse
import base64
from collections.abc import Awaitable, Callable
from pathlib import Path
from typing import Any

import uvicorn

from a2a.helpers.proto_helpers import new_task_from_user_message, new_text_part
from a2a.server.agent_execution import AgentExecutor, RequestContext
from a2a.server.events import EventQueue
from a2a.server.tasks import TaskUpdater
from a2a.types import TaskState

from agents.common.a2a_client import send_a2a_text
from agents.common.config import load_local_config
from agents.common.constants import (
    ACTION_QUERY_SALARY,
    ACTION_ISSUE_AUTHORIZATION_CREDENTIAL,
    AGENT_CERTIFICATE_METADATA,
    AGENT_FINANCE,
    AGENT_RESEARCH,
    AUTHORIZATION_CREDENTIAL_METADATA,
    AUTHORIZATION_OPERATION_METADATA,
    DEFAULT_AUTHORIZATION_URL,
    DEFAULT_FINANCE_URL,
    DEFAULT_RESEARCH_URL,
    TOOL_SALARY_QUERY,
)
from agents.common.model import build_adk_agent
from agents.common.protocol import (
    build_agent_card,
    build_skill,
    merge_metadata,
    response_text,
)
from agents.common.service import build_a2a_app


DownstreamSender = Callable[[str, str, dict[str, Any]], Awaitable[Any]]
CredentialRequester = Callable[[dict[str, Any]], Awaitable[str]]


def create_adk_agent(config_path: str = "configs/config.yaml"):
    """创建研发部门 Agent 的 ADK 模型实例。"""
    config = load_local_config(config_path)
    return build_adk_agent(
        name="agent1_research",
        description="R&D Agent that represents an employee and delegates finance collaboration.",
        instruction=(
            "You represent the R&D requester. Preserve explicit metadata for "
            "authorization. Never reveal API keys, private keys, or raw "
            "configuration values."
        ),
        config=config,
    )


def create_agent_card(base_url: str = DEFAULT_RESEARCH_URL):
    """构造研发部门 Agent 暴露给 A2A 调用方的能力卡片。"""
    return build_agent_card(
        name="Agent1 研发部门智能体",
        description="代表研发人员发起跨部门协作请求，并通过 A2A 调用财务 Agent。",
        url=base_url,
        skills=[
            build_skill(
                skill_id="query_own_salary",
                name="查询本人工资",
                description="通过财务部门 Agent2 查询研发人员本人工资情况。",
                tags=["rd", "finance-collaboration", "a2a"],
                examples=["查询我的工资"],
            )
        ],
    )


class ResearchAgentExecutor(AgentExecutor):
    """处理研发 Agent 的工资查询委托和可选授权凭证申请。"""

    def __init__(
        self,
        finance_url: str = DEFAULT_FINANCE_URL,
        config_path: str = "configs/config.yaml",
        sender: DownstreamSender = send_a2a_text,
        request_authorization_credential: bool = False,
        authorization_url: str = DEFAULT_AUTHORIZATION_URL,
        agent_cert_path: str = "",
        credential_requester: CredentialRequester | None = None,
    ):
        self.finance_url = finance_url
        self.sender = sender
        self.request_authorization_credential = request_authorization_credential
        self.authorization_url = authorization_url
        self.agent_cert_path = agent_cert_path
        self.credential_requester = credential_requester or self._request_authorization_credential
        self.adk_agent = create_adk_agent(config_path)

    async def execute(self, context: RequestContext, event_queue: EventQueue) -> None:
        """接收上游请求，必要时申请授权凭证，并转发给财务 Agent。"""
        await event_queue.enqueue_event(new_task_from_user_message(context.message))
        updater = TaskUpdater(event_queue, context.task_id, context.context_id)
        await updater.start_work(updater.new_agent_message([new_text_part("Processing request...")]))

        metadata = merge_metadata(context.message, context.metadata)
        metadata.setdefault("source_agent_id", AGENT_RESEARCH)
        metadata.setdefault("target_agent_id", AGENT_FINANCE)
        metadata.setdefault("action", ACTION_QUERY_SALARY)
        missing = _missing_metadata(metadata)
        if missing:
            await updater.failed(
                updater.new_agent_message(
                    [new_text_part("Agent1 拒绝请求：metadata_required")],
                    metadata={"decision": "deny", "reason": "metadata_required", "missing": ",".join(missing)},
                )
            )
            return

        safe_metadata = {
            "source_agent_id": metadata["source_agent_id"],
            "source_employee_id": metadata["source_employee_id"],
            "target_agent_id": metadata["target_agent_id"],
            "target_employee_id": metadata["target_employee_id"],
            "action": metadata["action"],
        }
        if trace_id := metadata.get("trace_id"):
            safe_metadata["trace_id"] = trace_id

        if self.request_authorization_credential:
            try:
                safe_metadata[AUTHORIZATION_CREDENTIAL_METADATA] = await self.credential_requester(safe_metadata)
            except Exception as exc:
                await updater.failed(
                    updater.new_agent_message(
                        [new_text_part("Agent1 申请授权凭证失败：" + str(exc))],
                        metadata={
                            "decision": "deny",
                            "reason": "authorization_credential_issue_failed",
                            "detail": str(exc),
                        },
                    )
                )
                return

        try:
            downstream = await self.sender(
                self.finance_url,
                context.get_user_input() or "查询我的工资",
                safe_metadata,
            )
        except Exception as exc:
            await updater.failed(
                updater.new_agent_message(
                    [new_text_part("Agent1 调用财务 Agent2 失败：" + str(exc))],
                    metadata={"decision": "deny", "reason": "downstream_a2a_error"},
                )
            )
            return

        text = response_text(downstream)
        task = downstream.task if hasattr(downstream, "HasField") and downstream.HasField("task") else None
        if task is not None and task.status.state == TaskState.TASK_STATE_COMPLETED:
            await updater.complete(
                updater.new_agent_message(
                    [new_text_part("Agent1 已完成跨部门工资查询。Agent2 返回：" + text)],
                    metadata={"decision": "allow", "downstream_agent_id": AGENT_FINANCE},
                )
            )
            return

        await updater.failed(
            updater.new_agent_message(
                [new_text_part("Agent1 调用财务 Agent2 失败。Agent2 返回：" + text)],
                metadata={"decision": "deny", "downstream_agent_id": AGENT_FINANCE},
            )
        )

    async def cancel(self, context: RequestContext, event_queue: EventQueue) -> None:
        """取消正在处理的 A2A 任务。"""
        updater = TaskUpdater(event_queue, context.task_id, context.context_id)
        await updater.cancel(updater.new_agent_message([new_text_part("Task canceled.")]))

    async def _request_authorization_credential(self, metadata: dict[str, Any]) -> str:
        """向授权中心 A2A RPC 申请当前工资查询所需的短期凭证。"""
        if not self.agent_cert_path:
            raise RuntimeError("agent certificate path is required for authorization credential request")
        cert_bytes = Path(self.agent_cert_path).read_bytes()
        request_metadata = {
            AUTHORIZATION_OPERATION_METADATA: ACTION_ISSUE_AUTHORIZATION_CREDENTIAL,
            "subject_agent_id": metadata["source_agent_id"],
            "target_agent_id": metadata["target_agent_id"],
            "target_tool": TOOL_SALARY_QUERY,
            "action": metadata["action"],
            "target_employee_id": metadata["target_employee_id"],
            AGENT_CERTIFICATE_METADATA: base64.b64encode(cert_bytes).decode("ascii"),
        }
        response = await send_a2a_text(self.authorization_url, "申请授权凭证", request_metadata)
        response_metadata = _response_metadata(response)
        credential = str(response_metadata.get(AUTHORIZATION_CREDENTIAL_METADATA) or "")
        if not credential:
            reason = str(response_metadata.get("reason") or "authorization_credential_missing")
            raise RuntimeError(reason)
        return credential


def create_app(
    base_url: str = DEFAULT_RESEARCH_URL,
    finance_url: str = DEFAULT_FINANCE_URL,
    config_path: str = "configs/config.yaml",
    sender: DownstreamSender = send_a2a_text,
    request_authorization_credential: bool = False,
    authorization_url: str = DEFAULT_AUTHORIZATION_URL,
    agent_cert_path: str = "",
    credential_requester: CredentialRequester | None = None,
):
    """构建研发 Agent 的 ASGI 应用。"""
    return build_a2a_app(
        create_agent_card(base_url),
        ResearchAgentExecutor(
            finance_url=finance_url,
            config_path=config_path,
            sender=sender,
            request_authorization_credential=request_authorization_credential,
            authorization_url=authorization_url,
            agent_cert_path=agent_cert_path,
            credential_requester=credential_requester,
        ),
    )


def _missing_metadata(metadata: dict[str, Any]) -> list[str]:
    """返回工资查询委托所缺少的必需 metadata 字段。"""
    required = [
        "source_agent_id",
        "source_employee_id",
        "target_agent_id",
        "target_employee_id",
        "action",
    ]
    return [key for key in required if not metadata.get(key)]


def _response_metadata(response: Any) -> dict[str, Any]:
    """从 A2A SDK 响应中提取最终任务消息 metadata。"""
    task = response.task if hasattr(response, "HasField") and response.HasField("task") else response
    if getattr(task, "status", None) is not None and task.status.HasField("message"):
        return dict(task.status.message.metadata or {})
    return {}


def main() -> None:
    """解析命令行参数并启动研发部门 A2A 服务。"""
    parser = argparse.ArgumentParser(description="Run TrustMesh R&D Agent1.")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", default=9001, type=int)
    parser.add_argument("--finance-url", default=DEFAULT_FINANCE_URL)
    parser.add_argument("--authorization-url", default=DEFAULT_AUTHORIZATION_URL)
    parser.add_argument("--agent-cert", default="")
    parser.add_argument("--request-authorization-credential", action="store_true")
    parser.add_argument("--config", default="configs/config.yaml")
    args = parser.parse_args()

    base_url = f"http://{args.host}:{args.port}"
    uvicorn.run(
        create_app(
            base_url,
            args.finance_url,
            args.config,
            request_authorization_credential=args.request_authorization_credential,
            authorization_url=args.authorization_url,
            agent_cert_path=args.agent_cert,
        ),
        host=args.host,
        port=args.port,
    )


if __name__ == "__main__":
    main()
