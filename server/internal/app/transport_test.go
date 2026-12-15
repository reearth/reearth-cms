package app

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearthx/appx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAuthHeaderRecorder(t *testing.T) (*httptest.Server, <-chan string) {
	t.Helper()

	got := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	return srv, got
}

func getThroughDynamicAuthTransport(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Transport: NewDynamicAuthTransport()}).Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func TestDynamicAuthTransport_M2MRequest(t *testing.T) {
	t.Parallel()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	cfg := newTestM2MConfig(newTestJWKSServer(t, key).URL)
	accounts, gotAuth := newAuthHeaderRecorder(t)

	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("Authorization", "Bearer "+signTestM2MToken(key, map[string]any{
		"email":          m2mTestEmail,
		"email_verified": true,
	}))
	w := httptest.NewRecorder()
	c := echo.New().NewContext(r, w)

	called := false
	err = M2MAuthMiddleware(cfg)(func(c *echo.Context) error {
		called = true
		if err := getThroughDynamicAuthTransport(c.Request().Context(), accounts.URL); err != nil {
			return err
		}
		return c.String(http.StatusOK, "ok")
	})(c)

	require.NoError(t, err)
	require.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, <-gotAuth == "", "M2M token must not be forwarded to the accounts API")
}

func TestDynamicAuthTransport_UserRequest(t *testing.T) {
	t.Parallel()

	accounts, gotAuth := newAuthHeaderRecorder(t)
	ctx := context.WithValue(context.Background(), adapter.ContextAuthInfo, appx.AuthInfo{Token: "user-token"})

	require.NoError(t, getThroughDynamicAuthTransport(ctx, accounts.URL))
	assert.Equal(t, "Bearer user-token", <-gotAuth)
}
