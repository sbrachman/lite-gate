package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/litegate/lite-gate/internal/engine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ComplianceTest struct {
	Name       string                 `json:"name"`
	Condition  string                 `json:"condition"`
	Attributes map[string]interface{} `json:"attributes"`
	Expected   bool                   `json:"expected"`
}

type ComplianceSuite struct {
	Tests []ComplianceTest `json:"tests"`
}

func TestCompliance(t *testing.T) {
	// Locate compliance.json relative to this test file
	// Assuming running from project root or similar, best to find the absolute path
	// Adjust path as needed based on where `go test` is run
	specPath := "../../tests/spec/compliance.json"

	// Read spec file
	content, err := os.ReadFile(specPath)
	if err != nil {
		// Fallback: try finding it from current dir if running individual test
		path, _ := os.Getwd()
		specPath = filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(path))), "tests", "spec", "compliance.json")
		content, err = os.ReadFile(specPath)
	}
	require.NoError(t, err, "failed to read compliance.json")

	var suite ComplianceSuite
	err = json.Unmarshal(content, &suite)
	require.NoError(t, err, "failed to parse compliance.json")

	eng := engine.New()

	for _, tc := range suite.Tests {
		t.Run(tc.Name, func(t *testing.T) {
			result, err := eng.Evaluate(tc.Condition, tc.Attributes)
			require.NoError(t, err, "evaluation error for condition: %s", tc.Condition)
			assert.Equal(t, tc.Expected, result, "mismatch for condition: %s", tc.Condition)
		})
	}
}
