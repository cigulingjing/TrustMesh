"""R&D Agent1 exposed as an A2A service."""

from __future__ import annotations

import argparse
from collections.abc import Awaitable, Callable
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
    AGENT_FINANCE,
    AGENT_RESEARCH,
    DEFAULT_FINANCE_URL,
    DEFAULT_RESEARCH_URL,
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


def create_adk_agent(config_path: str = "configs/config.yaml"):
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
    def __init__(
        self,
        finance_url: str = DEFAULT_FINANCE_URL,
        config_path: str = "configs/config.yaml",
        sender: DownstreamSender = send_a2a_text,
    ):
        self.finance_url = finance_url
        self.sender = sender
        self.adk_agent = create_adk_agent(config_path)

    async def execute(self, context: RequestContext, event_queue: EventQueue) -> None:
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
        updater = TaskUpdater(event_queue, context.task_id, context.context_id)
        await updater.cancel(updater.new_agent_message([new_text_part("Task canceled.")]))


def create_app(
    base_url: str = DEFAULT_RESEARCH_URL,
    finance_url: str = DEFAULT_FINANCE_URL,
    config_path: str = "configs/config.yaml",
    sender: DownstreamSender = send_a2a_text,
):
    return build_a2a_app(
        create_agent_card(base_url),
        ResearchAgentExecutor(finance_url=finance_url, config_path=config_path, sender=sender),
    )


def _missing_metadata(metadata: dict[str, Any]) -> list[str]:
    required = [
        "source_agent_id",
        "source_employee_id",
        "target_agent_id",
        "target_employee_id",
        "action",
    ]
    return [key for key in required if not metadata.get(key)]


def main() -> None:
    parser = argparse.ArgumentParser(description="Run TrustMesh R&D Agent1.")
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", default=9001, type=int)
    parser.add_argument("--finance-url", default=DEFAULT_FINANCE_URL)
    parser.add_argument("--config", default="configs/config.yaml")
    args = parser.parse_args()

    base_url = f"http://{args.host}:{args.port}"
    uvicorn.run(
        create_app(base_url, args.finance_url, args.config),
        host=args.host,
        port=args.port,
    )


if __name__ == "__main__":
    main()
