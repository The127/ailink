package httpserver_test

import (
	"ailink/internal/server/httpserver"
	"ailink/internal/server/systemd"
	"ailink/internal/server/systemd/systemdtest"
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServeTellsSystemdWhenItAcceptsConnectionsAndWhenItStops(t *testing.T) {
	// arrange
	socket := systemdtest.Listen(t)
	notifier, listener := open(t)
	ctx, stop := context.WithCancel(t.Context())
	served := make(chan error, 1)

	// act
	go func() {
		served <- httpserver.Serve(ctx, notifier, listener, http.NotFoundHandler(), time.Second)
	}()

	ready := systemdtest.Receive(t, socket)
	response, err := http.Get("http://" + listener.Addr().String()) //nolint:noctx // a test's request to itself
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	stop()

	stopping := systemdtest.Receive(t, socket)

	// assert
	require.NoError(t, <-served)
	assert.Equal(t, "READY=1", ready)
	assert.Equal(t, "STOPPING=1", stopping)
}

func TestServeFinishesARunningRequestBeforeItReturns(t *testing.T) {
	// arrange: a request that ends because the server stops, like one that waits for messages
	notifier, listener := open(t)
	ctx, stop := context.WithCancel(t.Context())
	started := make(chan struct{})
	handler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		close(started)
		<-request.Context().Done()
		time.Sleep(100 * time.Millisecond) //nolint:forbidigo // the handler has work left to do

		_, _ = writer.Write([]byte("done"))
	})
	served := make(chan error, 1)
	answered := make(chan string, 1)

	go func() { served <- httpserver.Serve(ctx, notifier, listener, handler, 5*time.Second) }()

	go func() {
		response, err := http.Get("http://" + listener.Addr().String()) //nolint:noctx // a test's request to itself
		if err != nil {
			answered <- err.Error()

			return
		}

		defer func() { _ = response.Body.Close() }()

		body, _ := io.ReadAll(response.Body)
		answered <- string(body)
	}()

	<-started

	// act
	stop()

	err := <-served

	// assert: the answer is already on its way when Serve returns
	require.NoError(t, err)

	select {
	case body := <-answered:
		assert.Equal(t, "done", body)
	case <-time.After(time.Second):
		t.Fatal("the request got no answer")
	}
}

func open(t *testing.T) (*systemd.Notifier, net.Listener) {
	t.Helper()

	notifier, err := systemd.Open()
	require.NoError(t, err)
	t.Cleanup(func() { _ = notifier.Close() })

	var config net.ListenConfig

	listener, err := config.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	return notifier, listener
}
