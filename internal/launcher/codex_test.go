package launcher

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodexPlugin(t *testing.T) {
	t.Parallel()

	// arrange
	data, err := os.ReadFile(filepath.Join(repository, "plugin", ".codex-plugin", "plugin.json"))
	require.NoError(t, err)

	var manifest struct {
		Version    string
		Hooks      []string
		MCPServers map[string]struct {
			Command, Cwd string
			Args         []string
		}
	}
	require.NoError(t, json.Unmarshal(data, &manifest))

	// act
	server := manifest.MCPServers["ailink"]

	// assert
	assert.Equal(t, version(t), manifest.Version)
	assert.Equal(t, []string{}, manifest.Hooks)
	assert.Equal(t, "sh", server.Command)
	assert.Equal(t, ".", server.Cwd)
	assert.Equal(t, []string{"./launch/codex"}, server.Args)
}

func TestCodexLauncher(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Codex needs a Unix socket")
	}

	// arrange
	home := filepath.Join(t.TempDir(), "codex home")
	require.NoError(t, os.Mkdir(home, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, "ailink-server"), []byte("http://localhost:1\n"), 0o600))

	binary := []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n")
	base, downloads := release(t, binary, binary)
	rejected, _ := cosign(t, 1)
	verified, _ := cosign(t, 0)
	launchCodex := func(check string) (string, error) {
		cmd := exec.CommandContext(t.Context(), "sh", "./launch/codex")
		cmd.Dir = filepath.Join(repository, "plugin")

		cmd.Env = append(os.Environ(), "CODEX_HOME="+home, "AILINK_DOWNLOAD_BASE="+base, "AILINK_COSIGN="+check)
		out, err := cmd.Output()

		return string(out), err
	}

	// act
	refused, err := launchCodex(rejected)
	got, retryErr := launchCodex(verified)

	// assert
	require.Error(t, err)
	assert.Empty(t, refused)
	require.NoError(t, retryErr)
	assert.Equal(t, strings.Join([]string{"mcp", "-server", "http://localhost:1", "-codex-socket", filepath.Join(home, "app-server-control", "app-server-control.sock"), ""}, "\n"), got)
	assert.EqualValues(t, 1, downloads.Load())
}
