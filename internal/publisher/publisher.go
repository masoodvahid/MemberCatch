// Package publisher sends due posts in the background.
package publisher

import (
	"context"
	"log"
	"strings"
	"time"

	"membercatch/internal/platform"
	"membercatch/internal/store"
)

// TokenFunc resolves an account's secret reference to its token.
type TokenFunc func(ref string) (string, error)

// ClientFunc builds a platform client; replaceable in tests.
type ClientFunc func(method, token string) (platform.Client, error)

type Worker struct {
	Store    *store.Store
	Token    TokenFunc
	Client   ClientFunc
	OnChange func() // called after any post changes state (UI refresh)
	kick     chan struct{}
}

func New(s *store.Store, tok TokenFunc) *Worker {
	return &Worker{Store: s, Token: tok, Client: platform.New, kick: make(chan struct{}, 1)}
}

// Kick asks the worker to check for due posts now instead of waiting for the next tick.
func (w *Worker) Kick() {
	select {
	case w.kick <- struct{}{}:
	default:
	}
}

func (w *Worker) Run(ctx context.Context) {
	if err := w.Store.RecoverSending(); err != nil {
		log.Println("recover:", err)
	}
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		w.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-w.kick:
		}
	}
}

func (w *Worker) RunOnce(ctx context.Context) {
	posts, err := w.Store.ClaimDue(time.Now(), 20)
	if err != nil {
		log.Println("claim:", err)
		return
	}
	for _, p := range posts {
		if err := w.send(ctx, p); err != nil {
			_ = w.Store.MarkFailed(p.ID, err.Error())
		} else {
			_ = w.Store.MarkSent(p.ID, time.Now())
		}
		if w.OnChange != nil {
			w.OnChange()
		}
	}
}

func (w *Worker) send(ctx context.Context, p store.Post) error {
	ch, err := w.Store.Channel(p.ChannelID)
	if err != nil {
		return err
	}
	acc, err := w.Store.Account(ch.AccountID)
	if err != nil {
		return err
	}
	token, err := w.Token(acc.SecretRef)
	if err != nil {
		return err
	}
	c, err := w.Client(acc.Method, token)
	if err != nil {
		return err
	}
	text := p.Text
	if p.AddSignature {
		text = WithSignature(text, ch.Signature)
	}
	return c.Send(ctx, ch.ChatID, platform.Message{Text: text, FilePath: p.FilePath})
}

// WithSignature appends the channel signature on its own paragraph, once.
func WithSignature(text, sig string) string {
	sig = strings.TrimSpace(sig)
	text = strings.TrimRight(text, " \n\t")
	if sig == "" || strings.HasSuffix(text, sig) {
		return text
	}
	if text == "" {
		return sig
	}
	return text + "\n\n" + sig
}
