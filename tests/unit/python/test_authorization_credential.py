from __future__ import annotations

import tempfile
import unittest
from datetime import timedelta
from pathlib import Path

from agents.common.authorization_credential import (
    AuthorizationCredentialVerifier,
    REASON_AUTHORIZATION_ACTION_DENIED,
    REASON_AUTHORIZATION_ALLOWED,
    REASON_AUTHORIZATION_DATA_DENIED,
    REASON_AUTHORIZATION_EXPIRED,
    REASON_AUTHORIZATION_FORGED,
    REASON_AUTHORIZATION_MALFORMED,
    REASON_AUTHORIZATION_REQUIRED,
    REASON_AUTHORIZATION_SUBJECT_MISMATCH,
    REASON_AUTHORIZATION_TOOL_DENIED,
)
from agents.common.constants import AUTHORIZATION_CREDENTIAL_METADATA
from tests.unit.python.authorization_credential_factory import (
    build_authorization_credential,
    generate_authorization_key_pair,
    write_public_key,
)


class AuthorizationCredentialVerifierTests(unittest.TestCase):
    def setUp(self):
        self.private_key, self.public_key = generate_authorization_key_pair()
        self.tmpdir = tempfile.TemporaryDirectory()
        self.public_key_path = Path(self.tmpdir.name) / "authorization.pub.pem"
        write_public_key(self.public_key_path, self.public_key)
        self.verifier = AuthorizationCredentialVerifier(self.public_key_path)

    def tearDown(self):
        self.tmpdir.cleanup()

    def test_valid_salary_query_credential_is_allowed(self):
        token = build_authorization_credential(self.private_key, employee_id="E1001")

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1001"))

        self.assertTrue(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_ALLOWED)

    def test_missing_credential_is_denied(self):
        result = self.verifier.verify_salary_query(_metadata("", target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_REQUIRED)

    def test_malformed_credential_is_denied(self):
        result = self.verifier.verify_salary_query(_metadata("not-a-token", target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_MALFORMED)

    def test_forged_credential_is_denied(self):
        token = build_authorization_credential(self.private_key, employee_id="E1001")
        parts = token.split(".")
        parts[2] = ("A" if parts[2][0] != "A" else "B") + parts[2][1:]
        forged = ".".join(parts)

        result = self.verifier.verify_salary_query(_metadata(forged, target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_FORGED)

    def test_expired_credential_is_denied(self):
        token = build_authorization_credential(
            self.private_key,
            employee_id="E1001",
            expires_delta=timedelta(minutes=-1),
        )

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_EXPIRED)

    def test_subject_mismatch_is_denied(self):
        token = build_authorization_credential(self.private_key, subject_agent_id="agent-x")

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_SUBJECT_MISMATCH)

    def test_tool_mismatch_is_denied(self):
        token = build_authorization_credential(self.private_key, allowed_tools=["other_tool"])

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_TOOL_DENIED)

    def test_action_mismatch_is_denied(self):
        token = build_authorization_credential(self.private_key, allowed_actions=["other_action"])

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1001"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_ACTION_DENIED)

    def test_data_scope_mismatch_is_denied(self):
        token = build_authorization_credential(self.private_key, employee_id="E1001")

        result = self.verifier.verify_salary_query(_metadata(token, target_employee_id="E1002"))

        self.assertFalse(result.valid)
        self.assertEqual(result.reason, REASON_AUTHORIZATION_DATA_DENIED)


def _metadata(token: str, *, target_employee_id: str) -> dict[str, str]:
    """构造 Agent2 工资查询验签需要的最小 metadata。"""
    return {
        "source_agent_id": "agent1",
        "source_employee_id": "E1001",
        "target_agent_id": "agent2",
        "target_employee_id": target_employee_id,
        "action": "query_salary",
        AUTHORIZATION_CREDENTIAL_METADATA: token,
    }


if __name__ == "__main__":
    unittest.main()
