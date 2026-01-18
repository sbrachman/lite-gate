"""LiteGate Python SDK Client."""

import hashlib
import logging
import threading
import time
from typing import Any, Callable, Dict, Optional, TypeVar

import httpx

from .context import Context
from .types import ClientConfig, EvaluationResult, FlagDefinition

T = TypeVar("T")

logger = logging.getLogger("litegate")


class LiteGateClient:
    """LiteGate feature flag client.

    This client supports both local and remote evaluation modes:

    - **Local evaluation** (server-side): Fetches flag definitions and evaluates
      them locally. Faster but requires a server-side SDK key.
    - **Remote evaluation** (client-side): Sends evaluation requests to the server.
      Works with client-side keys but has network latency.

    Example:
        client = LiteGateClient(sdk_key="your-server-sdk-key")
        client.start()

        context = Context(key="user-123", attributes={"country": "US"})
        is_enabled = client.bool_value("my-feature", False, context)

        client.stop()
    """

    def __init__(
        self,
        sdk_key: Optional[str] = None,
        client_key: Optional[str] = None,
        base_url: str = "http://localhost:8080",
        polling_interval: float = 30.0,
        enable_streaming: bool = False,
        enable_local_evaluation: bool = True,
        timeout: float = 10.0,
        on_ready: Optional[Callable[[], None]] = None,
        on_error: Optional[Callable[[Exception], None]] = None,
        on_flag_change: Optional[Callable[[str], None]] = None,
    ) -> None:
        """Initialize the LiteGate client.

        Args:
            sdk_key: Server-side SDK key for local evaluation.
            client_key: Client-side key for remote evaluation.
            base_url: LiteGate server URL.
            polling_interval: How often to refresh definitions (seconds).
            enable_streaming: Use SSE for real-time updates.
            enable_local_evaluation: Evaluate flags locally (requires sdk_key).
            timeout: Request timeout in seconds.
            on_ready: Callback when client is ready.
            on_error: Callback when an error occurs.
            on_flag_change: Callback when a flag changes.
        """
        self.config = ClientConfig(
            sdk_key=sdk_key,
            client_key=client_key,
            base_url=base_url,
            polling_interval=polling_interval,
            enable_streaming=enable_streaming,
            enable_local_evaluation=enable_local_evaluation,
            timeout=timeout,
        )

        self._on_ready = on_ready
        self._on_error = on_error
        self._on_flag_change = on_flag_change

        self._definitions: Dict[str, FlagDefinition] = {}
        self._definitions_lock = threading.RLock()
        self._ready = threading.Event()
        self._stop_event = threading.Event()
        self._polling_thread: Optional[threading.Thread] = None

        self._http_client = httpx.Client(
            base_url=base_url,
            timeout=timeout,
            headers=self._get_auth_headers(),
        )

    def _get_auth_headers(self) -> Dict[str, str]:
        """Get authentication headers."""
        key = self.config.sdk_key or self.config.client_key
        return {"Authorization": f"Bearer {key}"}

    def start(self) -> None:
        """Start the client and begin fetching flag definitions.

        This method fetches initial flag definitions and starts background
        polling or streaming for updates.
        """
        try:
            self._refresh_definitions()
            self._ready.set()
            if self._on_ready:
                self._on_ready()
        except Exception as e:
            logger.error(f"Failed to fetch initial definitions: {e}")
            if self._on_error:
                self._on_error(e)

        # Start background polling
        if self.config.polling_interval > 0:
            self._polling_thread = threading.Thread(
                target=self._polling_loop,
                daemon=True,
            )
            self._polling_thread.start()

    def stop(self) -> None:
        """Stop the client and clean up resources."""
        self._stop_event.set()
        if self._polling_thread:
            self._polling_thread.join(timeout=5)
        self._http_client.close()

    def wait_for_ready(self, timeout: Optional[float] = None) -> bool:
        """Wait until the client is ready.

        Args:
            timeout: Maximum time to wait in seconds.

        Returns:
            True if the client is ready, False if timeout occurred.
        """
        return self._ready.wait(timeout=timeout)

    def is_ready(self) -> bool:
        """Check if the client is ready."""
        return self._ready.is_set()

    def bool_value(
        self,
        flag_key: str,
        default_value: bool,
        context: Context,
    ) -> bool:
        """Get a boolean flag value.

        Args:
            flag_key: The flag key.
            default_value: Default value if flag is not found.
            context: Evaluation context.

        Returns:
            The flag value.
        """
        result = self.evaluate(flag_key, context)
        if result is None or result.value is None:
            return default_value
        if isinstance(result.value, bool):
            return result.value
        return default_value

    def string_value(
        self,
        flag_key: str,
        default_value: str,
        context: Context,
    ) -> str:
        """Get a string flag value."""
        result = self.evaluate(flag_key, context)
        if result is None or result.value is None:
            return default_value
        if isinstance(result.value, str):
            return result.value
        return default_value

    def int_value(
        self,
        flag_key: str,
        default_value: int,
        context: Context,
    ) -> int:
        """Get an integer flag value."""
        result = self.evaluate(flag_key, context)
        if result is None or result.value is None:
            return default_value
        if isinstance(result.value, (int, float)):
            return int(result.value)
        return default_value

    def float_value(
        self,
        flag_key: str,
        default_value: float,
        context: Context,
    ) -> float:
        """Get a float flag value."""
        result = self.evaluate(flag_key, context)
        if result is None or result.value is None:
            return default_value
        if isinstance(result.value, (int, float)):
            return float(result.value)
        return default_value

    def json_value(
        self,
        flag_key: str,
        default_value: T,
        context: Context,
    ) -> T:
        """Get a JSON flag value."""
        result = self.evaluate(flag_key, context)
        if result is None or result.value is None:
            return default_value
        return result.value  # type: ignore

    def evaluate(
        self,
        flag_key: str,
        context: Context,
    ) -> Optional[EvaluationResult]:
        """Evaluate a flag and return the full result.

        Args:
            flag_key: The flag key.
            context: Evaluation context.

        Returns:
            Evaluation result, or None if flag not found.
        """
        if self.config.enable_local_evaluation:
            with self._definitions_lock:
                definition = self._definitions.get(flag_key)
            if definition:
                return self._evaluate_local(definition, context)

        return None

    def evaluate_remote(
        self,
        flag_key: str,
        context: Context,
    ) -> EvaluationResult:
        """Evaluate a flag remotely.

        Args:
            flag_key: The flag key.
            context: Evaluation context.

        Returns:
            Evaluation result.
        """
        response = self._http_client.post(
            "/sdk/v1/evaluate",
            json={
                "flagKey": flag_key,
                "context": context.to_dict(),
            },
        )
        response.raise_for_status()
        data = response.json()

        return EvaluationResult(
            flag_key=data.get("flagKey", flag_key),
            value=data.get("value"),
            reason=data.get("reason", "remote"),
            rule_id=data.get("ruleId"),
            rule_name=data.get("ruleName"),
        )

    def all_flags(self, context: Context) -> Dict[str, Any]:
        """Get all flag values.

        Args:
            context: Evaluation context.

        Returns:
            Dictionary of flag key to value.
        """
        flags: Dict[str, Any] = {}
        with self._definitions_lock:
            for key, definition in self._definitions.items():
                result = self._evaluate_local(definition, context)
                flags[key] = result.value
        return flags

    def _evaluate_local(
        self,
        definition: FlagDefinition,
        context: Context,
    ) -> EvaluationResult:
        """Evaluate a flag locally using the cached definition."""
        result = EvaluationResult(
            flag_key=definition.key,
            value=definition.default_value,
            reason="default",
        )

        # Get environment settings
        env_ids = list(definition.environments.keys())
        if not env_ids:
            result.reason = "no_environment"
            return result

        env_settings = definition.environments[env_ids[0]]
        if not env_settings.enabled:
            result.reason = "disabled"
            return result

        # Check rollout percentage
        if (
            env_settings.rollout_percentage is not None
            and env_settings.rollout_percentage < 100
        ):
            hash_input = f"{definition.key}:{context.key}"
            score = self._hash_percentage(hash_input)
            if score > env_settings.rollout_percentage:
                result.reason = "rollout_excluded"
                return result

        # Evaluate rules (simplified)
        for rule in definition.rules:
            if rule.serve_value is not None:
                result.value = rule.serve_value
                result.rule_id = rule.id
                result.rule_name = rule.name
                result.reason = "rule_match"
                return result

        return result

    def _hash_percentage(self, input_str: str) -> float:
        """Hash a string to a percentage (0-100)."""
        hash_bytes = hashlib.sha256(input_str.encode()).digest()
        # Use first 4 bytes as unsigned int
        hash_int = int.from_bytes(hash_bytes[:4], byteorder="big", signed=False)
        # Convert to percentage
        return (hash_int % 10000) / 100

    def _refresh_definitions(self) -> None:
        """Fetch flag definitions from the server."""
        if not self.config.sdk_key:
            return

        response = self._http_client.get("/sdk/v1/definitions")
        response.raise_for_status()

        data = response.json()
        new_definitions: Dict[str, FlagDefinition] = {}

        for item in data:
            definition = FlagDefinition.from_dict(item)
            new_definitions[definition.key] = definition

        with self._definitions_lock:
            self._definitions = new_definitions

        logger.debug(f"Refreshed {len(new_definitions)} flag definitions")

    def _polling_loop(self) -> None:
        """Background polling loop."""
        while not self._stop_event.wait(timeout=self.config.polling_interval):
            try:
                self._refresh_definitions()
            except Exception as e:
                logger.error(f"Failed to refresh definitions: {e}")
                if self._on_error:
                    self._on_error(e)

    def __enter__(self) -> "LiteGateClient":
        """Context manager entry."""
        self.start()
        return self

    def __exit__(self, *args: Any) -> None:
        """Context manager exit."""
        self.stop()
