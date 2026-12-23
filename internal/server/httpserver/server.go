// Package httpserver serves HTTP until it is told to stop.
package httpserver

import (
	"ailink/internal/server/systemd"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

// Serve answers requests on listener with handler until ctx is done, then waits
// up to timeout for the running ones. It tells notifier when it accepts
// connections and when it stops. The context of every request ends with ctx, so
// that requests which wait for messages don't hold up the shutdown.
func Serve(ctx context.Context, notifier *systemd.Notifier, listener net.Listener, handler http.Handler, timeout time.Duration) error {
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	failed := make(chan error, 1)

	go func() { failed <- server.Serve(listener) }()

	// The listener is open, so a connection made from now on is answered.
	if err := notifier.Ready(); err != nil {
		log.Printf("telling systemd that ailink is ready: %v", err)
	}

	select {
	case err := <-failed:
		return fmt.Errorf("serving: %w", err)
	case <-ctx.Done():
	}

	if err := notifier.Stopping(); err != nil {
		log.Printf("telling systemd that ailink is stopping: %v", err)
	}

	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	if err := server.Shutdown(shutdown); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}

	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serving: %w", err)
	}

	return nil
}
