"""Finance Agent2 exposed as an A2A service."""

from __future__ import annotations

import argparse
from typing import Any

import uvicorn

from a2a.helpers.proto_helpers import new_task_from_user_message, new_text_part
from a2a.server.agent_execution import AgentExecutor, RequestContext
from a2a.server.events import EventQueue
from a2a.server.tasks import TaskUpdater
from a2a.types import TaskState

from agents.common.config import load_local_config
from agents.common.authorization_credential import AuthorizationCredentialVerifier
from agents.common.constants import (
    ACTION_QUERY_SALARY,
    AGENT_FINANCE,
    DEFAULT_FINANCE_URL,
    TOOL_SALARY_QUERY,
)
from agents.common.model import build_adk_agent
from agents.common.protocol import build_agent_card, build_skill, merge_metadata
from agents.common.salary import query_salary
from agents.common.service import build_a2a_app


def create_adk_agent(config_path: str = "configs/config.yaml"):
    """创建财务部门 Agent 的 ADK 模型实例。"""
    config = load_local_config(config_path)
    return build_adk_agent(
        name="agent2_finance",
        description="Finance department Agent that encapsulates salary query capability.",
        instruction=(
            "You represent the finance department. Salary authorization is enforced "
            "by deterministic tool logic. Never reveal API keys, private keys, or "
            "raw configuration values."
        ),
        config=config,
    )


def create_agent_card(base_url: str = DEFAULT_FINANCE_URL):
    """构造财务部门 Agent 暴露给 A2A 调用方的能力卡片。"""
    return build_agent_card(
        name="Agent2 财务部门智能体",
        description="封装财务部门工资查询能力，原始工资数据不离开财务域。",
        url=base_url,
        skills=[
            build_skill(
                skill_id=TOOL_SALARY_QUERY,
                name="工资查询",
                description="根据授权上下文查询员工本人工资汇总。",
                tags=["finance", "salary", "data-isolation"],
                examples=["查询我的工资", "查询 E1001 的工资"],
            )
        ],
    )


class FinanceAgentExecutor(AgentExecutor):
    """处理财务工资查询，并在开启时验证授权中心签发的凭证。"""

    def __init__(
        self,
        config_path: str = "configs/config.yaml",
        require_authorization_credential: bool = False,
        authorization_public_key: str = "",
    ):
        self.adk_agent = create_adk_agent(config_path)
        self.credential_verifier: AuthorizationCredentialVerifier | None = None
        if require_authorization_credential:
            if not authorization_public_key:
                raise RuntimeError("authorization public key path is required")
            self.credential_verifier = AuthorizationCredentialVerifier(authorization_public_key)

    async def execute(self, context: RequestContext, event_queue: EventQueue) -> None:
        """执行工资查询前先校验必需 metadata 和可选授权凭证。"""
        await event_queue.enqueue_event(new_task_from_user_message(context.message))
        updater = TaskUpdater(event_queue, context.task_id, context.context_id)
        await updater.start_work(updater.new_agent_message([new_text_part("Processing request...")]))

        metadata = merge_metadata(context.message, context.metadata)
        required_error = _required_metadata_error(metadata)
        if required_error:
            await updater.failed(
                updater.new_agent_message(
                    [new_text_part("工资查询被拒绝：" + required_error)],
                    metadata={"decision": "deny", "reason": required_error},
                )
            )
            return

        if self.credential_verifier is not None:
            verification = self.credential_verifier.verify_salary_query(metadata)
            if not verification.valid:
                await updater.failed(
                    updater.new_agent_message(
                        [new_text_part("工资查询被拒绝：" + verification.reason)],
                        metadata={"decision": "deny", "reason": verification.reason},
                    )
                )
                return

        allowed, result, result_metadata = query_salary(
            source_employee_id=str(metadata["source_employee_id"]),
            target_employee_id=str(metadata["target_employee_id"]),
        )
        message = updater.new_agent_message(
            [new_text_part(result if allowed else "工资查询被拒绝：" + result)],
            metadata=result_metadata,
        )
        if allowed:
            await updater.complete(message)
        else:
            await updater.failed(message)

    async def cancel(self, context: RequestContext, event_queue: EventQueue) -> None:
        """取消正在处理的 A2A 任务。"""
        updater = TaskUpdater(event_queue, context.task_id, context.context_id)
        await updater.cancel(updater.new_agent_message([new_text_part("Task canceled.")]))


def create_app(
    base_url: str = DEFAULT_FINANCE_URL,
    config_path: str = "configs/config.yaml",
    require_authorization_credential: bool = False,
    authorization_public_key: str = "",
):
    """构建财务 Agent 的 ASGI 应用。"""
    return build_a2a_app(
        create_agent_card(base_url),
        FinanceAgentExecutor(
            config_path,
            require_authorization_credential=require_authorization_credential,
            authorization_public_key=authorization_public_key,
        ),
    )


def _required_metadata_error(metadata: dict[str, Any]) -> str:
    """返回工资查询请求中首个稳定的拒绝原因。"""
    required = (
        "source_agent_id",
        "source_employee_id",
        "target_agent_id",
        "target_employee_id",
        "action",
    )
    if any(not metadata.get(key) for key in required):
        return "metadata_required"
    if metadata.get("target_agent_id") != AGENT_FINANCE:
        return "target_agent_mismatch"
    if metadata.get("action") != ACTION_QUERY_SALARY:
        return "unsupported_action"
    return ""


def main() -> None:
    """解析命令行参数并启动财务部门 A2A 服务。"""
    parser = argparse.ArgumentParser(description="Run TrustMesh finance Agent2.")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", default=9002, type=int)
    parser.add_argument("--config", default="configs/config.yaml")
    parser.add_argument("--require-authorization-credential", action="store_true")
    parser.add_argument("--authorization-public-key", default="")
    args = parser.parse_args()

    base_url = f"http://{args.host}:{args.port}"
    uvicorn.run(
        create_app(
            base_url,
            args.config,
            require_authorization_credential=args.require_authorization_credential,
            authorization_public_key=args.authorization_public_key,
        ),
        host=args.host,
        port=args.port,
    )


if __name__ == "__main__":
    main()
