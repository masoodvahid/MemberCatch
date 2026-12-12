package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// BaleBaseURL: https://tapi.bale.ai/bot{token}/{method} (Telegram-compatible Bot API).
const BaleBaseURL = "https://tapi.bale.ai/"

// captionLimit: longer captions are sent as a separate text message after the file.
const captionLimit = 1024

type Bale struct {
	Token   string
	BaseURL string
}

func (b *Bale) url(method string) string { return b.BaseURL + "bot" + b.Token + "/" + method }

func (b *Bale) Check(ctx context.Context) (string, error) {
	r, err := postForm(ctx, b.url("getMe"), nil)
	if err != nil {
		return "", err
	}
	return botName(r.Result), nil
}

func (b *Bale) Send(ctx context.Context, chatID string, m Message) error {
	if m.Text == "" && m.FilePath == "" {
		return errors.New("پست خالی است")
	}
	if m.FilePath == "" {
		_, err := postForm(ctx, b.url("sendMessage"), map[string]string{"chat_id": chatID, "text": m.Text})
		return err
	}
	method, field := mediaMethod(m.FilePath)
	caption, rest := m.Text, ""
	if len([]rune(caption)) > captionLimit {
		caption, rest = "", m.Text
	}
	if _, err := postFile(ctx, b.url(method), map[string]string{"chat_id": chatID, "caption": caption}, field, m.FilePath); err != nil {
		return err
	}
	if rest != "" {
		_, err := postForm(ctx, b.url("sendMessage"), map[string]string{"chat_id": chatID, "text": rest})
		return err
	}
	return nil
}

func mediaMethod(path string) (method, field string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return "sendPhoto", "photo"
	case ".mp4", ".mov", ".m4v":
		return "sendVideo", "video"
	case ".mp3", ".m4a", ".ogg":
		return "sendAudio", "audio"
	}
	return "sendDocument", "document"
}

// MemberCount returns the channel's current member count (the bot must be a member/admin).
func (b *Bale) MemberCount(ctx context.Context, chatID string) (int64, error) {
	r, err := postForm(ctx, b.url("getChatMemberCount"), map[string]string{"chat_id": chatID})
	if err != nil {
		return 0, err
	}
	var n int64
	if err := json.Unmarshal(r.Result, &n); err != nil {
		return 0, fmt.Errorf("پاسخ نامعتبر برای تعداد اعضا: %s", snippet(r.Result))
	}
	return n, nil
}
