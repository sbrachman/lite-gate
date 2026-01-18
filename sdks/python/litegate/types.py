"""Type definitions for the LiteGate SDK."""

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional
from enum import Enum


class FlagType(str, Enum):
    """Type of feature flag value."""

    BOOLEAN = "boolean"
    STRING = "string"
    NUMBER = "number"
    JSON = "json"


@dataclass
class EvaluationResult:
    """Result of evaluating a feature flag."""

    flag_key: str
    """The flag key that was evaluated."""

    value: Any
    """The evaluated value."""

    reason: str
    """Reason for the evaluation result."""

    rule_id: Optional[str] = None
    """ID of the matching rule, if any."""

    rule_name: Optional[str] = None
    """Name of the matching rule, if any."""


@dataclass
class Rule:
    """A targeting rule for a flag."""

    id: str
    name: str
    condition: str
    serve_value: Any
    priority: int
    rollout_percentage: Optional[int] = None


@dataclass
class FlagEnvironment:
    """Flag settings for a specific environment."""

    enabled: bool
    rollout_percentage: Optional[int] = None


@dataclass
class FlagDefinition:
    """Complete flag definition with rules."""

    id: str
    key: str
    name: str
    type: FlagType
    default_value: Any
    hashing_attribute: str
    environments: Dict[str, FlagEnvironment] = field(default_factory=dict)
    rules: List[Rule] = field(default_factory=list)

    @classmethod
    def from_dict(cls, data: Dict[str, Any]) -> "FlagDefinition":
        """Create a FlagDefinition from a dictionary."""
        environments = {}
        for env_id, env_data in data.get("environments", {}).items():
            environments[env_id] = FlagEnvironment(
                enabled=env_data.get("enabled", False),
                rollout_percentage=env_data.get("rolloutPercentage"),
            )

        rules = []
        for rule_data in data.get("rules", []):
            rules.append(
                Rule(
                    id=rule_data["id"],
                    name=rule_data.get("name", ""),
                    condition=rule_data.get("condition", ""),
                    serve_value=rule_data.get("serveValue"),
                    priority=rule_data.get("priority", 0),
                    rollout_percentage=rule_data.get("rolloutPercentage"),
                )
            )

        return cls(
            id=data["id"],
            key=data["key"],
            name=data.get("name", ""),
            type=FlagType(data.get("type", "boolean")),
            default_value=data.get("defaultValue"),
            hashing_attribute=data.get("hashingAttribute", "key"),
            environments=environments,
            rules=rules,
        )


@dataclass
class ClientConfig:
    """Configuration for the LiteGate client."""

    sdk_key: Optional[str] = None
    """Server-side SDK key for local evaluation."""

    client_key: Optional[str] = None
    """Client-side key for remote evaluation."""

    base_url: str = "http://localhost:8080"
    """LiteGate server URL."""

    polling_interval: float = 30.0
    """Polling interval in seconds."""

    enable_streaming: bool = False
    """Enable SSE streaming for real-time updates."""

    enable_local_evaluation: bool = True
    """Enable local evaluation (requires sdk_key)."""

    timeout: float = 10.0
    """Request timeout in seconds."""

    def __post_init__(self) -> None:
        if not self.sdk_key and not self.client_key:
            raise ValueError("Either sdk_key or client_key must be provided")
