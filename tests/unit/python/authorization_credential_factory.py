"""Test helpers for building signed TrustMesh authorization credentials."""

from __future__ import annotations

import base64
import json
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any

from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec

from agents.common.authorization_credential import CREDENTIAL_ISSUER, CREDENTIAL_VERSION
from agents.common.constants import (
    ACTION_QUERY_SALARY,
    AGENT_FINANCE,
    AGENT_RESEARCH,
    SALARY_DATA_RESOURCE,
    TOOL_SALARY_QUERY,
)


def generate_authorization_key_pair():
    """生成测试用授权中心 ECDSA 签名密钥对。"""
    private_key = ec.generate_private_key(ec.SECP256R1())
    return private_key, private_key.public_key()


def write_public_key(path: str | Path, public_key) -> None:
    """把测试授权中心公钥写入 PEM 文件，供 Agent2 启动时读取。"""
    key_bytes = public_key.public_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PublicFormat.SubjectPublicKeyInfo,
    )
    Path(path).write_bytes(key_bytes)


def build_authorization_credential(
    private_key,
    *,
    subject_agent_id: str = AGENT_RESEARCH,
    target_agent_id: str = AGENT_FINANCE,
    employee_id: str = "E1001",
    expires_delta: timedelta = timedelta(minutes=5),
    allowed_tools: list[str] | None = None,
    allowed_actions: list[str] | None = None,
    data_scopes: list[dict[str, Any]] | None = None,
    issuer: str = CREDENTIAL_ISSUER,
    version: str = CREDENTIAL_VERSION,
) -> str:
    """签发一个只用于单测的 compact 授权凭证。"""
    now = datetime.now(UTC)
    payload = {
        "version": version,
        "issuer": issuer,
        "subject_agent_id": subject_agent_id,
        "target_agent_id": target_agent_id,
        "allowed_tools": allowed_tools or [TOOL_SALARY_QUERY],
        "allowed_actions": allowed_actions or [ACTION_QUERY_SALARY],
        "data_scopes": data_scopes
        or [{"resource": SALARY_DATA_RESOURCE, "employee_ids": [employee_id]}],
        "issued_at": now.isoformat().replace("+00:00", "Z"),
        "expires_at": (now + expires_delta).isoformat().replace("+00:00", "Z"),
        "jti": "authz-test",
        "signature_algorithm": "ES256",
    }
    payload_bytes = json.dumps(
        payload,
        ensure_ascii=False,
        separators=(",", ":"),
        sort_keys=True,
    ).encode("utf-8")
    signature = private_key.sign(payload_bytes, ec.ECDSA(hashes.SHA256()))
    return ".".join(
        (
            CREDENTIAL_VERSION,
            _b64encode(payload_bytes),
            _b64encode(signature),
        )
    )


def _b64encode(data: bytes) -> str:
    """编码为 TrustMesh compact token 使用的无填充 base64url 文本。"""
    return base64.urlsafe_b64encode(data).decode("ascii").rstrip("=")
