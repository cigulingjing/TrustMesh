from __future__ import annotations

import unittest

import httpx
from google.protobuf.json_format import MessageToDict

from a2a.helpers.proto_helpers import new_text_message
from a2a.helpers.proto_helpers import new_text_part
from a2a.types import Message, Role, SendMessageRequest, StreamResponse, Task, TaskState, TaskStatus

from agents.research_agent.app import create_app
from agents.common.constants import AGENT_FINANCE, AUTHORIZATION_CREDENTIAL_METADATA
from agents.common.protocol import response_text


class Agent1Tests(unittest.IsolatedAsyncioTestCase):
    async def test_preserves_metadata_for_downstream_call(self):
        captured = {}

        async def fake_sender(url, text, metadata):
            captured["url"] = url
            captured["text"] = text
            captured["metadata"] = metadata
            return _stream_task(TaskState.TASK_STATE_COMPLETED, "财务返回成功")

        app = create_app(
            "http://testserver",
            "http://finance.test",
            "missing.yaml",
            sender=fake_sender,
        )
        body = await _send_agent1_request(
            app,
            {
                "source_employee_id": "E1001",
                "target_employee_id": "E1002",
            },
        )

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_COMPLETED")
        self.assertEqual(captured["url"], "http://finance.test")
        self.assertEqual(captured["metadata"]["target_employee_id"], "E1002")
        self.assertEqual(captured["metadata"]["target_agent_id"], AGENT_FINANCE)
        self.assertNotIn("api_key", captured["metadata"])

    async def test_downstream_denial_is_represented_as_failed_task(self):
        async def fake_sender(url, text, metadata):
            return _stream_task(
                TaskState.TASK_STATE_FAILED,
                "工资查询被拒绝：salary_query_limited_to_self",
            )

        app = create_app("http://testserver", "http://finance.test", "missing.yaml", sender=fake_sender)
        body = await _send_agent1_request(
            app,
            {
                "source_employee_id": "E1001",
                "target_employee_id": "E1002",
            },
        )

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_FAILED")
        self.assertIn("salary_query_limited_to_self", task["status"]["message"]["parts"][0]["text"])

    async def test_requested_authorization_credential_is_forwarded_downstream(self):
        captured = {}

        async def fake_sender(url, text, metadata):
            captured["metadata"] = metadata
            return _stream_task(TaskState.TASK_STATE_COMPLETED, "财务返回成功")

        async def fake_credential_requester(metadata):
            captured["credential_request"] = dict(metadata)
            return "tm-authz-v1.payload.signature"

        app = create_app(
            "http://testserver",
            "http://finance.test",
            "missing.yaml",
            sender=fake_sender,
            request_authorization_credential=True,
            credential_requester=fake_credential_requester,
        )
        body = await _send_agent1_request(
            app,
            {
                "source_employee_id": "E1001",
                "target_employee_id": "E1001",
            },
        )

        task = body["result"]["task"]
        self.assertEqual(task["status"]["state"], "TASK_STATE_COMPLETED")
        self.assertEqual(captured["credential_request"]["target_employee_id"], "E1001")
        self.assertEqual(
            captured["metadata"][AUTHORIZATION_CREDENTIAL_METADATA],
            "tm-authz-v1.payload.signature",
        )


def _stream_task(state: TaskState, text: str) -> StreamResponse:
    message = new_text_message(text)
    task = Task(
        id="task-1",
        context_id="ctx-1",
        status=TaskStatus(state=state, message=message),
    )
    return StreamResponse(task=task)


async def _send_agent1_request(app, metadata):
    request = SendMessageRequest(
        message=Message(
            role=Role.ROLE_USER,
            message_id="msg-1",
            parts=[new_text_part("查询我的工资")],
        ),
        metadata=metadata,
    )
    async with httpx.AsyncClient(
        transport=httpx.ASGITransport(app=app),
        base_url="http://testserver",
    ) as client:
        response = await client.post(
            "/",
            json={
                "jsonrpc": "2.0",
                "id": "test-request",
                "method": "SendMessage",
                "params": MessageToDict(request),
            },
            headers={"A2A-Version": "1.0"},
        )
    return response.json()


if __name__ == "__main__":
    unittest.main()
