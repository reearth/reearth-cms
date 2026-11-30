package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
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
	const secret = "synthetic-webhook-secret-7f3a9c"

	tests := []struct {
		name   string
		status int
		code   int
	}{
		{name: "sent", status: http.StatusOK, code: http.StatusOK},
		{name: "receiver error", status: http.StatusInternalServerError, code: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer receiver.Close()

			var out bytes.Buffer
			log.SetOutput(&out)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			uc := interactor.NewUsecase(nil, &repo.Container{Webhook: &memWebhookRepo{sent: map[string]bool{}}})
			e := initEcho(context.Background(), &ServerConfig{Config: &Config{}}, NewHandler(rhttp.NewController(uc), newTestAuth(validPayload(), nil)))

			data, err := json.Marshal(map[string]any{
				"url":       receiver.URL + "/hook",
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
			assert.NotContains(t, logs, secret)
			u, err := url.Parse(receiver.URL)
			require.NoError(t, err)
			for _, want := range []string{"ev-synthetic-01", "wh-synthetic-01", u.Host} {
				assert.Contains(t, logs, want)
			}
		})
	}
}
