"""ADK Agent construction helpers.

The current verification path uses deterministic tools for security-sensitive
decisions. The ADK Agent object is still created so these services are real ADK
Agent services, but model output is not used as an authorization authority.
"""

from __future__ import annotations

from google.adk.agents import Agent

from agents.common.config import LocalConfig


def build_adk_agent(*, name: str, description: str, instruction: str, config: LocalConfig) -> Agent:
    return Agent(
        name=name,
        description=description,
        model=config.model_name(default=""),
        instruction=instruction,
    )
