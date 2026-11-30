package webhook

import (
	"context"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSend(t *testing.T) {
	now := time.Date(2022, 10, 10, 1, 1, 1, 1, time.UTC)
	defer util.MockNow(now)()
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	endpoint1 := "https://example.com"
	endpoint2 := "https://example.com/fail"
	w := &Webhook{
		URL:       endpoint1,
		Secret:    "secret",
		Timestamp: now,
		EventID:   "event",
		EventType: "asset.create",
		EventData: `{
			"id": "aaa",
			"name": "name"
		}`,
	}

	httpmock.RegisterResponder("POST", endpoint1, func(req *http.Request) (*http.Response, error) {

		//check signature
		sign := req.Header.Get("Reearth-Signature")
		rawSign := lo.Must(hex.DecodeString(strings.Split(sign, ",")[2]))

		expectedSign := Sign(lo.Must(io.ReadAll(req.Body)), []byte(w.Secret), util.Now(), "v1")
		rawExpectedSign := lo.Must(hex.DecodeString(strings.Split(expectedSign, ",")[2]))

		if !hmac.Equal(rawSign, rawExpectedSign) {
			return nil, errors.New("invalid signature")
		}

		return httpmock.NewStringResponse(200, "hello"), nil
	})

	httpmock.RegisterResponder("POST", endpoint2, httpmock.NewStringResponder(500, `error`))

	// success
	err := Send(context.Background(), w)
	info := httpmock.GetCallCountInfo()
	assert.NoError(t, err)
	assert.Equal(t, 1, info["POST "+endpoint1])

	// should fail
	w.URL = endpoint2
	err = Send(context.Background(), w)
	info = httpmock.GetCallCountInfo()
	assert.Error(t, err)
	assert.Equal(t, 1, info["POST "+endpoint2])
}

func TestWebhook_requestBody(t *testing.T) {
	time := time.Date(2022, 10, 10, 1, 1, 1, 1, time.UTC)

	rawExpected := requestBody{
		ID:        "event",
		Timestamp: time,
		Type:      "asset.create",
		Data: `{
			"id": "aaa",
			"name": "name"
		}`,
	}
	expected, err := json.Marshal(rawExpected)
	assert.NoError(t, err)

	w := &Webhook{
		URL:       "https://example.com",
		Secret:    "secret",
		Timestamp: time,
		EventID:   "event",
		EventType: "asset.create",
		EventData: `{
			"id": "aaa",
			"name": "name"
		}`,
	}

	res, err := w.requestBody()
	assert.NoError(t, err)
	assert.Equal(t, expected, res)

}

func TestSign(t *testing.T) {
	time := time.Date(2022, 10, 10, 1, 1, 1, 1, time.UTC)
	assert.Equal(t, "v1,t=1665363661,df7340aca1823ae160b7f72e3851b4d6da7c026588b467a6c59fd0f7350c1e7f", Sign([]byte("a"), []byte("b"), time, "v1"))
}

func TestWebhook_Host(t *testing.T) {
	assert.Equal(t, "example.com:8443", Webhook{URL: "https://user:pass@example.com:8443/path?token=x"}.Host())
	assert.Equal(t, "", Webhook{URL: "https://example.com/%zz"}.Host())
}

func TestSend_ErrorOmitsURLSecrets(t *testing.T) {
	const (
		password   = "synthetic-userinfo-pass-4b1e"
		pathToken  = "synthetic-path-token-9d2c"
		queryToken = "synthetic-query-token-6a8f"
	)

	withTokens := func(t *testing.T, base string) string {
		u, err := url.Parse(base)
		require.NoError(t, err)
		u.User = url.UserPassword("hook-user", password)
		u.Path = "/services/T000/B000/" + pathToken
		u.RawQuery = "token=" + queryToken
		return u.String()
	}
	receiver := func(t *testing.T, status int) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		t.Cleanup(s.Close)
		return withTokens(t, s.URL)
	}
	down := func(t *testing.T) string {
		s := httptest.NewServer(http.NotFoundHandler())
		s.Close()
		return withTokens(t, s.URL)
	}
	badLocation := "/services/T000/B000/" + pathToken + "%zz?token=" + queryToken
	malformedRedirect := func(t *testing.T) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", badLocation)
			w.WriteHeader(http.StatusFound)
		}))
		t.Cleanup(s.Close)
		return withTokens(t, s.URL)
	}
	badPort := func(t *testing.T) string {
		return strings.Replace(down(t), "127.0.0.1:", "127.0.0.1:x9z1", 1)
	}

	tests := []struct {
		name     string
		url      func(t *testing.T) string
		ctx      func() context.Context
		wantHost bool
		wantIs   error
		wantText string
		absent   []string
	}{
		{name: "receiver error", url: func(t *testing.T) string { return receiver(t, http.StatusInternalServerError) }, wantHost: true},
		{name: "host down", url: down, wantHost: true, wantText: "dial: connection refused"},
		{name: "canceled", url: func(t *testing.T) string { return receiver(t, http.StatusOK) }, ctx: func() context.Context {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx
		}, wantHost: true, wantIs: context.Canceled, wantText: "context canceled"},
		{name: "deadline", url: func(t *testing.T) string { return receiver(t, http.StatusOK) }, ctx: func() context.Context {
			ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
			t.Cleanup(cancel)
			return ctx
		}, wantHost: true, wantIs: context.DeadlineExceeded, wantText: "deadline exceeded"},
		{name: "unparseable url", url: func(t *testing.T) string { return strings.Replace(down(t), "?", "%zz?", 1) }, absent: []string{"%zz", "/services", "hook-user", "token="}},
		{name: "bad port", url: badPort, absent: []string{"x9z1", "/services", "hook-user", "token="}},
		{name: "malformed redirect", url: malformedRedirect, wantHost: true, wantText: "request failed", absent: []string{badLocation, "%zz", "/services", "token="}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hookURL := tt.url(t)
			ctx := context.Background()
			if tt.ctx != nil {
				ctx = tt.ctx()
			}

			err := Send(ctx, &Webhook{URL: hookURL, Secret: "secret", EventID: "ev-synthetic-01"})
			require.Error(t, err)
			for _, s := range append([]string{password, pathToken, queryToken}, tt.absent...) {
				assert.NotContains(t, err.Error(), s)
			}
			if tt.wantHost {
				u, perr := url.Parse(hookURL)
				require.NoError(t, perr)
				assert.Contains(t, err.Error(), u.Host)
			}
			if tt.wantIs != nil {
				assert.ErrorIs(t, err, tt.wantIs)
			}
			assert.Contains(t, err.Error(), tt.wantText)
		})
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout on synthetic-host" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestSend_ErrorReason(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "timeout", err: &url.Error{Op: "Post", URL: "https://synthetic-host/?token=x", Err: timeoutError{}}, want: "timeout"},
		{name: "dns", err: &url.Error{Op: "Post", URL: "https://synthetic-host/?token=x", Err: &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Name: "synthetic-host", Err: "no such host"}}}, want: "dial failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, reason(tt.err))
		})
	}
}
