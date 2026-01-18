"""Simple rule evaluator for local flag evaluation.

This module provides a basic expression evaluator for targeting rules.
It supports common operators and can evaluate conditions against user attributes.

Note: This is a simplified evaluator. For complex CEL expressions,
use remote evaluation or the Go SDK.
"""

import operator
import re
from typing import Any, Callable, Dict, Optional

from .context import Context
from .types import Rule


class RuleEvaluator:
    """Evaluates targeting rules against a context.

    Supports the following operators:
    - Comparison: ==, !=, <, <=, >, >=
    - String: contains, startswith, endswith, matches
    - Membership: in, not_in
    - Logical: and, or (basic support)

    Example expressions:
    - user.email == "test@example.com"
    - user.country in ["US", "CA"]
    - user.plan == "premium"
    - user.age >= 18
    """

    # Comparison operators
    OPERATORS: Dict[str, Callable[[Any, Any], bool]] = {
        "==": operator.eq,
        "!=": operator.ne,
        "<": operator.lt,
        "<=": operator.le,
        ">": operator.gt,
        ">=": operator.ge,
    }

    # String operators
    STRING_OPERATORS: Dict[str, Callable[[str, str], bool]] = {
        "contains": lambda a, b: b in a,
        "startswith": lambda a, b: a.startswith(b),
        "endswith": lambda a, b: a.endswith(b),
    }

    def __init__(self) -> None:
        """Initialize the evaluator."""
        pass

    def evaluate(self, rule: Rule, context: Context) -> bool:
        """Evaluate a rule against the given context.

        Args:
            rule: The rule to evaluate.
            context: The evaluation context.

        Returns:
            True if the rule matches, False otherwise.
        """
        condition = rule.condition.strip()

        # Empty condition always matches
        if not condition:
            return True

        # Build attributes dict
        attributes = self._build_attributes(context)

        try:
            return self._evaluate_expression(condition, attributes)
        except Exception:
            # If evaluation fails, rule doesn't match
            return False

    def _build_attributes(self, context: Context) -> Dict[str, Any]:
        """Build a flat attributes dictionary from context."""
        attrs: Dict[str, Any] = {
            "key": context.key,
        }

        # Add primary entity attributes with "user." prefix
        for key, value in context.attributes.items():
            attrs[f"user.{key}"] = value
            # Also add without prefix for convenience
            attrs[key] = value

        # Add other entities
        for entity_kind, entity in context.entities.items():
            attrs[f"{entity_kind}.key"] = entity.key
            for key, value in entity.attributes.items():
                attrs[f"{entity_kind}.{key}"] = value

        return attrs

    def _evaluate_expression(
        self,
        expression: str,
        attributes: Dict[str, Any],
    ) -> bool:
        """Evaluate a simple expression.

        Args:
            expression: The expression string.
            attributes: Attribute values for substitution.

        Returns:
            True if expression evaluates to True.
        """
        # Handle "and" - split and evaluate both sides
        if " and " in expression.lower():
            parts = re.split(r"\s+and\s+", expression, flags=re.IGNORECASE)
            return all(
                self._evaluate_expression(part.strip(), attributes) for part in parts
            )

        # Handle "or" - split and evaluate both sides
        if " or " in expression.lower():
            parts = re.split(r"\s+or\s+", expression, flags=re.IGNORECASE)
            return any(
                self._evaluate_expression(part.strip(), attributes) for part in parts
            )

        # Try each operator pattern
        for op, func in self.OPERATORS.items():
            if op in expression:
                result = self._evaluate_comparison(expression, op, func, attributes)
                if result is not None:
                    return result

        # Try string operators
        for op, func in self.STRING_OPERATORS.items():
            if op in expression:
                result = self._evaluate_string_op(expression, op, func, attributes)
                if result is not None:
                    return result

        # Try "in" operator for membership
        if " in " in expression:
            result = self._evaluate_in(expression, attributes)
            if result is not None:
                return result

        # Try "not in" operator
        if " not in " in expression:
            result = self._evaluate_not_in(expression, attributes)
            if result is not None:
                return result

        return False

    def _evaluate_comparison(
        self,
        expression: str,
        op: str,
        func: Callable[[Any, Any], bool],
        attributes: Dict[str, Any],
    ) -> Optional[bool]:
        """Evaluate a comparison expression."""
        parts = expression.split(op, 1)
        if len(parts) != 2:
            return None

        left = self._resolve_value(parts[0].strip(), attributes)
        right = self._resolve_value(parts[1].strip(), attributes)

        if left is None or right is None:
            return False

        try:
            return func(left, right)
        except TypeError:
            return False

    def _evaluate_string_op(
        self,
        expression: str,
        op: str,
        func: Callable[[str, str], bool],
        attributes: Dict[str, Any],
    ) -> Optional[bool]:
        """Evaluate a string operation."""
        # Pattern: attribute.path op "value" or attribute.path op value
        pattern = rf"([\w.]+)\s+{op}\s+(.+)"
        match = re.match(pattern, expression, re.IGNORECASE)
        if not match:
            return None

        attr_path = match.group(1).strip()
        value_str = match.group(2).strip()

        left = self._resolve_value(attr_path, attributes)
        right = self._resolve_value(value_str, attributes)

        if not isinstance(left, str) or not isinstance(right, str):
            return False

        return func(left, right)

    def _evaluate_in(
        self,
        expression: str,
        attributes: Dict[str, Any],
    ) -> Optional[bool]:
        """Evaluate an 'in' membership expression."""
        # Pattern: attribute.path in [values] or attribute in [values]
        pattern = r"([\w.]+)\s+in\s+\[(.+)\]"
        match = re.match(pattern, expression)
        if not match:
            return None

        attr_path = match.group(1).strip()
        values_str = match.group(2).strip()

        left = self._resolve_value(attr_path, attributes)
        if left is None:
            return False

        # Parse the list of values
        values = self._parse_list(values_str)

        return left in values

    def _evaluate_not_in(
        self,
        expression: str,
        attributes: Dict[str, Any],
    ) -> Optional[bool]:
        """Evaluate a 'not in' membership expression."""
        pattern = r"([\w.]+)\s+not\s+in\s+\[(.+)\]"
        match = re.match(pattern, expression)
        if not match:
            return None

        attr_path = match.group(1).strip()
        values_str = match.group(2).strip()

        left = self._resolve_value(attr_path, attributes)
        if left is None:
            return True  # Missing attribute is "not in" any list

        values = self._parse_list(values_str)

        return left not in values

    def _resolve_value(
        self,
        value_str: str,
        attributes: Dict[str, Any],
    ) -> Any:
        """Resolve a value from string, either literal or attribute reference."""
        value_str = value_str.strip()

        # String literal (quoted)
        if (value_str.startswith('"') and value_str.endswith('"')) or (
            value_str.startswith("'") and value_str.endswith("'")
        ):
            return value_str[1:-1]

        # Boolean literals
        if value_str.lower() == "true":
            return True
        if value_str.lower() == "false":
            return False

        # None/null
        if value_str.lower() in ("none", "null"):
            return None

        # Numeric literals
        try:
            if "." in value_str:
                return float(value_str)
            return int(value_str)
        except ValueError:
            pass

        # Attribute reference
        return attributes.get(value_str)

    def _parse_list(self, list_str: str) -> list:
        """Parse a list string like '"a", "b", "c"' into Python list."""
        values = []
        for item in list_str.split(","):
            item = item.strip()
            if (item.startswith('"') and item.endswith('"')) or (
                item.startswith("'") and item.endswith("'")
            ):
                values.append(item[1:-1])
            elif item.lower() == "true":
                values.append(True)
            elif item.lower() == "false":
                values.append(False)
            else:
                try:
                    if "." in item:
                        values.append(float(item))
                    else:
                        values.append(int(item))
                except ValueError:
                    values.append(item)
        return values


# Module-level evaluator instance
_evaluator = RuleEvaluator()


def evaluate_rule(rule: Rule, context: Context) -> bool:
    """Evaluate a rule against a context.

    Args:
        rule: The rule to evaluate.
        context: The evaluation context.

    Returns:
        True if the rule matches.
    """
    return _evaluator.evaluate(rule, context)
