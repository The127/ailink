// Package launcher tests the plugin's scripts, which fetch ailink and run it.
package launcher

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const repository = "../.."

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`

func binaryName() string {
	name := "ailink_" + runtime.GOOS + "_" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	return name
}

func version(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(repository, "plugin", "launch", "VERSION"))
	require.NoError(t, err)

	return strings.TrimSpace(string(data))
}

// built is the real program, built once. The mcp command runs no database
// query, so it works without golinq.
var built = func() func(t *testing.T) []byte {
	var data []byte

	return func(t *testing.T) []byte {
		t.Helper()

		if data == nil {
			path := filepath.Join(t.TempDir(), binaryName())
			output, err := exec.CommandContext(t.Context(), "go", "build", "-o", path, repository).CombinedOutput() //nolint:gosec // the test makes these itself
			require.NoError(t, err, string(output))

			data, err = os.ReadFile(path) //nolint:gosec // the test makes these itself
			require.NoError(t, err)
		}

		return data
	}
}()

// release serves a release like GitHub does, and counts the downloads.
func release(t *testing.T, binary []byte, checksummed []byte) (base string, downloads *atomic.Int32) {
	t.Helper()

	sum := sha256.Sum256(checksummed)
	sums := hex.EncodeToString(sum[:]) + "  " + binaryName() + "\n"
	folder := "/v" + version(t) + "/"
	downloads = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case folder + binaryName():
			downloads.Add(1)

			_, _ = w.Write(binary)
		case folder + "SHA256SUMS":
			_, _ = w.Write([]byte(sums))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL, downloads
}

// launch starts the plugin's script the way Claude Code does, asks it to
// initialize and returns the first line it answers.
func launch(t *testing.T, base, data string) (answer string, problems string) {
	t.Helper()

	script, err := filepath.Abs(filepath.Join(repository, "plugin", "launch", "ailink"))
	require.NoError(t, err)

	if runtime.GOOS == "windows" {
		script += ".cmd"
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	command := exec.CommandContext(ctx, script, "mcp", "-server", "http://localhost:1") //nolint:gosec // the test makes these itself

	command.Env = append(os.Environ(), "CLAUDE_PLUGIN_DATA="+data, "AILINK_DOWNLOAD_BASE="+base)

	var stderr strings.Builder

	command.Stderr = &stderr
	input, err := command.StdinPipe()
	require.NoError(t, err)
	output, err := command.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, command.Start())

	_, _ = input.Write([]byte(initialize + "\n"))
	answer, _ = bufio.NewReader(output).ReadString('\n')

	// The server ends when its input does.
	_ = input.Close()
	_ = command.Wait()

	return answer, stderr.String()
}

func TestTheLauncherFetchesAilinkOnceAndRunsIt(t *testing.T) {
	// arrange
	base, downloads := release(t, built(t), built(t))
	data := filepath.Join(t.TempDir(), "plugin data")

	// act
	first, problems := launch(t, base, data)
	second, _ := launch(t, base, data)

	// assert: only the answer is on stdout, so Claude Code can read it
	var reply struct{ ID int }
	require.NoError(t, json.Unmarshal([]byte(first), &reply), "answer %q, stderr %s", first, problems)
	assert.Equal(t, 1, reply.ID)
	assert.Equal(t, first, second)
	assert.Equal(t, int32(1), downloads.Load())
}

func TestTheLauncherRefusesAFileThatDoesNotMatchItsChecksum(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), []byte("something else"))
	data := t.TempDir()

	// act
	answer, problems := launch(t, base, data)

	// assert
	assert.Empty(t, answer)
	assert.Contains(t, problems, "checksum")

	left, err := filepath.Glob(filepath.Join(data, version(t), "*"))
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestThePluginAndItsLaunchersAgreeOnTheVersion(t *testing.T) {
	// arrange
	data, err := os.ReadFile(filepath.Join(repository, "plugin", ".claude-plugin", "plugin.json"))
	require.NoError(t, err)

	var manifest struct{ Version string }

	// act
	require.NoError(t, json.Unmarshal(data, &manifest))

	// assert
	assert.Equal(t, version(t), manifest.Version)
}
