package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRewrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("bad request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		var body struct {
			Model    string `json:"model"`
			Messages []message
		}
		json.NewDecoder(r.Body).Decode(&body)
		if body.Model != "m" || len(body.Messages) != 2 || body.Messages[1].Content != "سلام" {
			t.Errorf("%+v", body)
		}
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"  درود  "}}]}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL + "/v1/", APIKey: "k", Model: "m"}
	got, err := c.Rewrite(context.Background(), "p", "سلام")
	if err != nil || got != "درود" {
		t.Fatal(got, err)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		io.WriteString(w, `{"error":{"message":"invalid api key"}}`)
	}))
	defer bad.Close()
	c.BaseURL = bad.URL
	if _, err := c.Rewrite(context.Background(), "p", "x"); err == nil || !strings.Contains(err.Error(), "invalid api key") {
		t.Fatal(err)
	}
	c.APIKey = ""
	if _, err := c.Rewrite(context.Background(), "p", "x"); err == nil {
		t.Fatal("expected missing key error")
	}
}
