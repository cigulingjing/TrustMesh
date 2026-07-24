from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from agents.common.config import load_local_config, redact
from agents.common.protocol import merge_metadata, user_message


class ConfigTests(unittest.TestCase):
    def test_redacts_sensitive_keys(self):
        data = {
            "deepseek": {
                "api_key": "sk-private",
                "base_url": "https://api.example.test",
            },
            "nested": [{"private_key": "pem-value"}],
        }

        self.assertEqual(redact(data)["deepseek"]["api_key"], "<redacted>")
        self.assertEqual(redact(data)["nested"][0]["private_key"], "<redacted>")
        self.assertEqual(redact(data)["deepseek"]["base_url"], "https://api.example.test")

    def test_loads_config_without_exposing_secret_in_redacted_view(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "config.yaml"
            path.write_text(
                "deepseek:\n  api_key: sk-private\n  model: deepseek-chat\n",
                encoding="utf-8",
            )

            config = load_local_config(path)

            self.assertEqual(config.model_name(), "deepseek-chat")
            self.assertEqual(config.redacted()["deepseek"]["api_key"], "<redacted>")

    def test_reads_deepseek_key_from_root_camel_case(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "config.yaml"
            path.write_text("deepseekApiKey: sk-private\n", encoding="utf-8")

            config = load_local_config(path)

            self.assertEqual(config.deepseek_api_key(), "sk-private")
            self.assertEqual(config.redacted()["deepseekApiKey"], "<redacted>")

    def test_reads_deepseek_key_from_nested_camel_case(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "config.yaml"
            path.write_text("deepseek:\n  apiKey: sk-private\n", encoding="utf-8")

            config = load_local_config(path)

            self.assertEqual(config.deepseek_api_key(), "sk-private")
            self.assertEqual(config.redacted()["deepseek"]["apiKey"], "<redacted>")

    def test_metadata_merge_uses_explicit_fields(self):
        message = user_message("查询我的工资", {"source_employee_id": "E1001"})

        metadata = merge_metadata(message, {"target_employee_id": "E1001"})

        self.assertEqual(metadata["source_employee_id"], "E1001")
        self.assertEqual(metadata["target_employee_id"], "E1001")


if __name__ == "__main__":
    unittest.main()
