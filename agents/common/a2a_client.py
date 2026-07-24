"""A2A Python SDK client helpers."""

from __future__ import annotations

from typing import Any

from a2a.client.client import ClientConfig
from a2a.client.client_factory import create_client

from agents.common.protocol import build_agent_card, build_skill, send_message_request
from agents.common.constants import TEXT_PLAIN


async def send_a2a_text(agent_url: str, text: str, metadata: dict[str, Any]):
    card = build_agent_card(
        name="remote-agent",
        description="Remote A2A endpoint",
        url=agent_url,
        skills=[
            build_skill(
                skill_id="remote",
                name="Remote",
                description="Remote A2A skill",
                tags=["remote"],
                examples=[text],
            )
        ],
    )
    client = await create_client(card, client_config=ClientConfig(streaming=False))
    try:
        responses = []
        async for response in client.send_message(send_message_request(text, metadata)):
            responses.append(response)
        if not responses:
            raise RuntimeError("empty A2A response")
        return responses[-1]
    finally:
        await client.close()
