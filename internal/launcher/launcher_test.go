// Package launcher tests the plugin's scripts, which fetch ailink and run it.
package launcher

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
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
			data = buildProgram(t, repository)
		}

		return data
	}
}()

func buildProgram(t *testing.T, source string) []byte {
	t.Helper()

	path := filepath.Join(t.TempDir(), binaryName())
	output, err := exec.CommandContext(t.Context(), "go", "build", "-o", path, source).CombinedOutput() //nolint:gosec // the test makes these itself
	require.NoError(t, err, string(output))

	data, err := os.ReadFile(path) //nolint:gosec // the test makes these itself
	require.NoError(t, err)

	return data
}

// release serves a release like GitHub does, and counts the downloads.
func release(t *testing.T, binary []byte, checksummed []byte) (base string, downloads *atomic.Int32) {
	t.Helper()

	sum := sha256.Sum256(checksummed)
	sums := hex.EncodeToString(sum[:]) + "  " + binaryName() + "\n"
	folder := "/v" + version(t) + "/"
	downloads = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case folder + binaryName():
			downloads.Add(1)

			_, _ = response.Write(binary)
		case folder + "SHA256SUMS":
			_, _ = response.Write([]byte(sums))
		case folder + "SHA256SUMS.sigstore.json":
			_, _ = response.Write([]byte("{}"))
		default:
			http.NotFound(response, request)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL, downloads
}

// failSignature answers like the release at base, but uses fail for the
// signature until repair is called.
func failSignature(t *testing.T, base string, fail http.HandlerFunc) (failing string, repair func()) {
	t.Helper()

	target, err := url.Parse(base)
	require.NoError(t, err)

	var repaired atomic.Bool

	proxy := httputil.NewSingleHostReverseProxy(target)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, ".sigstore.json") && !repaired.Load() {
			fail(response, request)

			return
		}

		proxy.ServeHTTP(response, request)
	}))
	t.Cleanup(server.Close)

	return server.URL, func() { repaired.Store(true) }
}

func unavailable(response http.ResponseWriter, _ *http.Request) {
	response.WriteHeader(http.StatusServiceUnavailable)
}

// cutOff sends less than it announces, like a connection that breaks.
func cutOff(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Length", "2")
	_, _ = response.Write([]byte("{"))
}

// installed is where the launcher keeps a file of the release.
func installed(t *testing.T, data, name string) string {
	t.Helper()

	return filepath.Join(data, version(t), name)
}

// cosign stands in for the real one, which only accepts signatures of GitHub's
// workflows. It records what it was asked, refuses if the checksums or a part
// of their signature are missing, and otherwise answers with exit.
func cosign(t *testing.T, exit int) (path string, asked func() string) {
	t.Helper()

	folder := t.TempDir()
	log := filepath.Join(folder, "asked")
	path = filepath.Join(folder, "cosign")
	script := fmt.Sprintf("#!/bin/sh\necho \"$@\" >>'%s'\n[ \"$1\" = version ] && exit 0\n[ -s \"$2\" ] && grep -q '{}' \"$4\" || exit 1\nexit %d\n", log, exit)

	if runtime.GOOS == "windows" {
		path += ".cmd"
		script = fmt.Sprintf("@echo off\r\necho %%*>>\"%s\"\r\nif \"%%1\"==\"version\" exit /b 0\r\nif not exist \"%%~2\" exit /b 1\r\nfindstr /c:\"{}\" \"%%~4\" >nul || exit /b 1\r\nexit /b %d\r\n", log, exit)
	}

	require.NoError(t, os.WriteFile(path, []byte(script), 0o700)) //nolint:gosec // the test runs it

	return path, func() string {
		data, _ := os.ReadFile(log) //nolint:gosec // the test makes these itself

		return string(data)
	}
}

// noCosign is a machine without cosign.
const noCosign = "cosign-that-is-not-installed"

// launch starts the plugin's script the way Claude Code does, asks it to
// initialize and returns the first line it answers.
func launch(t *testing.T, base, data, cosignPath string, arguments ...string) (answer string, problems string) {
	t.Helper()

	script, err := filepath.Abs(filepath.Join(repository, "plugin", "launch", "ailink"))
	require.NoError(t, err)

	if runtime.GOOS == "windows" {
		script += ".cmd"
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	arguments = append([]string{"mcp", "-server", "http://localhost:1"}, arguments...)
	command := exec.CommandContext(ctx, script, arguments...) //nolint:gosec // the test makes these itself

	command.Env = append(os.Environ(), "CLAUDE_PLUGIN_DATA="+data, "AILINK_DOWNLOAD_BASE="+base, "AILINK_COSIGN="+cosignPath)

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

	signature, asked := cosign(t, 0)

	// act
	first, problems := launch(t, base, data, signature)
	second, _ := launch(t, base, data, signature)

	// assert: only the answer is on stdout, so Claude Code can read it
	var reply struct{ ID int }
	require.NoError(t, json.Unmarshal([]byte(first), &reply), "answer %q, stderr %s", first, problems)
	assert.Equal(t, 1, reply.ID)
	assert.Equal(t, first, second)
	assert.Equal(t, int32(1), downloads.Load())
	assert.NotContains(t, first, "signature")
	assert.Contains(t, asked(), "--certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main")
	assert.Equal(t, 1, strings.Count(asked(), "verify-blob"))
}

func TestWithoutCosignAilinkRunsAndSaysItCouldNotCheckTheSignature(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), built(t))
	data := t.TempDir()

	// act
	first, problems := launch(t, base, data, noCosign)
	signature, _ := cosign(t, 0)
	afterInstalling, _ := launch(t, base, data, signature)

	// assert
	assert.Contains(t, first, "cosign is not installed", "stderr %s", problems)
	assert.Contains(t, problems, "cosign is not installed")
	assert.NotContains(t, afterInstalling, "signature")
}

func TestAilinkRunsAndWarnsAboutASignatureThatDoesNotVerify(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), built(t))
	data := t.TempDir()
	signature, _ := cosign(t, 1)

	// act
	first, problems := launch(t, base, data, signature)
	second, _ := launch(t, base, data, signature)

	// assert
	assert.Contains(t, first, "did not verify", "stderr %s", problems)
	assert.Contains(t, second, "did not verify")
}

func TestTheLauncherRefusesAFileThatDoesNotMatchItsChecksum(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), []byte("something else"))
	data := t.TempDir()

	// act
	answer, problems := launch(t, base, data, noCosign)

	// assert
	assert.Empty(t, answer)
	assert.Contains(t, problems, "checksum")

	left, err := filepath.Glob(filepath.Join(data, version(t), "*"))
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestASignatureThatFailedToDownloadIsFetchedOnTheNextStart(t *testing.T) {
	t.Setenv("AILINK_REQUIRE_SIGNATURE", "1")

	for name, fail := range map[string]http.HandlerFunc{"unavailable": unavailable, "cut off": cutOff} {
		t.Run(name, func(t *testing.T) {
			// arrange
			release, downloads := release(t, built(t), built(t))
			base, repair := failSignature(t, release, fail)
			data := t.TempDir()
			signature, _ := cosign(t, 0)
			marker := installed(t, data, binaryName()+".verified")

			_, firstProblems := launch(t, base, data, signature)
			require.NoFileExists(t, marker)
			repair()

			// act
			answer, problems := launch(t, base, data, signature)

			// assert
			assert.Contains(t, firstProblems, "could not download the signature")
			assert.Contains(t, answer, `"id":1`, "stderr %s", problems)
			assert.NotContains(t, answer, "signature")
			assert.FileExists(t, marker)
			assert.Equal(t, int32(1), downloads.Load())
		})
	}
}

func TestChecksumsThatAreGoneAreFetchedOnTheNextStart(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), built(t))
	data := t.TempDir()
	signature, _ := cosign(t, 0)

	launch(t, base, data, noCosign)
	require.NoError(t, os.Remove(installed(t, data, "SHA256SUMS")))

	// act
	answer, problems := launch(t, base, data, signature)

	// assert
	assert.Contains(t, answer, `"id":1`, "stderr %s", problems)
	assert.NotContains(t, answer, "signature")
}

func TestASignatureFetchedLaterDoesNotCoverAnotherProgram(t *testing.T) {
	// arrange
	release, _ := release(t, built(t), built(t))
	base, repair := failSignature(t, release, unavailable)
	data := t.TempDir()
	signature, _ := cosign(t, 0)

	launch(t, base, data, signature)
	repair()

	program, err := os.OpenFile(installed(t, data, binaryName()), os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = program.WriteString("changed")
	require.NoError(t, err)
	require.NoError(t, program.Close())

	// act
	answer, problems := launch(t, base, data, signature)

	// assert
	assert.Empty(t, answer)
	assert.Contains(t, problems, "checksum")
	assert.NoFileExists(t, installed(t, data, binaryName()+".verified"))
}

func TestSessionsThatStartTogetherAllGetTheMissingSignature(t *testing.T) {
	// arrange
	release, _ := release(t, built(t), built(t))
	base, repair := failSignature(t, release, unavailable)
	data := t.TempDir()
	signature, _ := cosign(t, 0)

	launch(t, base, data, signature)
	repair()

	for session := range 5 {
		t.Run(fmt.Sprint(session), func(t *testing.T) {
			t.Parallel()

			// act
			answer, problems := launch(t, base, data, signature)

			// assert
			assert.Contains(t, answer, `"id":1`, "stderr %s", problems)
			assert.NotContains(t, answer, "signature")
		})
	}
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

func TestPermissionsAreInTheBrowserOnlyIfThePluginsOptionIsOn(t *testing.T) {
	const capability = "claude/channel/permission"

	base, _ := release(t, built(t), built(t))
	data := t.TempDir()

	// A repository can set environment variables, so they must not count.
	t.Setenv("AILINK_PERMISSIONS_IN_BROWSER", "1")

	for argument, want := range map[string]bool{
		"":                               false,
		"permissions-in-browser=":        false,
		"permissions-in-browser=false":   false,
		"permissions-in-browser=1":       false,
		"permissions-in-browser=true":    true,
		"permissions-in-browser=${user}": false,
	} {
		// act
		answer, problems := launch(t, base, data, noCosign, argument)

		// assert
		require.Contains(t, answer, "claude/channel", "stderr %s", problems)
		assert.Equal(t, want, strings.Contains(answer, capability), "with %q", argument)
	}
}
