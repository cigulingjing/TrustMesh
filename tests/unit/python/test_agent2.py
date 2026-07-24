from __future__ import annotations

import asyncio
import unittest

import httpx
from google.protobuf.json_format import MessageToDict

from a2a.helpers.proto_helpers import new_text_part
from a2a.types import Message, Role, SendMessageRequest

from agents.finance_agent.app import create_app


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

    async def _send_salary_query(self, source_employee_id: str, target_employee_id: str):
        request = SendMessageRequest(
            message=Message(
                role=Role.ROLE_USER,
                message_id="msg-1",
                parts=[new_text_part("查询我的工资")],
            ),
            metadata={
                "source_agent_id": "agent1",
                "source_employee_id": source_employee_id,
                "target_agent_id": "agent2",
                "target_employee_id": target_employee_id,
                "action": "query_salary",
            },
        )
        return await self._post_request(request)

    async def _post_request(self, request: SendMessageRequest):
        response = await self.client.post(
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
