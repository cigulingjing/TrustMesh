"""A2A protobuf helpers used by Python agents."""

from __future__ import annotations

from typing import Any

from google.protobuf.json_format import MessageToDict

from a2a.helpers.proto_helpers import get_message_text, new_text_part
from a2a.types import (
    AgentCapabilities,
    AgentCard,
    AgentInterface,
    AgentSkill,
    Message,
    Role,
    SendMessageRequest,
    StreamResponse,
    Task,
)
from a2a.utils.constants import PROTOCOL_VERSION_CURRENT, TransportProtocol

from agents.common.constants import TEXT_PLAIN
from agents.common.config import redact


def build_agent_card(
    *,
    name: str,
    description: str,
    url: str,
    skills: list[AgentSkill],
) -> AgentCard:
    return AgentCard(
        name=name,
        description=description,
        version="0.1.0",
        default_input_modes=[TEXT_PLAIN],
        default_output_modes=[TEXT_PLAIN],
        capabilities=AgentCapabilities(
            streaming=False,
            push_notifications=False,
            extended_agent_card=False,
        ),
        supported_interfaces=[
            AgentInterface(
                url=url,
                protocol_binding=TransportProtocol.JSONRPC.value,
                protocol_version=PROTOCOL_VERSION_CURRENT,
            )
        ],
        skills=skills,
    )


def build_skill(
    *,
    skill_id: str,
    name: str,
    description: str,
    tags: list[str],
    examples: list[str],
) -> AgentSkill:
    return AgentSkill(
        id=skill_id,
        name=name,
        description=description,
        input_modes=[TEXT_PLAIN],
        output_modes=[TEXT_PLAIN],
        tags=tags,
        examples=examples,
    )


def user_message(text: str, metadata: dict[str, Any] | None = None) -> Message:
    return Message(
        role=Role.ROLE_USER,
        message_id="trustmesh-user-message",
        parts=[new_text_part(text)],
        metadata=redact(metadata or {}),
    )


def send_message_request(text: str, metadata: dict[str, Any]) -> SendMessageRequest:
    return SendMessageRequest(
        message=user_message(text),
        metadata=redact(metadata),
    )


def merge_metadata(message: Message | None, request_metadata: dict[str, Any]) -> dict[str, Any]:
    metadata: dict[str, Any] = {}
    if message is not None and message.metadata:
        metadata.update(MessageToDict(message.metadata))
    metadata.update(request_metadata or {})
    return redact(metadata)


def response_text(response: StreamResponse | Task) -> str:
    task = response.task if isinstance(response, StreamResponse) and response.HasField("task") else response
    if isinstance(task, StreamResponse):
        if task.HasField("message"):
            return get_message_text(task.message)
        return ""
    if isinstance(task, Task) and task.status.HasField("message"):
        return get_message_text(task.status.message)
    return ""
