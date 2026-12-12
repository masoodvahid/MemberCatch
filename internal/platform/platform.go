// Package platform contains the HTTP clients that publish to Eitaa (via Eitaayar) and Bale (via Bot API).
package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Message is one post. FilePath is optional (image, video or any document).
type Message struct {
	Text     string
	FilePath string
}

type Client interface {
	// Check verifies the token and returns the bot/account name reported by the API.
	Check(ctx context.Context) (string, error)
	Send(ctx context.Context, chatID string, m Message) error
}

var httpClient = &http.Client{Timeout: 2 * time.Minute} // generous: video uploads

// apiResponse is the Telegram-style envelope used by Bale and Eitaayar.
type apiResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

func doRequest(req *http.Request) (apiResponse, error) {
	var r apiResponse
	resp, err := httpClient.Do(req)
	if err != nil {
		return r, fmt.Errorf("اتصال برقرار نشد: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err := json.Unmarshal(body, &r); err != nil {
		return r, fmt.Errorf("پاسخ نامعتبر از سرور (HTTP %d): %s", resp.StatusCode, snippet(body))
	}
	if !r.OK {
		if r.Description == "" {
			r.Description = snippet(body)
		}
		return r, fmt.Errorf("خطای API (HTTP %d): %s", resp.StatusCode, r.Description)
	}
	return r, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len([]rune(s)) > 200 {
		s = string([]rune(s)[:200]) + "…"
	}
	return s
}

func postForm(ctx context.Context, url string, fields map[string]string) (apiResponse, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	w.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return apiResponse{}, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	return doRequest(req)
}

// postFile streams a multipart upload without loading the whole file in memory.
func postFile(ctx context.Context, url string, fields map[string]string, fileField, path string) (apiResponse, error) {
	f, err := os.Open(path)
	if err != nil {
		return apiResponse{}, fmt.Errorf("فایل باز نشد: %w", err)
	}
	defer f.Close()
	pr, pw := io.Pipe()
	w := multipart.NewWriter(pw)
	go func() {
		var werr error
		defer func() { pw.CloseWithError(werr) }()
		for k, v := range fields {
			if werr = w.WriteField(k, v); werr != nil {
				return
			}
		}
		part, err := w.CreateFormFile(fileField, filepath.Base(path))
		if err != nil {
			werr = err
			return
		}
		if _, werr = io.Copy(part, f); werr != nil {
			return
		}
		werr = w.Close()
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, pr)
	if err != nil {
		pr.Close()
		return apiResponse{}, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	return doRequest(req)
}

func botName(raw json.RawMessage) string {
	var u struct {
		Username  string `json:"username"`
		FirstName string `json:"first_name"`
		Name      string `json:"name"`
	}
	_ = json.Unmarshal(raw, &u)
	for _, s := range []string{u.Username, u.FirstName, u.Name} {
		if s != "" {
			return s
		}
	}
	return "OK"
}

// New returns the client for an account method.
func New(method, token string) (Client, error) {
	switch method {
	case "eitaayar":
		return &Eitaayar{Token: token, BaseURL: EitaayarBaseURL}, nil
	case "bale_bot":
		return &Bale{Token: token, BaseURL: BaleBaseURL}, nil
	}
	return nil, fmt.Errorf("unknown method %q", method)
}
