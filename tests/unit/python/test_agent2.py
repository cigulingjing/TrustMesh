from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

import httpx
from google.protobuf.json_format import MessageToDict

from a2a.helpers.proto_helpers import new_text_part
from a2a.types import Message, Role, SendMessageRequest

from agents.finance_agent.app import create_app
from agents.common.constants import AUTHORIZATION_CREDENTIAL_METADATA
from agents.common.authorization_credential import (
    REASON_AUTHORIZATION_DATA_DENIED,
    REASON_AUTHORIZATION_REQUIRED,
)
from tests.unit.python.authorization_credential_factory import (
    build_authorization_credential,
    generate_authorization_key_pair,
    write_public_key,
)


class Agent2Tests(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        self.app = create_app("http://testserver", "missing.yaml")
        self.client = httpx.AsyncClient(
            transport=httpx.ASGITransport(app=self.app),
            base_url="http://testserver",
        )

    async def asyncTearDown(self):
        await self.client.aclose()

    async def test_agent_card_discovery(self):
        response = await self.client.get("/.well-known/agent-card.json")

        self.assertEqual(response.status_code, 200)
        body = response.json()
        self.assertEqual(body["name"], "Agent2 财务部门智能体")
        self.assertEqual(body["skills"][0]["id"], "salary_query")

    async def test_self_query_is_authorized(self):
        body = await self._send_salary_query("E1001", "E1001")

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_COMPLETED")
        self.assertEqual(task["status"]["message"]["metadata"]["decision"], "allow")
        self.assertIn("合计 35000 CNY", task["status"]["message"]["parts"][0]["text"])

    async def test_other_employee_query_is_denied(self):
        body = await self._send_salary_query("E1001", "E1002")

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_FAILED")
        self.assertEqual(task["status"]["message"]["metadata"]["decision"], "deny")
        self.assertIn("salary_query_limited_to_self", task["status"]["message"]["parts"][0]["text"])

    async def test_missing_metadata_is_denied(self):
        request = SendMessageRequest(
            message=Message(
                role=Role.ROLE_USER,
                message_id="msg-1",
                parts=[new_text_part("查询我的工资")],
            ),
            metadata={"source_employee_id": "E1001"},
        )
        response = await self._post_request(request)

        task = response["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_FAILED")
        self.assertEqual(task["status"]["message"]["metadata"]["reason"], "metadata_required")

    async def test_required_authorization_credential_allows_signed_self_query(self):
        private_key, public_key = generate_authorization_key_pair()
        with tempfile.TemporaryDirectory() as tmpdir:
            public_key_path = Path(tmpdir) / "authorization.pub.pem"
            write_public_key(public_key_path, public_key)
            app = create_app(
                "http://testserver",
                "missing.yaml",
                require_authorization_credential=True,
                authorization_public_key=str(public_key_path),
            )
            token = build_authorization_credential(private_key, employee_id="E1001")

            async with httpx.AsyncClient(
                transport=httpx.ASGITransport(app=app),
                base_url="http://testserver",
            ) as client:
                body = await self._send_salary_query(
                    "E1001",
                    "E1001",
                    extra_metadata={AUTHORIZATION_CREDENTIAL_METADATA: token},
                    client=client,
                )

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_COMPLETED")
        self.assertEqual(task["status"]["message"]["metadata"]["decision"], "allow")

    async def test_required_authorization_credential_denies_missing_token(self):
        private_key, public_key = generate_authorization_key_pair()
        _ = private_key
        with tempfile.TemporaryDirectory() as tmpdir:
            public_key_path = Path(tmpdir) / "authorization.pub.pem"
            write_public_key(public_key_path, public_key)
            app = create_app(
                "http://testserver",
                "missing.yaml",
                require_authorization_credential=True,
                authorization_public_key=str(public_key_path),
            )

            async with httpx.AsyncClient(
                transport=httpx.ASGITransport(app=app),
                base_url="http://testserver",
            ) as client:
                body = await self._send_salary_query("E1001", "E1001", client=client)

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_FAILED")
        self.assertEqual(task["status"]["message"]["metadata"]["reason"], REASON_AUTHORIZATION_REQUIRED)

    async def test_required_authorization_credential_denies_data_scope_mismatch(self):
        private_key, public_key = generate_authorization_key_pair()
        with tempfile.TemporaryDirectory() as tmpdir:
            public_key_path = Path(tmpdir) / "authorization.pub.pem"
            write_public_key(public_key_path, public_key)
            app = create_app(
                "http://testserver",
                "missing.yaml",
                require_authorization_credential=True,
                authorization_public_key=str(public_key_path),
            )
            token = build_authorization_credential(private_key, employee_id="E1001")

            async with httpx.AsyncClient(
                transport=httpx.ASGITransport(app=app),
                base_url="http://testserver",
            ) as client:
                body = await self._send_salary_query(
                    "E1001",
                    "E1002",
                    extra_metadata={AUTHORIZATION_CREDENTIAL_METADATA: token},
                    client=client,
                )

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_FAILED")
        self.assertEqual(task["status"]["message"]["metadata"]["reason"], REASON_AUTHORIZATION_DATA_DENIED)

    async def _send_salary_query(
        self,
        source_employee_id: str,
        target_employee_id: str,
        extra_metadata: dict[str, str] | None = None,
        client: httpx.AsyncClient | None = None,
    ):
        metadata = {
            "source_agent_id": "agent1",
            "source_employee_id": source_employee_id,
            "target_agent_id": "agent2",
            "target_employee_id": target_employee_id,
            "action": "query_salary",
        }
        metadata.update(extra_metadata or {})
        request = SendMessageRequest(
            message=Message(
                role=Role.ROLE_USER,
                message_id="msg-1",
                parts=[new_text_part("查询我的工资")],
            ),
            metadata=metadata,
        )
        return await self._post_request(request, client=client)

    async def _post_request(self, request: SendMessageRequest, client: httpx.AsyncClient | None = None):
        active_client = client or self.client
        response = await active_client.post(
            "/",
            json={
                "jsonrpc": "2.0",
                "id": "test-request",
                "method": "SendMessage",
                "params": MessageToDict(request),
            },
            headers={"A2A-Version": "1.0"},
        )
        self.assertEqual(response.status_code, 200)
        return response.json()


if __name__ == "__main__":
    unittest.main()
