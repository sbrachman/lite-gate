"""Evaluation context for flag evaluation."""

from dataclasses import dataclass, field
from typing import Any, Dict, Optional


@dataclass
class EntityContext:
    """Context for a single entity (user, tenant, device, etc.)."""

    key: str
    """Unique identifier for this entity."""

    attributes: Dict[str, Any] = field(default_factory=dict)
    """Additional attributes for targeting."""

    def to_dict(self) -> Dict[str, Any]:
        """Convert to dictionary for API requests."""
        return {
            "key": self.key,
            "attributes": self.attributes,
        }


@dataclass
class Context:
    """Evaluation context containing entities and their attributes.

    Example:
        # Simple user context
        context = Context(key="user-123")

        # User with attributes
        context = Context(
            key="user-123",
            attributes={"country": "US", "plan": "premium"}
        )

        # Multi-entity context
        context = Context(
            key="user-123",
            entities={
                "tenant": EntityContext(key="org-456", attributes={"plan": "enterprise"}),
                "device": EntityContext(key="device-789", attributes={"platform": "ios"}),
            }
        )
    """

    key: str
    """Primary entity key (typically user ID)."""

    attributes: Dict[str, Any] = field(default_factory=dict)
    """Attributes for the primary entity."""

    entities: Dict[str, EntityContext] = field(default_factory=dict)
    """Additional entities for multi-context evaluation."""

    def with_attribute(self, key: str, value: Any) -> "Context":
        """Add an attribute to the primary entity."""
        self.attributes[key] = value
        return self

    def with_entity(
        self,
        kind: str,
        key: str,
        attributes: Optional[Dict[str, Any]] = None,
    ) -> "Context":
        """Add an entity to the context."""
        self.entities[kind] = EntityContext(
            key=key,
            attributes=attributes or {},
        )
        return self

    def to_dict(self) -> Dict[str, Any]:
        """Convert to dictionary for API requests."""
        entities = {
            "user": EntityContext(key=self.key, attributes=self.attributes).to_dict(),
        }
        for kind, entity in self.entities.items():
            entities[kind] = entity.to_dict()

        return {"entities": entities}
