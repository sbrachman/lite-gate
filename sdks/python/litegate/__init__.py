"""
LiteGate Python SDK

A Python SDK for the LiteGate feature flag service.

Example usage:

    from litegate import LiteGateClient, Context

    client = LiteGateClient(sdk_key="your-sdk-key")
    client.start()

    context = Context(key="user-123", attributes={"country": "US"})
    is_enabled = client.bool_value("my-feature", False, context)

    client.stop()
"""

from .client import LiteGateClient
from .context import Context, EntityContext
from .types import EvaluationResult, FlagDefinition

__all__ = [
    "LiteGateClient",
    "Context",
    "EntityContext",
    "EvaluationResult",
    "FlagDefinition",
]

__version__ = "1.0.0"
