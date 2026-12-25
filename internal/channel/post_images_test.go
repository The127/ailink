package channel_test

import (
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// postingImages joins a room with a session that runs in folder and posts a message
// with the images. It returns what the session is told and what the server got, which
// is empty if nothing was sent.
func postingImages(t *testing.T, folder string, images []map[string]string, answer http.HandlerFunc) (told, sent string) {
	t.Helper()

	bodies := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == "/api/join":
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
		case request.Method == http.MethodPost:
			body, _ := io.ReadAll(request.Body)
			bodies <- string(body)

			answer(writer, request)
		default:
			<-request.Context().Done()
		}
	}))
	t.Cleanup(server.Close)

	session := startSessionIn(testContext(t), t, server.URL, folder)
	session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})
	told = session.callTool("post_message", map[string]any{"text": "it looks like this", "images": images})

	select {
	case sent = <-bodies:
	default:
	}

	return told, sent
}

func serverAnswering(status int, body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)

		_, _ = writer.Write([]byte(body))
	}
}

// folderWithImage is the folder of a session, with the image dialog.png in it.
func folderWithImage(t *testing.T) (folder string, content []byte) {
	t.Helper()

	folder = t.TempDir()
	path := filepath.Join(folder, "dialog.png")
	file, err := os.Create(path) //nolint:gosec // the test makes the path itself
	require.NoError(t, err)
	require.NoError(t, png.Encode(file, image.NewGray(image.Rect(0, 0, 1, 1))))
	require.NoError(t, file.Close())

	content, err = os.ReadFile(path) //nolint:gosec // the test makes the path itself
	require.NoError(t, err)

	return folder, content
}

func TestASessionSendsAnImageFromItsFolder(t *testing.T) {
	t.Parallel()

	// arrange
	folder, content := folderWithImage(t)

	// act
	told, sent := postingImages(t, folder, []map[string]string{{"path": "dialog.png", "description": "the dialog"}},
		serverAnswering(http.StatusOK, `{"images":[{"id":"01a3f2c0-0000-7000-8000-000000000007","description":"the dialog"}]}`))

	// assert
	assert.Contains(t, told, `"posted"`)
	assert.JSONEq(t, `{"text":"it looks like this","images":[{"content":"`+base64.StdEncoding.EncodeToString(content)+`","description":"the dialog"}]}`, sent)
}

func TestASessionSendsNothingIfAnImageIsRefusedOnItsMachine(t *testing.T) {
	t.Parallel()

	folder, _ := folderWithImage(t)
	allowed := map[string]string{"path": "dialog.png", "description": "the dialog"}

	for _, test := range []struct {
		name, folder string
		images       []map[string]string
		want         string
	}{
		{"one is outside of the folder", folder, []map[string]string{allowed, {"path": "../dialog.png", "description": "the dialog"}}, "../dialog.png: only files in the folder of this session"},
		{"one has no description", folder, []map[string]string{allowed, {"path": "dialog.png", "description": " "}}, "describe each image"},
		{"there are too many", folder, []map[string]string{allowed, allowed, allowed, allowed, allowed}, "up to 4 images"},
		{"the folder isn't known", "", []map[string]string{allowed}, "doesn't know the folder"},
		{"the folder is relative", ".", []map[string]string{allowed}, "doesn't know the folder"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// act
			told, sent := postingImages(t, test.folder, test.images, serverAnswering(http.StatusOK, `{}`))

			// assert
			assert.Contains(t, told, test.want)
			assert.Empty(t, sent)
		})
	}
}

func TestASessionIsToldWhenTheServerTakesNoImages(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		answer http.HandlerFunc
		want   []string
	}{
		{"it ignores them", serverAnswering(http.StatusOK, `{"text":"it looks like this"}`), []string{"Only the text was posted", "too old"}},
		{"it takes no body of that size", serverAnswering(http.StatusRequestEntityTooLarge, `{"detail":"request body is too large"}`), []string{"Nothing was posted", "too old"}},
		{"there is no space", serverAnswering(http.StatusConflict, `{"detail":"there is no space for these images"}`), []string{"there is no space for these images"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// arrange
			folder, _ := folderWithImage(t)

			// act
			told, _ := postingImages(t, folder, []map[string]string{{"path": "dialog.png", "description": "the dialog"}}, test.answer)

			// assert
			for _, want := range test.want {
				assert.Contains(t, told, want)
			}
		})
	}
}

func TestASessionIsToldWhatAnImageMustNotShow(t *testing.T) {
	t.Parallel()

	// arrange
	session := startSession(testContext(t), t, "http://127.0.0.1:0")

	// act
	session.send(`{"jsonrpc":"2.0","id":7,"method":"tools/list"}`)

	// assert
	var listed struct {
		Result struct {
			Tools []struct {
				Name        string
				InputSchema json.RawMessage
			}
		}
	}

	require.NoError(t, json.Unmarshal([]byte(session.receive()), &listed))

	for _, tool := range listed.Result.Tools {
		schema := string(tool.InputSchema)
		assert.Equal(t, tool.Name == "post_message", strings.Contains(schema, "a key, a password or a token"), tool.Name)
	}
}
