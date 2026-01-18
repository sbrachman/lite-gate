import sys
from unittest.mock import MagicMock

# Mock httpx to avoid installation requirement for evaluator tests
sys.modules["httpx"] = MagicMock()

import json
import os
import unittest
from pathlib import Path
from typing import Any, Dict

from litegate.evaluator import _evaluator
from litegate.context import Context, EntityContext
from litegate.types import Rule

class TestCompliance(unittest.TestCase):
    def setUp(self):
        # Locate compliance.json relative to this file
        # Assuming running from sdks/python or root
        current_dir = Path(__file__).parent.absolute()
        
        # Try to find the spec file by walking up
        spec_path = None
        for parent in [current_dir] + list(current_dir.parents):
            candidate = parent / "tests" / "spec" / "compliance.json"
            if candidate.exists():
                spec_path = candidate
                break
        
        if not spec_path:
             # Fallback for when running from project root
             spec_path = Path("tests/spec/compliance.json").absolute()

        if not spec_path.exists():
            self.fail(f"Could not find compliance.json at {spec_path}")

        with open(spec_path, "r") as f:
            self.suite = json.load(f)

    def test_compliance(self):
        for test_case in self.suite["tests"]:
            with self.subTest(name=test_case["name"]):
                condition = test_case["condition"]
                attributes = test_case["attributes"]
                expected = test_case["expected"]

                # Construct Context from attributes
                # The spec uses a nested structure: "attributes": { "user": { "age": 25 } }
                # The Python SDK Context expects: key, attributes={}, entities={}
                
                # We need to extract the primary 'user' entity if present, or just treat first entity as primary?
                # The Go/JS SDKs flatten this. The Python SDK build_attributes also flattens.
                # Let's see how Python SDK expects context.
                
                # From evaluator.py:
                # _build_attributes takes context.attributes (for "user.") and context.entities (for "entity_kind.")
                
                user_attrs = attributes.get("user", {})
                user_key = user_attrs.pop("key", "test-user") # Default key if not in spec
                
                entities = {}
                for kind, attrs in attributes.items():
                    if kind == "user":
                        continue
                    entity_key = attrs.pop("key", "test-entity")
                    entities[kind] = EntityContext(key=entity_key, attributes=attrs)

                ctx = Context(
                    key=user_key,
                    attributes=user_attrs,
                    entities=entities
                )

                # Mock a Rule object
                rule = Rule(
                    id="test-rule",
                    name="Test Rule",
                    condition=condition,
                    serve_value=True, # Dummy
                    rollout_percentage=None,
                    priority=0
                )

                result = _evaluator.evaluate(rule, ctx)
                self.assertEqual(result, expected, f"Failed: {test_case['name']} (Condition: {condition})")

if __name__ == "__main__":
    unittest.main()
