"""One-shot ADK requester Agent used by end-to-end A2A tests."""

from __future__ import annotations

import argparse
import asyncio
import json
import os
import uuid
from dataclasses import dataclass
from typing import Any

from google.adk.agents import Agent
from google.adk.runners import Runner
from google.adk.sessions import InMemorySessionService
from google.genai import types
from google.protobuf.json_format import MessageToDict

from a2a.types import Task, TaskState

from agents.common.a2a_client import send_a2a_text
from agents.common.config import LocalConfig, load_local_config
from agents.common.constants import ACTION_QUERY_SALARY, AGENT_FINANCE, AGENT_RESEARCH
from agents.common.protocol import response_text


@dataclass(frozen=True)
class SalaryRequest:
    """描述请求端 Agent 要通过网关发起的工资查询上下文。"""

    gateway_url: str
    message: str
    source_employee_id: str
    target_employee_id: str
    trace_id: str


def configure_model_environment(config: LocalConfig) -> None:
    """从本地配置读取 DeepSeek key，并注入模型客户端常用环境变量。"""
    api_key = config.deepseek_api_key()
    if not api_key:
        raise RuntimeError("deepseekApiKey is required in configs/config.yaml")

    os.environ["DEEPSEEK_API_KEY"] = api_key
    os.environ.setdefault("OPENAI_API_KEY", api_key)

    api_base = config.api_base()
    if api_base:
        os.environ.setdefault("DEEPSEEK_API_BASE", api_base)
        os.environ.setdefault("OPENAI_BASE_URL", api_base)


def create_requester_agent(config: LocalConfig, request: SalaryRequest) -> Agent:
    """创建一个由 ADK Runner 执行的请求端 Agent。"""

    async def send_salary_query(callback_context: Any) -> types.Content:
        """在 Agent 执行期间通过 A2A Python SDK 向网关发起请求。"""
        _ = callback_context
        response = await send_a2a_text(
            _gateway_agent_url(request.gateway_url),
            request.message,
            _request_metadata(request),
        )
        summary = _summarize_response(response)
        summary["requester_agent"] = "agent0_requester"
        summary["llm_ready"] = True
        return types.Content(
            role="model",
            parts=[types.Part(text=json.dumps(summary, ensure_ascii=False, sort_keys=True))],
        )

    return Agent(
        name="agent0_requester",
        description="ADK requester Agent that verifies TrustMesh A2A collaboration through the Go Gateway.",
        model=config.model_name(default=""),
        instruction=(
            "You are the requesting R&D employee Agent. Send salary query "
            "requests through the TrustMesh gateway and keep model credentials "
            "out of messages, logs, and A2A metadata."
        ),
        before_agent_callback=send_salary_query,
    )


async def run_requester_agent(config: LocalConfig, request: SalaryRequest) -> dict[str, Any]:
    """运行请求端 Agent，并返回其安全摘要 JSON。"""
    agent = create_requester_agent(config, request)
    session_service = InMemorySessionService()
    await session_service.create_session(
        app_name="trustmesh_requester",
        user_id=request.source_employee_id,
        session_id=request.trace_id,
    )
    runner = Runner(
        app_name="trustmesh_requester",
        agent=agent,
        session_service=session_service,
    )
    prompt = types.Content(role="user", parts=[types.Part(text=request.message)])

    final_text = ""
    async for event in runner.run_async(
        user_id=request.source_employee_id,
        session_id=request.trace_id,
        new_message=prompt,
    ):
        content = getattr(event, "content", None)
        if not content:
            continue
        for part in content.parts or []:
            if part.text:
                final_text = part.text

    if not final_text:
        raise RuntimeError("requester Agent produced no output")
    return json.loads(final_text)


def parse_args() -> argparse.Namespace:
    """解析一轮 A2A 请求测试所需的命令行参数。"""
    parser = argparse.ArgumentParser(description="Run a one-shot TrustMesh ADK requester Agent.")
    parser.add_argument("--gateway-url", default="http://127.0.0.1:8080")
    parser.add_argument("--config", default="configs/config.yaml")
    parser.add_argument("--message", default="查询我的工资")
    parser.add_argument("--source-employee-id", default="E1001")
    parser.add_argument("--target-employee-id", default="E1001")
    return parser.parse_args()


def main() -> None:
    """加载本地配置并执行一次真实 Agent 发起的 A2A 请求。"""
    args = parse_args()
    config = load_local_config(args.config)
    configure_model_environment(config)
    request = SalaryRequest(
        gateway_url=args.gateway_url,
        message=args.message,
        source_employee_id=args.source_employee_id,
        target_employee_id=args.target_employee_id,
        trace_id=f"requester-{uuid.uuid4().hex}",
    )
    summary = asyncio.run(run_requester_agent(config, request))
    print(json.dumps(summary, ensure_ascii=False, indent=2, sort_keys=True))


def _gateway_agent_url(gateway_url: str) -> str:
    """拼接网关上 Agent1 的 A2A JSON-RPC 入口地址。"""
    return gateway_url.rstrip("/") + "/agents/agent1"


def _request_metadata(request: SalaryRequest) -> dict[str, str]:
    """构造网关和下游 Agent 授权所需的 A2A metadata。"""
    return {
        "source_agent_id": AGENT_RESEARCH,
        "target_agent_id": AGENT_FINANCE,
        "source_employee_id": request.source_employee_id,
        "target_employee_id": request.target_employee_id,
        "action": ACTION_QUERY_SALARY,
        "trace_id": request.trace_id,
    }


def _summarize_response(response: Any) -> dict[str, Any]:
    """提取 A2A 响应中的任务状态、授权结论和文本结果。"""
    task = _response_task(response)
    metadata: dict[str, Any] = {}
    if task.status.HasField("message") and task.status.message.metadata:
        metadata = MessageToDict(task.status.message.metadata, preserving_proto_field_name=True)

    return {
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


if __name__ == "__main__":
    main()
