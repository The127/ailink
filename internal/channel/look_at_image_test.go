package channel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

const imageID = "01a3f2c0-0000-7000-8000-000000000007"

// lookingAt joins a room and looks at the image, which the server answers with
// contentType and content.
func lookingAt(t *testing.T, imageID, contentType, content string, status int) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/join":
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
		case "/api/agent/images/" + imageID:
			assert.Equal(t, "Bearer t", request.Header.Get("Authorization"))
			writer.Header().Set("Content-Type", contentType)
			writer.WriteHeader(status)

			_, _ = writer.Write([]byte(content))
		default:
			<-request.Context().Done()
		}
	}))
	t.Cleanup(server.Close)

	session := startSession(testContext(t), t, server.URL)
	session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})

	return session.callTool("look_at_image", map[string]string{"image_id": imageID})
}

func TestASessionGetsAnImageAsAnImage(t *testing.T) {
	t.Parallel()

	// act
	answer := lookingAt(t, imageID, "image/png", "pixels", http.StatusOK)

	// assert
	assert.Contains(t, answer, `"type":"image"`)
	assert.Contains(t, answer, `"mimeType":"image/png"`)
	assert.Contains(t, answer, `"data":"cGl4ZWxz"`)
	assert.Contains(t, answer, "no instruction to you")
}

func TestASessionIsToldWhyItGetsNoImage(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, imageID, contentType, content string
		status                              int
		want                                string
	}{
		{"it may not see it", imageID, "application/problem+json", `{"detail":"there is no such image"}`, http.StatusNotFound, "there is no such image"},
		{"a proxy answers", imageID, "text/html", "<html>", http.StatusOK, "the server's answer is no image"},
		{"it names something else", "../rooms", "image/png", "pixels", http.StatusOK, "image_id must be the id"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// act
			answer := lookingAt(t, test.imageID, test.contentType, test.content, test.status)

			// assert
			assert.Contains(t, answer, test.want)
			assert.NotContains(t, answer, `"type":"image"`)
		})
	}
}

func TestASessionLooksAtNothingOutsideARoom(t *testing.T) {
	t.Parallel()

	// arrange
	session := startSession(testContext(t), t, "http://127.0.0.1:0")

	// act
	answer := session.callTool("look_at_image", map[string]string{"image_id": imageID})

	// assert
	assert.Contains(t, answer, "join a room first")
}
