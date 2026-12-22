package launcher

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Claude Code's docs don't say how it finds a plugin's program on each system,
// so this asks Claude Code itself. It needs no login.
func TestClaudeCodeStartsThePlugin(t *testing.T) {
	if _, err := exec.LookPath("claude"); err != nil {
		t.Skip("claude is not on PATH")
	}

	// arrange
	base, _ := release(t, built(t), built(t))
	config := t.TempDir()
	work, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	root, err := filepath.Abs(repository)
	require.NoError(t, err)

	claude := func(arguments ...string) string {
		command := exec.CommandContext(t.Context(), "claude", arguments...) //nolint:gosec // the test makes these itself
		command.Dir = work

		command.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+config, "AILINK_DOWNLOAD_BASE="+base)
		output, err := command.CombinedOutput()
		require.NoError(t, err, string(output))

		return string(output)
	}
	claude("plugin", "marketplace", "add", root)
	claude("plugin", "install", "ailink@ailink", "--config", "server=http://localhost:1")
	trust(t, filepath.Join(config, ".claude.json"), work)

	// act
	listed := claude("mcp", "list")

	// assert
	assert.Regexp(t, `plugin:ailink:ailink: .*Connected`, listed)
}

// trust does what answering Claude Code's folder question does.
func trust(t *testing.T, path, folder string) {
	t.Helper()

	data, err := os.ReadFile(path) //nolint:gosec // the test makes these itself
	require.NoError(t, err)

	var settings map[string]any
	require.NoError(t, json.Unmarshal(data, &settings))

	projects, _ := settings["projects"].(map[string]any)
	if projects == nil {
		projects = map[string]any{}
	}

	for _, key := range []string{folder, filepath.ToSlash(folder)} {
		projects[key] = map[string]any{"hasTrustDialogAccepted": true}
	}

	settings["projects"] = projects
	data, err = json.Marshal(settings)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o600))
}
