package channel

import (
	"ailink/internal/wire"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheTokenDoesNotFollowARedirect(t *testing.T) {
	t.Parallel()

	// arrange
	followed := false

	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed = true }))
	defer elsewhere.Close()

	server := httptest.NewServer(http.RedirectHandler(elsewhere.URL, http.StatusTemporaryRedirect))
	defer server.Close()

	// act
	_, err := roomClient{baseURL: server.URL, token: "secret"}.post(t.Context(), wire.PostAsAgent{})

	// assert
	require.Error(t, err)
	assert.False(t, followed)
}
