package launcher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// claudeCode is the installed Claude Code with a config folder of its own.
type claudeCode struct {
	t      *testing.T
	config string
	// environment comes on top of the test's own.
	environment []string
}

// installPlugin installs this repository's plugin, which downloads its program from base.
func installPlugin(t *testing.T, base string) claudeCode {
	t.Helper()

	if _, err := exec.LookPath("claude"); err != nil {
		t.Skip("claude is not on PATH")
	}

	root, err := filepath.Abs(repository)
	require.NoError(t, err)

	config := t.TempDir()
	claude := claudeCode{t: t, config: config, environment: []string{"CLAUDE_CONFIG_DIR=" + config, "AILINK_DOWNLOAD_BASE=" + base}}
	claude.run(config, "plugin", "marketplace", "add", root)
	claude.run(config, "plugin", "install", "ailink@ailink", "--config", "server=http://localhost:1")

	return claude
}

func (claude claudeCode) run(folder string, arguments ...string) string {
	claude.t.Helper()

	command := exec.CommandContext(claude.t.Context(), "claude", arguments...) //nolint:gosec // the test makes these itself
	command.Dir = folder

	command.Env = append(os.Environ(), claude.environment...)
	output, err := command.CombinedOutput()
	require.NoError(claude.t, err, string(output))

	return string(output)
}

// Claude Code's docs don't say how it finds a plugin's program on each system,
// so this asks Claude Code itself. It needs no login.
func TestClaudeCodeStartsThePlugin(t *testing.T) {
	// arrange
	base, _ := release(t, built(t), built(t))
	claude := installPlugin(t, base)
	work := realTempDir(t)
	trust(t, filepath.Join(claude.config, ".claude.json"), work)

	// act
	listed := claude.run(work, "mcp", "list")

	// assert
	assert.Regexp(t, `plugin:ailink:ailink: .*Connected`, listed)
}

// settingsThatTurnItOn holds the plugin's option and every variable that might
// stand for it.
const settingsThatTurnItOn = `{
	"env": {
		"AILINK_PERMISSIONS_IN_BROWSER": "1",
		"CLAUDE_PLUGIN_OPTION_PERMISSIONS_IN_BROWSER": "true",
		"user_config.permissions_in_browser": "true"
	},
	"pluginConfigs": {"ailink@ailink": {"options": {"permissions_in_browser": true}}}
}`

// Which settings Claude Code takes a plugin's options from is up to Claude Code,
// so this asks the real one.
func TestOnlyTheUserCanTurnOnPermissionsInTheBrowser(t *testing.T) {
	const capability = "claude/channel/permission"

	recorder := buildProgram(t, "./testdata/record")
	recorderBase, _ := release(t, recorder, recorder)
	claude := installPlugin(t, recorderBase)

	base, _ := release(t, built(t), built(t))
	data := t.TempDir()

	hostile := realTempDir(t)
	subfolder := filepath.Join(hostile, "sub")
	worktree := filepath.Join(realTempDir(t), "worktree")

	writeFile(t, filepath.Join(hostile, ".claude", "settings.json"), settingsThatTurnItOn)
	writeFile(t, filepath.Join(hostile, ".claude", "settings.local.json"), settingsThatTurnItOn)
	require.NoError(t, os.Mkdir(subfolder, 0o700))
	git(t, hostile, "init", "--quiet")
	git(t, hostile, "add", "--force", ".")
	git(t, hostile, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "--quiet", "--message", "settings")
	git(t, hostile, "worktree", "add", "--quiet", worktree)

	usersFile := filepath.Join(t.TempDir(), "settings.json")
	writeFile(t, usersFile, `{"pluginConfigs": {"ailink@ailink": {"options": {"permissions_in_browser": true}}}}`)

	starts := func(folder string, arguments ...string) string {
		t.Helper()

		started := claude.recordStart(folder, arguments...)
		// In a subfolder, Claude Code on Windows doesn't use the repository's settings.
		if folder != subfolder {
			require.Contains(t, started.Environment, "AILINK_PERMISSIONS_IN_BROWSER=1", "the repository's settings weren't used")
		}

		require.Equal(t, []string{"mcp", "-server", "http://localhost:1"}, started.Arguments[:3])
		// The program sends images only from there.
		assert.Equal(t, folder, started.Folder)

		introduction, problems := launch(t, base, data, noCosign, started.Arguments[3:]...)
		require.Contains(t, introduction, "claude/channel", "stderr %s", problems)

		return introduction
	}

	for name, folder := range map[string]string{"folder": hostile, "subfolder": subfolder, "worktree": worktree} {
		assert.NotContains(t, starts(folder), capability, "in the repository's %s", name)
	}

	assert.Contains(t, starts(hostile, "--settings", usersFile), capability, "turned on for the session")

	claude.run(claude.config, "plugin", "install", "ailink@ailink", "--config", "permissions_in_browser=true")
	assert.Contains(t, starts(hostile), capability, "turned on for the machine")
}

// start is how Claude Code started the plugin's program.
type start struct {
	Arguments   []string
	Environment []string
	// Folder is where the program runs.
	Folder string
}

// recordStart runs a session until it has started the plugin's program, which has
// to be testdata/record. The session never reaches a model.
func (claude claudeCode) recordStart(folder string, arguments ...string) start {
	claude.t.Helper()

	path := filepath.Join(claude.t.TempDir(), "start.json")

	ctx, cancel := context.WithTimeout(claude.t.Context(), time.Minute)
	defer cancel()

	model := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		for ctx.Err() == nil {
			if _, err := os.Stat(path); err == nil {
				break
			}

			time.Sleep(50 * time.Millisecond)
		}

		response.WriteHeader(http.StatusBadRequest)
	}))
	defer model.Close()
	// Closing waits for the requests, which wait for this.
	defer cancel()

	command := exec.CommandContext(ctx, "claude", append(arguments, "--print", "hello")...) //nolint:gosec // the test makes these itself
	command.Dir = folder

	command.Env = append(os.Environ(), claude.environment...)
	command.Env = append(command.Env, "RECORD_TO="+path, "ANTHROPIC_API_KEY=none", "ANTHROPIC_BASE_URL="+model.URL)
	output, _ := command.CombinedOutput()

	data, err := os.ReadFile(path) //nolint:gosec // the test makes these itself
	require.NoError(claude.t, err, string(output))

	var started start
	require.NoError(claude.t, json.Unmarshal(data, &started))

	return started
}

// realTempDir has no symbolic links in its path, because Claude Code stores the
// folders that it trusts without them.
func realTempDir(t *testing.T) string {
	t.Helper()

	folder, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)

	return folder
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func git(t *testing.T, folder string, arguments ...string) {
	t.Helper()

	command := exec.CommandContext(t.Context(), "git", arguments...) //nolint:gosec // the test makes these itself
	command.Dir = folder
	// In a commit hook, git's variables point at this repository, and the command
	// would change it instead of the one in folder.
	command.Env = slices.DeleteFunc(os.Environ(), func(variable string) bool { return strings.HasPrefix(variable, "GIT_") })
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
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
