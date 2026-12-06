package cli_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardRawWireCompatibility(t *testing.T) {
	t.Run("ready implementation", func(t *testing.T) {
		root, base := guardRepository(t)
		writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
			"package a\n\nimport \"example.com/guard/internal/b\"\n\nfunc A() string { return b.B() + \"!\" }\n")
		candidate := commitAll(t, root, "allowed")
		status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
		require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
		raw := guardWireRaw(t, stdout)
		requireGuardWireTopLevel(t, raw)
		require.JSONEq(t, `"pass"`, string(raw["result"]))
		require.JSONEq(t, `"implementation"`, string(raw["classification"]))
		require.JSONEq(t, `true`, string(raw["technicalReady"]))
		policy := guardWireNested(t, raw, "policy")
		require.JSONEq(t, `true`, string(policy["equivalent"]))
		require.JSONEq(t, "[]", string(policy["changes"]))
		require.JSONEq(t, "[]", string(raw["findings"]))
		impact := guardWireNested(t, raw, "candidateImpact")
		require.JSONEq(t, "[]", string(guardWireNested(t, impact, "config")["findings"]))
		require.JSONEq(t, "[]", string(guardWireNested(t, impact, "check")["findings"]))
	})

	t.Run("mixed policy and source", func(t *testing.T) {
		root, base := guardRepository(t)
		writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
		writeFile(t, filepath.Join(root, "valado.yaml"),
			strings.Replace(guardManifest,
				"allow: { components: [b], kinds: [project] }",
				"allow: { components: [b, c], kinds: [project] }", 1))
		candidate := commitAll(t, root, "mixed")
		status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
		require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
		raw := guardWireRaw(t, stdout)
		requireGuardWireTopLevel(t, raw)
		require.JSONEq(t, `"violation"`, string(raw["result"]))
		require.JSONEq(t, `"mixed-change"`, string(raw["classification"]))
		policy := guardWireNested(t, raw, "policy")
		require.JSONEq(t, `false`, string(policy["equivalent"]))
		require.NotEqual(t, "[]", string(policy["changes"]))
		require.NotEqual(t, "[]", string(raw["findings"]))
	})

	t.Run("unavailable snapshot", func(t *testing.T) {
		root, base := guardRepository(t)
		status, stdout, stderr := runGuard(t, root, strings.Repeat("0", 40), "--candidate", base)
		require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
		raw := guardWireRaw(t, stdout)
		requireGuardWireTopLevel(t, raw)
		require.JSONEq(t, `"incomplete"`, string(raw["result"]))
		require.JSONEq(t, `"unknown"`, string(raw["classification"]))
		policy := guardWireNested(t, raw, "policy")
		require.NotContains(t, policy, "equivalent")
		require.JSONEq(t, "[]", string(policy["changes"]))
		require.NotContains(t, raw, "candidateImpact")
		require.NotEqual(t, "[]", string(raw["findings"]))
	})
}

func guardWireRaw(t *testing.T, stdout string) map[string]json.RawMessage {
	t.Helper()
	require.True(t, strings.HasSuffix(stdout, "\n"))
	require.False(t, strings.HasSuffix(stdout, "\n\n"))
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(stdout), &raw))
	return raw
}

func requireGuardWireTopLevel(t *testing.T, raw map[string]json.RawMessage) {
	t.Helper()
	for _, key := range []string{
		"apiVersion", "kind", "result", "classification", "base", "candidate",
		"context", "policy", "paths", "controls", "technicalReady",
		"proposalReviewable", "reviewRequired", "findings",
	} {
		require.Contains(t, raw, key)
	}
	require.NotContains(t, raw, "TechnicalReady")
	require.JSONEq(t, `"valado.soulcodex.link/v1alpha1"`, string(raw["apiVersion"]))
	require.JSONEq(t, `"GuardResult"`, string(raw["kind"]))
}

func guardWireNested(t *testing.T, raw map[string]json.RawMessage, key string) map[string]json.RawMessage {
	t.Helper()
	var value map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw[key], &value))
	return value
}
