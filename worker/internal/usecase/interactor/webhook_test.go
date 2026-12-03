package interactor

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/reearth/reearth-cms/worker/internal/usecase/repo"
	"github.com/reearth/reearth-cms/worker/pkg/webhook"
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

func TestUsecase_SendWebhook_LogOmitsSecret(t *testing.T) {
	const (
		secret     = "synthetic-webhook-secret-7f3a9c"
		queryToken = "synthetic-query-token-6a8f"
	)

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(s.Close)
	u, err := url.Parse(s.URL)
	require.NoError(t, err)
	u.RawQuery = "token=" + queryToken

	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(log.DefaultOutput) })

	uc := NewUsecase(&repo.Container{Webhook: &memWebhookRepo{sent: map[string]bool{}}})
	err = uc.SendWebhook(context.Background(), &webhook.Webhook{
		URL:       u.String(),
		Secret:    secret,
		WebhookID: "wh-synthetic-01",
		EventID:   "ev-synthetic-01",
		EventType: "item.create",
	})
	require.NoError(t, err)

	logs := out.String()
	for _, want := range []string{"event=ev-synthetic-01", "webhook=wh-synthetic-01", "host=" + u.Host} {
		assert.Contains(t, logs, want)
	}
	for _, s := range []string{secret, queryToken} {
		assert.NotContains(t, logs, s)
	}
}
