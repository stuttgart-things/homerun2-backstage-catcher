package backstage

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSend(t *testing.T) {
	var got Request
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL + "/", Token: "tok"}
	err := c.Send(context.Background(), Request{
		Recipients: Recipients{Type: "entity", EntityRef: []string{"user:default/alice"}},
		Payload:    Payload{Title: "t", Link: "/orders/ord-1", Severity: "high", Topic: "orders", Scope: "messages:1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer tok" || path != "/api/notifications/notifications" {
		t.Errorf("auth %q path %q", auth, path)
	}
	if got.Recipients.EntityRef[0] != "user:default/alice" || got.Payload.Scope != "messages:1" || got.Payload.Topic != "orders" {
		t.Errorf("%+v", got)
	}
}

func TestSendStatus(t *testing.T) {
	for code, retry := range map[int]bool{400: false, 401: false, 403: false, 429: true, 500: true, 503: true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "nope", code)
		}))
		err := (&Client{BaseURL: srv.URL}).Send(context.Background(), Request{})
		srv.Close()
		var se *StatusError
		if !errors.As(err, &se) || se.StatusCode != code {
			t.Errorf("%d: %v", code, err)
		}
		if Retryable(err) != retry {
			t.Errorf("%d: Retryable = %v", code, !retry)
		}
	}
}

func TestUnreachableIsRetryable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	err := (&Client{BaseURL: url}).Send(context.Background(), Request{})
	if err == nil || !Retryable(err) {
		t.Errorf("err %v, retryable %v", err, Retryable(err))
	}
	if Retryable(context.Canceled) || Retryable(nil) {
		t.Error("canceled or nil retryable")
	}
}
