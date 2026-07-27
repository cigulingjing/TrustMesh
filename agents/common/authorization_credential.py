"""Authorization credential helpers for protected Agent tools."""

from __future__ import annotations

import base64
import json
from dataclasses import dataclass
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec

from agents.common.constants import (
    AGENT_FINANCE,
    ACTION_QUERY_SALARY,
    AUTHORIZATION_CREDENTIAL_METADATA,
    SALARY_DATA_RESOURCE,
    TOOL_SALARY_QUERY,
)


CREDENTIAL_VERSION = "tm-authz-v1"
CREDENTIAL_ISSUER = "trustmesh-authorization-center"
REASON_AUTHORIZATION_REQUIRED = "authorization_credential_required"
REASON_AUTHORIZATION_MALFORMED = "authorization_credential_malformed"
REASON_AUTHORIZATION_FORGED = "authorization_credential_forged"
REASON_AUTHORIZATION_EXPIRED = "authorization_credential_expired"
REASON_AUTHORIZATION_ISSUER_MISMATCH = "authorization_credential_issuer_mismatch"
REASON_AUTHORIZATION_SUBJECT_MISMATCH = "authorization_credential_subject_mismatch"
REASON_AUTHORIZATION_TARGET_MISMATCH = "authorization_credential_target_mismatch"
REASON_AUTHORIZATION_TOOL_DENIED = "authorization_credential_tool_denied"
REASON_AUTHORIZATION_ACTION_DENIED = "authorization_credential_action_denied"
REASON_AUTHORIZATION_DATA_DENIED = "authorization_credential_data_scope_denied"
REASON_AUTHORIZATION_ALLOWED = "authorization_credential_allowed"


@dataclass(frozen=True)
class CredentialVerificationResult:
    """描述授权凭证验签和访问范围判断的结果。"""

    valid: bool
    reason: str
    claims: dict[str, Any] | None = None


class AuthorizationCredentialVerifier:
    """使用授权中心公钥验证授权凭证签名、有效期和访问范围。"""

    def __init__(self, public_key_path: str | Path):
        key_bytes = Path(public_key_path).read_bytes()
        self.public_key = serialization.load_pem_public_key(key_bytes)

    def verify_salary_query(self, metadata: dict[str, Any]) -> CredentialVerificationResult:
        """按工资查询工具的固定目标和数据范围验证 metadata 中的凭证。"""
        token = str(metadata.get(AUTHORIZATION_CREDENTIAL_METADATA) or "")
        return self.verify(
            token,
            expected_subject_agent_id=str(metadata.get("source_agent_id") or ""),
            expected_target_agent_id=AGENT_FINANCE,
            required_tool=TOOL_SALARY_QUERY,
            required_action=ACTION_QUERY_SALARY,
            required_resource=SALARY_DATA_RESOURCE,
            required_employee_id=str(metadata.get("target_employee_id") or ""),
        )

    def verify(
        self,
        token: str,
        *,
        expected_subject_agent_id: str,
        expected_target_agent_id: str,
        required_tool: str,
        required_action: str,
        required_resource: str,
        required_employee_id: str,
    ) -> CredentialVerificationResult:
        """验证 compact 授权凭证是否覆盖当前目标工具、动作和员工数据。"""
        if not token:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_REQUIRED)
        try:
            claims, payload_bytes, signature = parse_credential(token)
        except ValueError:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_MALFORMED)
        try:
            self.public_key.verify(signature, payload_bytes, ec.ECDSA(hashes.SHA256()))
        except InvalidSignature:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_FORGED, claims)

        if claims.get("version") != CREDENTIAL_VERSION or claims.get("issuer") != CREDENTIAL_ISSUER:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_ISSUER_MISMATCH, claims)
        try:
            expires_at = _parse_time(str(claims.get("expires_at") or ""))
        except ValueError:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_MALFORMED, claims)
        if expires_at < datetime.now(UTC):
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_EXPIRED, claims)
        if expected_subject_agent_id and claims.get("subject_agent_id") != expected_subject_agent_id:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_SUBJECT_MISMATCH, claims)
        if expected_target_agent_id and claims.get("target_agent_id") != expected_target_agent_id:
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_TARGET_MISMATCH, claims)
        if required_tool and required_tool not in _string_list(claims.get("allowed_tools")):
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_TOOL_DENIED, claims)
        if required_action and required_action not in _string_list(claims.get("allowed_actions")):
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_ACTION_DENIED, claims)
        if not _scope_allows(claims.get("data_scopes"), required_resource, required_employee_id):
            return CredentialVerificationResult(False, REASON_AUTHORIZATION_DATA_DENIED, claims)
        return CredentialVerificationResult(True, REASON_AUTHORIZATION_ALLOWED, claims)


def parse_credential(token: str) -> tuple[dict[str, Any], bytes, bytes]:
    """解析 TrustMesh 授权凭证，返回声明、签名原文和签名值。"""
    parts = token.split(".")
    if len(parts) != 3 or parts[0] != CREDENTIAL_VERSION:
        raise ValueError("malformed authorization credential")
    try:
        payload_bytes = _b64decode(parts[1])
        signature = _b64decode(parts[2])
        claims = json.loads(payload_bytes.decode("utf-8"))
    except Exception as exc:
        raise ValueError("malformed authorization credential") from exc
    if not isinstance(claims, dict):
        raise ValueError("malformed authorization credential")
    return claims, payload_bytes, signature


def _b64decode(value: str) -> bytes:
    """解码无填充 base64url 文本。"""
    padding = "=" * (-len(value) % 4)
    return base64.urlsafe_b64decode(value + padding)


def _parse_time(value: str) -> datetime:
    """解析 Go JSON 时间格式并统一转换为 UTC。"""
    if not value:
        return datetime.fromtimestamp(0, UTC)
    parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    if parsed.tzinfo is None:
        return parsed.replace(tzinfo=UTC)
    return parsed.astimezone(UTC)


def _string_list(value: Any) -> list[str]:
    """把 JSON 数组声明转换成字符串列表。"""
    if not isinstance(value, list):
        return []
    return [str(item) for item in value if item is not None]


def _scope_allows(scopes: Any, resource: str, employee_id: str) -> bool:
    """判断凭证 data_scopes 是否覆盖指定资源和员工。"""
    if not isinstance(scopes, list):
        return False
    for scope in scopes:
        if not isinstance(scope, dict):
            continue
        if resource and scope.get("resource") != resource:
            continue
        employee_ids = _string_list(scope.get("employee_ids"))
        if not employee_id or employee_id in employee_ids:
            return True
    return False
