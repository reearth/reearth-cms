package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	rhttp "github.com/reearth/reearth-cms/worker/internal/adapter/http"
	"github.com/reearth/reearth-cms/worker/internal/usecase/interactor"
	"github.com/reearth/reearth-cms/worker/internal/usecase/repo"
	"github.com/reearth/reearthx/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memWebhookRepo struct{ sent map[string]bool }

func (r *memWebhookRepo) Get(_ context.Context, id string) (bool, error) { return r.sent[id], nil }

func (r *memWebhookRepo) GetAndSet(_ context.Context, id string) (bool, error) {
	found := r.sent[id]
	r.sent[id] = true
	return found, nil
}

func (r *memWebhookRepo) Delete(_ context.Context, id string) error {
	delete(r.sent, id)
	return nil
}

func TestWebhookHandler_LogsOmitSecret(t *testing.T) {
	const (
		secret     = "synthetic-webhook-secret-7f3a9c"
		password   = "synthetic-userinfo-pass-4b1e"
		pathToken  = "synthetic-path-token-9d2c"
		queryToken = "synthetic-query-token-6a8f"
	)

	receiver := func(t *testing.T, status int) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	down := func(t *testing.T) string {
		s := httptest.NewServer(http.NotFoundHandler())
		s.Close()
		return s.URL
	}
	malformedRedirect := func(t *testing.T) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", "/services/T000/B000/"+pathToken+"%zz?token="+queryToken)
			w.WriteHeader(http.StatusFound)
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	withTokens := func(base string) string {
		u, err := url.Parse(base)
		require.NoError(t, err)
		u.User = url.UserPassword("hook-user", password)
		u.Path = "/services/T000/B000/" + pathToken
		u.RawQuery = "token=" + queryToken
		return u.String()
	}

	tests := []struct {
		name string
		url  func(t *testing.T) string
		code int
	}{
		{name: "sent", url: func(t *testing.T) string { return receiver(t, http.StatusOK) + "/hook" }, code: http.StatusOK},
		{name: "receiver error", url: func(t *testing.T) string { return receiver(t, http.StatusInternalServerError) + "/hook" }, code: http.StatusBadRequest},
		{name: "sent with url tokens", url: func(t *testing.T) string { return withTokens(receiver(t, http.StatusOK)) }, code: http.StatusOK},
		{name: "receiver error with url tokens", url: func(t *testing.T) string { return withTokens(receiver(t, http.StatusInternalServerError)) }, code: http.StatusBadRequest},
		{name: "host down with url tokens", url: func(t *testing.T) string { return withTokens(down(t)) }, code: http.StatusBadRequest},
		{name: "malformed redirect with location tokens", url: func(t *testing.T) string { return malformedRedirect(t) + "/hook" }, code: http.StatusBadRequest},
		{name: "invalid url with tokens", url: func(t *testing.T) string { return strings.Replace(withTokens(down(t)), "?", "%zz?", 1) }, code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hookURL := tt.url(t)

			var out bytes.Buffer
			log.SetOutput(&out)
			t.Cleanup(func() { log.SetOutput(log.DefaultOutput) })

			uc := interactor.NewUsecase(&repo.Container{Webhook: &memWebhookRepo{sent: map[string]bool{}}})
			e := initEcho(context.Background(), &ServerConfig{Config: &Config{}}, NewHandler(rhttp.NewController(uc), newTestAuth(validPayload(), nil)))

			data, err := json.Marshal(map[string]any{
				"url":       hookURL,
				"secret":    secret,
				"webhookId": "wh-synthetic-01",
				"eventId":   "ev-synthetic-01",
				"type":      "item.create",
				"data":      map[string]any{"id": "item-1"},
			})
			require.NoError(t, err)
			body, err := json.Marshal(map[string]any{"message": map[string]any{"data": base64.StdEncoding.EncodeToString(data)}})
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/api/webhook", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer good-token")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			assert.Equal(t, tt.code, rec.Code)
			logs := out.String()
			for _, s := range []string{secret, password, pathToken, queryToken} {
				assert.NotContains(t, logs, s)
				assert.NotContains(t, rec.Body.String(), s)
			}
			for _, want := range []string{"ev-synthetic-01", "wh-synthetic-01"} {
				assert.Contains(t, logs, want)
			}
			if u, err := url.Parse(hookURL); err == nil {
				assert.Contains(t, logs, u.Host)
			}
		})
	}
}
