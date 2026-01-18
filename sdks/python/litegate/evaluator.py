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
        """Evaluate a simple expression."""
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

        # Handle functions
        # Pattern: func_name(arg) op value OR func_name(arg) > value
        # Simple regex to detect function call at start
        func_match = re.match(r"^(\w+)\((.+?)\)\s*(.*)", expression)
        if func_match:
            func_name = func_match.group(1).lower()
            arg = func_match.group(2).strip()
            rest = func_match.group(3).strip()

            if func_name in ("len", "lower", "upper", "percent"):
                try:
                    resolved_arg = self._resolve_value(arg, attributes)
                    
                    if func_name == "len":
                         if isinstance(resolved_arg, (str, list, dict)):
                             val = len(resolved_arg)
                         else:
                             return False
                    elif func_name == "lower":
                         if isinstance(resolved_arg, str):
                             val = resolved_arg.lower()
                         else:
                             return False
                    elif func_name == "upper":
                         if isinstance(resolved_arg, str):
                             val = resolved_arg.upper()
                         else:
                             return False
                    elif func_name == "percent":
                         # Simple hash similar to JS implementation
                         s = str(resolved_arg)
                         hash_val = 2166136261
                         for char in s:
                             hash_val ^= ord(char)
                             hash_val = (hash_val * 16777619) & 0xFFFFFFFF
                         val = (hash_val / 4294967295) * 100
                    
                    # If there's no operator after function, return boolean-ness of value
                    if not rest:
                        return bool(val)

                    # Otherwise, evaluate the rest "op value" against the computed `val`
                    # We can reuse existing logic by constructing a temporary expression "val op rest"
                    # But `val` is already computed. We need to parse "op value" from `rest`.
                    
                    # Try comparison operators
                    for op, func in self.OPERATORS.items():
                        if rest.startswith(op):
                            right_str = rest[len(op):].strip()
                            right_val = self._resolve_value(right_str, attributes)
                            
                            if right_val is None: 
                                return False

                            try:
                                return func(val, right_val)
                            except TypeError:
                                return False
                    
                    return False
                        
                except Exception:
                    return False

        # Try each operator pattern
        # Sort by length descending to ensure <= matches before <
        sorted_ops = sorted(self.OPERATORS.keys(), key=len, reverse=True)
        for op in sorted_ops:
            func = self.OPERATORS[op]
            if op in expression:
                result = self._evaluate_comparison(expression, op, func, attributes)
                if result is not None:
                    return result

        # Try string operators
        expression_lower = expression.lower()
        for op, func in self.STRING_OPERATORS.items():
            if op in expression_lower:
                result = self._evaluate_string_op(expression, op, func, attributes)
                if result is not None:
                    return result

        # Try "in" operator for membership
        if " in " in expression_lower:
            result = self._evaluate_in(expression, attributes)
            if result is not None:
                return result

        # Try "not in" operator
        if " not in " in expression_lower:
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
        match = re.match(pattern, expression, re.IGNORECASE)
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
        match = re.match(pattern, expression, re.IGNORECASE)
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
                # Check if it looks like a float, not an attribute path like "user.age"
                # If parsed as float, it returns. If not, we fall through to attribute lookup.
                # However, "user.age" will fail float(), so this is fine.
                return float(value_str)
            return int(value_str)
        except ValueError:
            pass

        # Attribute reference
        # Support deep traversal: "request.headers.content_type"
        if value_str in attributes:
             return attributes[value_str]
        
        # If not found directly, try deep traversal from known roots (attribute prefixes)
        # attributes keys include "user.xxx", "request.xxx" etc.
        # But if we have "request.headers.content_type", attributes might have "request.headers" as a Dict.
        
        parts = value_str.split(".")
        if len(parts) > 1:
            # Try to match largest possible prefix that exists in attributes
            # e.g. for "request.headers.content_type"
            # check "request.headers.content_type" (already checked)
            # check "request.headers" -> then lookup "content_type"
            # check "request" -> then lookup "headers.content_type"
            
            # Since _build_attributes flattens one level (e.g. "request.headers"), 
            # we should check if "request.headers" is in attributes and is a dict.
            
            # Simple recursive lookup
            # Try finding root object
            root = parts[0]
            # Depending on how _build_attributes works, the root object might be keyed as "root" or "root."?
            # _build_attributes adds "user.key", "user.attributes...", and "entity.key", "entity.attributes..."
            # It also adds raw keys from user attributes.
            
            # Let's try iterating prefixes
            current_obj = None
            remaining_path = []
            
            # Strategy: look for key in attributes matching segments
            for i in range(len(parts), 0, -1):
                prefix = ".".join(parts[:i])
                if prefix in attributes:
                    current_obj = attributes[prefix]
                    remaining_path = parts[i:]
                    break
            
            if current_obj is not None:
                # Traverse remaining path
                for key in remaining_path:
                     if isinstance(current_obj, dict) and key in current_obj:
                         current_obj = current_obj[key]
                     else:
                         return None
                return current_obj

        return None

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
