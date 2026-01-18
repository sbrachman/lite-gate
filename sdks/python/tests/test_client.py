"""Tests for LiteGate Python SDK Client."""

import json
import threading
import time
from http.server import HTTPServer, BaseHTTPRequestHandler
from typing import Any, Dict, List
from unittest.mock import MagicMock

import pytest

from litegate import LiteGateClient, Context


class MockServerHandler(BaseHTTPRequestHandler):
    """Mock HTTP server handler for testing."""

    definitions: List[Dict[str, Any]] = []

    def log_message(self, format, *args):
        """Suppress logging."""
        pass

    def do_GET(self):
        if self.path == "/sdk/v1/definitions":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(self.definitions).encode())
        else:
            self.send_response(404)
            self.end_headers()

    def do_POST(self):
        if self.path == "/sdk/v1/evaluate":
            content_length = int(self.headers.get("Content-Length", 0))
            body = json.loads(self.rfile.read(content_length))

            response = {
                "flagKey": body.get("flagKey"),
                "value": True,
                "reason": "rule_match",
            }

            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(response).encode())
        else:
            self.send_response(404)
            self.end_headers()


@pytest.fixture
def mock_server():
    """Create a mock HTTP server."""
    server = HTTPServer(("localhost", 0), MockServerHandler)
    port = server.server_address[1]

    thread = threading.Thread(target=server.serve_forever)
    thread.daemon = True
    thread.start()

    yield f"http://localhost:{port}"

    server.shutdown()


@pytest.fixture
def simple_flag_definition():
    """Simple boolean flag definition."""
    return {
        "id": "flag-123",
        "key": "test-flag",
        "name": "Test Flag",
        "defaultValue": False,
        "hashingAttribute": "key",
        "environments": {
            "env-123": {
                "enabled": True,
                "rolloutPercentage": 100,
            }
        },
        "rules": [],
    }


@pytest.fixture
def flag_with_rule():
    """Flag with a targeting rule."""
    return {
        "id": "flag-456",
        "key": "premium-feature",
        "name": "Premium Feature",
        "defaultValue": False,
        "hashingAttribute": "key",
        "environments": {
            "env-123": {
                "enabled": True,
                "rolloutPercentage": 100,
            }
        },
        "rules": [
            {
                "id": "rule-1",
                "name": "Premium Users",
                "condition": 'user.plan == "premium"',
                "serveValue": True,
                "priority": 1,
            }
        ],
    }


@pytest.fixture
def flag_with_rollout():
    """Flag with rollout percentage."""
    return {
        "id": "flag-789",
        "key": "rollout-flag",
        "name": "Rollout Flag",
        "defaultValue": False,
        "hashingAttribute": "key",
        "environments": {
            "env-123": {
                "enabled": True,
                "rolloutPercentage": 50,
            }
        },
        "rules": [
            {
                "id": "rule-1",
                "serveValue": True,
                "priority": 1,
            }
        ],
    }


class TestContext:
    """Tests for Context class."""

    def test_context_creation(self):
        ctx = Context(key="user-123")
        assert ctx.key == "user-123"
        assert ctx.attributes == {}

    def test_context_with_attributes(self):
        ctx = Context(
            key="user-123",
            attributes={"email": "test@example.com", "plan": "premium"},
        )
        assert ctx.key == "user-123"
        assert ctx.attributes["email"] == "test@example.com"
        assert ctx.attributes["plan"] == "premium"

    def test_context_builder(self):
        ctx = (
            Context(key="user-123")
            .with_attribute("email", "test@example.com")
            .with_attribute("plan", "premium")
        )
        assert ctx.attributes["email"] == "test@example.com"
        assert ctx.attributes["plan"] == "premium"

    def test_context_to_dict(self):
        ctx = Context(key="user-123", attributes={"plan": "free"})
        d = ctx.to_dict()
        assert d["key"] == "user-123"
        assert d["attributes"]["plan"] == "free"


class TestClientInitialization:
    """Tests for client initialization."""

    def test_client_creation(self, mock_server, simple_flag_definition):
        MockServerHandler.definitions = [simple_flag_definition]

        client = LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,  # Disable polling for tests
        )
        client.start()

        assert client.is_ready()
        client.stop()

    def test_client_context_manager(self, mock_server, simple_flag_definition):
        MockServerHandler.definitions = [simple_flag_definition]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            assert client.is_ready()

    def test_on_ready_callback(self, mock_server, simple_flag_definition):
        MockServerHandler.definitions = [simple_flag_definition]
        on_ready = MagicMock()

        client = LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
            on_ready=on_ready,
        )
        client.start()

        on_ready.assert_called_once()
        client.stop()


class TestBooleanEvaluation:
    """Tests for boolean flag evaluation."""

    def test_default_value_when_flag_not_found(self, mock_server, simple_flag_definition):
        MockServerHandler.definitions = [simple_flag_definition]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")

            # Non-existent flag should return default
            result = client.bool_value("non-existent", True, ctx)
            assert result is True

            result = client.bool_value("non-existent", False, ctx)
            assert result is False

    def test_flag_enabled_returns_rule_value(self, mock_server, flag_with_rule):
        MockServerHandler.definitions = [flag_with_rule]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123", attributes={"plan": "premium"})

            # Flag with rule should evaluate
            result = client.bool_value("premium-feature", False, ctx)
            # Note: Current implementation returns first rule value without condition check
            assert result is True

    def test_disabled_flag_returns_default(self, mock_server):
        disabled_flag = {
            "id": "flag-disabled",
            "key": "disabled-flag",
            "defaultValue": False,
            "hashingAttribute": "key",
            "environments": {
                "env-123": {
                    "enabled": False,  # Disabled
                    "rolloutPercentage": 100,
                }
            },
            "rules": [{"id": "rule-1", "serveValue": True, "priority": 1}],
        }
        MockServerHandler.definitions = [disabled_flag]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            result = client.bool_value("disabled-flag", False, ctx)
            assert result is False  # Returns default because flag is disabled


class TestStringEvaluation:
    """Tests for string flag evaluation."""

    def test_string_flag_value(self, mock_server):
        string_flag = {
            "id": "flag-string",
            "key": "variant-flag",
            "defaultValue": "control",
            "hashingAttribute": "key",
            "environments": {
                "env-123": {"enabled": True, "rolloutPercentage": 100}
            },
            "rules": [{"id": "rule-1", "serveValue": "treatment", "priority": 1}],
        }
        MockServerHandler.definitions = [string_flag]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            result = client.string_value("variant-flag", "default", ctx)
            assert result == "treatment"

    def test_string_default_on_missing_flag(self, mock_server):
        MockServerHandler.definitions = []

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            result = client.string_value("missing", "fallback", ctx)
            assert result == "fallback"


class TestNumericEvaluation:
    """Tests for numeric flag evaluation."""

    def test_int_flag_value(self, mock_server):
        int_flag = {
            "id": "flag-int",
            "key": "rate-limit",
            "defaultValue": 100,
            "hashingAttribute": "key",
            "environments": {
                "env-123": {"enabled": True, "rolloutPercentage": 100}
            },
            "rules": [{"id": "rule-1", "serveValue": 500, "priority": 1}],
        }
        MockServerHandler.definitions = [int_flag]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            result = client.int_value("rate-limit", 50, ctx)
            assert result == 500

    def test_float_flag_value(self, mock_server):
        float_flag = {
            "id": "flag-float",
            "key": "discount",
            "defaultValue": 0.0,
            "hashingAttribute": "key",
            "environments": {
                "env-123": {"enabled": True, "rolloutPercentage": 100}
            },
            "rules": [{"id": "rule-1", "serveValue": 0.15, "priority": 1}],
        }
        MockServerHandler.definitions = [float_flag]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            result = client.float_value("discount", 0.0, ctx)
            assert result == 0.15


class TestRolloutPercentage:
    """Tests for rollout percentage evaluation."""

    def test_rollout_deterministic(self, mock_server, flag_with_rollout):
        """Same user should always get same result."""
        MockServerHandler.definitions = [flag_with_rollout]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="consistent-user-123")

            # Same context should produce same result
            results = [
                client.bool_value("rollout-flag", False, ctx)
                for _ in range(10)
            ]

            # All results should be the same
            assert len(set(results)) == 1

    def test_rollout_distribution(self, mock_server, flag_with_rollout):
        """50% rollout should roughly split users."""
        MockServerHandler.definitions = [flag_with_rollout]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            true_count = 0
            total = 1000

            for i in range(total):
                ctx = Context(key=f"user-{i}")
                if client.bool_value("rollout-flag", False, ctx):
                    true_count += 1

            # With 50% rollout, expect roughly 500 (allow 10% variance)
            ratio = true_count / total
            assert 0.4 <= ratio <= 0.6, f"Expected ~50% but got {ratio*100}%"


class TestAllFlags:
    """Tests for all_flags method."""

    def test_all_flags_returns_all(self, mock_server):
        flags = [
            {
                "id": "flag-1",
                "key": "flag-a",
                "defaultValue": False,
                "hashingAttribute": "key",
                "environments": {"env-123": {"enabled": True}},
                "rules": [{"id": "r1", "serveValue": True, "priority": 1}],
            },
            {
                "id": "flag-2",
                "key": "flag-b",
                "defaultValue": "off",
                "hashingAttribute": "key",
                "environments": {"env-123": {"enabled": True}},
                "rules": [{"id": "r2", "serveValue": "on", "priority": 1}],
            },
        ]
        MockServerHandler.definitions = flags

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123")
            all_flags = client.all_flags(ctx)

            assert "flag-a" in all_flags
            assert "flag-b" in all_flags
            assert all_flags["flag-a"] is True
            assert all_flags["flag-b"] == "on"


class TestHashPercentage:
    """Tests for hash percentage calculation."""

    def test_hash_percentage_range(self):
        """Hash percentage should always be 0-100."""
        from litegate.client import LiteGateClient

        client = LiteGateClient.__new__(LiteGateClient)

        for i in range(1000):
            result = client._hash_percentage(f"test-input-{i}")
            assert 0 <= result <= 100, f"Hash {result} out of range"

    def test_hash_percentage_deterministic(self):
        """Same input should produce same hash."""
        from litegate.client import LiteGateClient

        client = LiteGateClient.__new__(LiteGateClient)

        input_str = "user-123:flag-abc"
        result1 = client._hash_percentage(input_str)
        result2 = client._hash_percentage(input_str)

        assert result1 == result2

    def test_hash_percentage_distribution(self):
        """Hash should produce reasonable distribution."""
        from litegate.client import LiteGateClient

        client = LiteGateClient.__new__(LiteGateClient)

        buckets = [0] * 10  # 0-10, 10-20, ..., 90-100

        for i in range(10000):
            result = client._hash_percentage(f"user-{i}")
            bucket = min(int(result / 10), 9)
            buckets[bucket] += 1

        # Each bucket should have roughly 1000 (allow 20% variance)
        for bucket_count in buckets:
            assert 800 <= bucket_count <= 1200, f"Bucket has {bucket_count}, expected ~1000"


class TestEvaluationResult:
    """Tests for evaluation result details."""

    def test_evaluate_returns_result(self, mock_server, flag_with_rule):
        MockServerHandler.definitions = [flag_with_rule]

        with LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0,
        ) as client:
            ctx = Context(key="user-123", attributes={"plan": "premium"})
            result = client.evaluate("premium-feature", ctx)

            assert result is not None
            assert result.flag_key == "premium-feature"
            assert result.value is True
            assert result.reason == "rule_match"
            assert result.rule_id == "rule-1"
            assert result.rule_name == "Premium Users"


class TestPolling:
    """Tests for background polling."""

    def test_polling_updates_definitions(self, mock_server):
        initial_flag = {
            "id": "flag-1",
            "key": "dynamic-flag",
            "defaultValue": False,
            "hashingAttribute": "key",
            "environments": {"env-123": {"enabled": True}},
            "rules": [{"id": "r1", "serveValue": False, "priority": 1}],
        }
        MockServerHandler.definitions = [initial_flag]

        client = LiteGateClient(
            sdk_key="sdk_test_key",
            base_url=mock_server,
            polling_interval=0.1,  # 100ms polling
        )
        client.start()

        ctx = Context(key="user-123")

        # Initial value
        assert client.bool_value("dynamic-flag", True, ctx) is False

        # Update server response
        updated_flag = initial_flag.copy()
        updated_flag["rules"] = [{"id": "r1", "serveValue": True, "priority": 1}]
        MockServerHandler.definitions = [updated_flag]

        # Wait for polling to update
        time.sleep(0.2)

        # Should now return updated value
        assert client.bool_value("dynamic-flag", False, ctx) is True

        client.stop()
