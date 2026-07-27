"""Secret-safe local configuration loading.

The loader can read configs/config.yaml at runtime, but callers must use
redacted views for logs, Agent Cards, prompts, and test assertions.
"""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

import yaml


SENSITIVE_KEY_FRAGMENTS = (
    "api_key",
    "apikey",
    "secret",
    "private_key",
    "token",
    "password",
    "credential",
)


@dataclass(frozen=True)
class LocalConfig:
    raw: dict[str, Any]
    source: Path

    def redacted(self) -> dict[str, Any]:
        return redact(self.raw)

    def model_name(self, default: str = "deepseek-chat") -> str:
        model = _first_string(
            self.raw,
            (
                ("model",),
                ("llm", "model"),
                ("deepseek", "model"),
                ("deepseek", "model_name"),
            ),
        )
        return model or default

    def api_base(self) -> str:
        return _first_string(
            self.raw,
            (
                ("api_base",),
                ("apiBase",),
                ("base_url",),
                ("baseUrl",),
                ("deepseekApiBase",),
                ("deepseekBaseUrl",),
                ("llm", "api_base"),
                ("llm", "apiBase"),
                ("llm", "base_url"),
                ("llm", "baseUrl"),
                ("deepseek", "api_base"),
                ("deepseek", "apiBase"),
                ("deepseek", "base_url"),
                ("deepseek", "baseUrl"),
            ),
        )

    def deepseek_api_key(self) -> str:
        """读取本地 DeepSeek API key，调用方禁止将返回值写入日志或响应。"""
        return _first_string(
            self.raw,
            (
                ("deepseekApiKey",),
                ("deepseek_api_key",),
                ("llm", "deepseekApiKey"),
                ("llm", "deepseek_api_key"),
                ("llm", "api_key"),
                ("llm", "apiKey"),
                ("deepseek", "api_key"),
                ("deepseek", "apiKey"),
            ),
        )


def load_local_config(path: str | Path = "configs/config.yaml") -> LocalConfig:
    config_path = Path(path)
    if not config_path.exists():
        return LocalConfig(raw={}, source=config_path)

    with config_path.open("r", encoding="utf-8") as handle:
        data = yaml.safe_load(handle) or {}
    if not isinstance(data, dict):
        raise ValueError(f"configuration root must be a mapping: {config_path}")
    return LocalConfig(raw=data, source=config_path)


def redact(value: Any) -> Any:
    if isinstance(value, dict):
        redacted: dict[str, Any] = {}
        for key, item in value.items():
            key_text = str(key)
            if is_sensitive_key(key_text):
                redacted[key_text] = "<redacted>"
            else:
                redacted[key_text] = redact(item)
        return redacted
    if isinstance(value, list):
        return [redact(item) for item in value]
    return value


def is_sensitive_key(key: str) -> bool:
    normalized = key.lower().replace("-", "_")
    if normalized in {"authorization_credential", "agent_certificate", "agent_certificate_pem"}:
        return False
    return any(fragment in normalized for fragment in SENSITIVE_KEY_FRAGMENTS)


def _first_string(data: dict[str, Any], paths: tuple[tuple[str, ...], ...]) -> str:
    for path in paths:
        current: Any = data
        for part in path:
            if not isinstance(current, dict) or part not in current:
                current = None
                break
            current = current[part]
        if isinstance(current, str):
            return current
    return ""
