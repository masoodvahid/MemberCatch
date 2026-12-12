package platform

import (
	"context"
	"errors"
	"net/url"
)

// EitaayarBaseURL: https://eitaayar.ir/api/{token}/{method}. Send-only API (no reading of posts or stats).
const EitaayarBaseURL = "https://eitaayar.ir/api/"

type Eitaayar struct {
	Token   string
	BaseURL string
}

func (e *Eitaayar) url(method string) string {
	return e.BaseURL + url.PathEscape(e.Token) + "/" + method
}

func (e *Eitaayar) Check(ctx context.Context) (string, error) {
	r, err := postForm(ctx, e.url("getMe"), nil)
	if err != nil {
		return "", err
	}
	return botName(r.Result), nil
}

func (e *Eitaayar) Send(ctx context.Context, chatID string, m Message) error {
	if m.Text == "" && m.FilePath == "" {
		return errors.New("پست خالی است")
	}
	if m.FilePath == "" {
		_, err := postForm(ctx, e.url("sendMessage"), map[string]string{"chat_id": chatID, "text": m.Text})
		return err
	}
	_, err := postFile(ctx, e.url("sendFile"), map[string]string{"chat_id": chatID, "caption": m.Text}, "file", m.FilePath)
	return err
}
