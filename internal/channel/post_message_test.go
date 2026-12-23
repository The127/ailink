package channel_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASessionSaysWhichMessageItAnswers(t *testing.T) {
	t.Parallel()

	const answered = "01a3f2c0-0000-7000-8000-000000000005"

	for _, test := range []struct {
		name       string
		arguments  map[string]string
		wantSent   []string
		wantAnswer string
	}{
		{"no message", map[string]string{"text": "hi"}, []string{`{"text":"hi"}`}, "posted"},
		{"a message", map[string]string{"text": "hi", "reply_to": answered}, []string{`{"text":"hi","replyTo":"` + answered + `"}`}, "posted"},
		{"something that is no ID", map[string]string{"text": "hi", "reply_to": "sam"}, nil, "reply_to must be the id of a message"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// arrange
			sent := make(chan string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				switch {
				case request.URL.Path == "/api/join":
					_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
				case request.Method == http.MethodPost:
					body, _ := io.ReadAll(request.Body)
					sent <- string(body)

					_, _ = writer.Write([]byte(`{}`))
				default:
					<-request.Context().Done()
				}
			}))
			t.Cleanup(server.Close)

			session := startSession(testContext(t), t, server.URL)
			session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})

			// act
			answer := session.callTool("post_message", test.arguments)

			// assert
			close(sent)

			var got []string
			for body := range sent {
				got = append(got, body)
			}

			assert.Equal(t, test.wantSent, got)
			assert.Contains(t, answer, test.wantAnswer)
		})
	}
}
