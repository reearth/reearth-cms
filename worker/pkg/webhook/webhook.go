package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/reearth/reearthx/util"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type Webhook struct {
	URL       string    `json:"url"`
	Secret    string    `json:"secret"`
	Timestamp time.Time `json:"timestamp"`
	WebhookID string    `json:"webhookId"`
	EventID   string    `json:"eventId"`
	EventType string    `json:"type"`
	EventData any       `json:"data"`
	Operator  any       `json:"operator"`
}

type requestBody struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Data      any       `json:"data"`
	Operator  any       `json:"operator"`
}

func Send(ctx context.Context, w *Webhook) error {
	b, err := w.requestBody()
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", w.URL, bytes.NewBuffer(b))
	if err != nil {
		return &requestError{msg: "failed to create a request", cause: err}
	}

	now := util.Now()
	signature := Sign(b, []byte(w.Secret), now, "v1")

	req.Header.Set("Reearth-Signature", signature)

	res, err := httpClient.Do(req)
	if err != nil {
		return &requestError{msg: fmt.Sprintf("failed to send a request to %s: %s", w.Host(), reason(err)), cause: err}
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Printf("failed to close response body: %v\n", err)
		}
	}(res.Body)

	if res.StatusCode > 300 {
		return fmt.Errorf("ERROR: id=%s, host=%s, status=%d", w.EventID, w.Host(), res.StatusCode)
	}

	return nil
}

func (w Webhook) Host() string {
	u, err := url.Parse(w.URL)
	if err != nil {
		return ""
	}
	return u.Host
}

type requestError struct {
	msg   string
	cause error
}

func (e *requestError) Error() string { return e.msg }

func (e *requestError) Unwrap() error { return e.cause }

func reason(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return "context canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	}
	if nerr, ok := errors.AsType[net.Error](err); ok && nerr.Timeout() {
		return "timeout"
	}
	if operr, ok := errors.AsType[*net.OpError](err); ok {
		if serr, ok := errors.AsType[*os.SyscallError](operr.Err); ok {
			return operr.Op + ": " + serr.Err.Error()
		}
		return operr.Op + " failed"
	}
	return "request failed"
}

func (w Webhook) requestBody() ([]byte, error) {
	b := requestBody{
		ID:        w.EventID,
		Timestamp: w.Timestamp,
		Type:      w.EventType,
		Data:      w.EventData,
		Operator:  w.Operator,
	}
	return json.Marshal(b)
}

func Sign(payload, secret []byte, t time.Time, v string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = fmt.Fprintf(mac, "%s:%d:", v, t.Unix())
	_, _ = mac.Write(payload)
	s := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("%s,t=%d,%s", v, t.Unix(), s)
}
