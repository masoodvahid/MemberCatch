// Package ai calls an OpenAI-compatible Chat Completions API (default: AvalAI) to rewrite post text.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.avalai.ir/v1"
	DefaultModel   = "gpt-4o-mini"
	DefaultPrompt  = `تو ویراستار محتوای کانال‌های فارسی هستی. متن زیر را بازنویسی کن به‌طوری که:
- معنا، اعداد، نام‌ها و لینک‌های اصلی حفظ شود
- جمله‌بندی و ترتیب عبارات تغییر کند و روان و طبیعی باشد
- طول متن تقریباً همان بماند و ایموجی‌ها حفظ شوند
- امضا، آیدی کانال و لینک عضویت کانال منبع حذف شود
- فقط متن نهایی را برگردان، بدون هیچ توضیح اضافه`
)

type Client struct {
	BaseURL string
	APIKey  string
	Model   string
	HTTP    *http.Client
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 90 * time.Second}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Rewrite sends the system prompt and text and returns the model's reply.
func (c *Client) Rewrite(ctx context.Context, prompt, text string) (string, error) {
	if c.APIKey == "" {
		return "", errors.New("کلید API هوش مصنوعی در تنظیمات وارد نشده است")
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("متن خالی است")
	}
	body, _ := json.Marshal(map[string]any{
		"model":       c.Model,
		"temperature": 0.7,
		"messages":    []message{{Role: "system", Content: prompt}, {Role: "user", Content: text}},
	})
	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("اتصال به سرویس هوش مصنوعی برقرار نشد: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	var out struct {
		Choices []struct {
			Message message `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("پاسخ نامعتبر (HTTP %d): %.200s", resp.StatusCode, raw)
	}
	if out.Error != nil {
		return "", fmt.Errorf("خطای سرویس هوش مصنوعی (HTTP %d): %s", resp.StatusCode, out.Error.Message)
	}
	if resp.StatusCode != http.StatusOK || len(out.Choices) == 0 {
		return "", fmt.Errorf("پاسخ خالی از سرویس هوش مصنوعی (HTTP %d)", resp.StatusCode)
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
