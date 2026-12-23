package channel_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	firstOnJoining = "01a3f2c0-0000-7000-8000-000000000005"
	firstOfPart    = "01a3f2c0-0000-7000-8000-000000000003"
)

// serverWithHistory answers every question for earlier messages with the same
// part, and passes on where the session asked to start.
func serverWithHistory(t *testing.T) (url string, asked <-chan string) {
	t.Helper()

	starts := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/join":
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t","firstMessageId":"` + firstOnJoining + `"}`))
		case "/api/agent/history":
			starts <- request.URL.Query().Get("before")

			_, _ = writer.Write([]byte(`{"messages":[{"author":"sam","text":"the log is empty"}],"hasOlder":true,"firstMessageId":"` + firstOfPart + `"}`))
		default:
			<-request.Context().Done()
		}
	}))
	t.Cleanup(server.Close)

	return server.URL, starts
}

func TestASessionReadsBackFromWhereItJoinedAndThenFurther(t *testing.T) {
	t.Parallel()

	// arrange
	url, asked := serverWithHistory(t)
	session := startSession(testContext(t), t, url)
	session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})

	// act
	answer := session.callTool("read_earlier_messages", nil)
	session.callTool("read_earlier_messages", map[string]string{"before": firstOfPart})

	// assert
	assert.Contains(t, answer, "the log is empty")
	assert.Contains(t, answer, "before set to "+firstOfPart)
	assert.Equal(t, firstOnJoining, <-asked)
	assert.Equal(t, firstOfPart, <-asked)
}

func TestASessionCannotReadBackOutsideARoomOrFromSomethingElse(t *testing.T) {
	t.Parallel()

	// arrange
	url, asked := serverWithHistory(t)
	session := startSession(testContext(t), t, url)

	// act
	outside := session.callTool("read_earlier_messages", nil)
	session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})
	fromNoID := session.callTool("read_earlier_messages", map[string]string{"before": "x&after=1"})

	// assert
	assert.Contains(t, outside, "join a room first")
	assert.Contains(t, fromNoID, "before must be the ID")
	assert.Empty(t, asked)
}
