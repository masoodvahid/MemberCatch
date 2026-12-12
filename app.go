package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"membercatch/internal/ai"
	"membercatch/internal/platform"
	"membercatch/internal/publisher"
	"membercatch/internal/secrets"
	"membercatch/internal/stats"
	"membercatch/internal/store"
)

// App is bound to the frontend: every exported method is callable from JS as window.go.main.App.<Method>.
type App struct {
	ctx    context.Context
	store  *store.Store
	worker *publisher.Worker
	stats  *stats.Collector
}

func NewApp(s *store.Store) *App {
	a := &App{store: s}
	a.worker = publisher.New(s, secrets.Get)
	a.worker.OnChange = func() {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "posts:changed")
		}
	}
	a.stats = stats.New(s, secrets.Get)
	a.stats.OnChange = func() {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "stats:changed")
		}
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.worker.Run(ctx)
	go a.stats.Run(ctx)
}

func (a *App) shutdown(ctx context.Context) { a.store.Close() }

// ---------- dashboard

func (a *App) GetStats() (store.Stats, error) {
	now := time.Now()
	return a.store.Stats(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()))
}

// ---------- accounts

func methodFor(platformName string) (string, error) {
	switch platformName {
	case "eitaa":
		return "eitaayar", nil
	case "bale":
		return "bale_bot", nil
	}
	return "", errors.New("پلتفرم نامعتبر است")
}

func (a *App) ListAccounts() ([]store.Account, error) { return a.store.Accounts() }

// AddAccount verifies the token with the API first, then stores it in the Keychain.
func (a *App) AddAccount(platformName, name, token string) (store.Account, error) {
	name, token = strings.TrimSpace(name), strings.TrimSpace(token)
	if name == "" || token == "" {
		return store.Account{}, errors.New("نام و توکن الزامی است")
	}
	method, err := methodFor(platformName)
	if err != nil {
		return store.Account{}, err
	}
	c, _ := platform.New(method, token)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := c.Check(ctx); err != nil {
		return store.Account{}, fmt.Errorf("توکن تأیید نشد: %w", err)
	}
	ref := randomRef()
	if err := secrets.Set(ref, token); err != nil {
		return store.Account{}, fmt.Errorf("ذخیره در Keychain ناموفق بود: %w", err)
	}
	acc := store.Account{Platform: platformName, Name: name, Method: method, SecretRef: ref}
	if err := a.store.CreateAccount(&acc); err != nil {
		_ = secrets.Delete(ref)
		return acc, err
	}
	return acc, nil
}

func (a *App) TestAccount(id int64) (string, error) {
	acc, err := a.store.Account(id)
	if err != nil {
		return "", err
	}
	token, err := secrets.Get(acc.SecretRef)
	if err != nil {
		return "", fmt.Errorf("توکن در Keychain پیدا نشد: %w", err)
	}
	c, err := platform.New(acc.Method, token)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return c.Check(ctx)
}

func (a *App) DeleteAccount(id int64) error {
	acc, err := a.store.Account(id)
	if err != nil {
		return err
	}
	if err := a.store.DeleteAccount(id); err != nil {
		return err
	}
	return secrets.Delete(acc.SecretRef)
}

func randomRef() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "acc-" + hex.EncodeToString(b)
}

// ---------- channels

func (a *App) ListChannels() ([]store.Channel, error) { return a.store.Channels() }

func (a *App) SaveChannel(c store.Channel) (store.Channel, error) {
	c.Title, c.ChatID = strings.TrimSpace(c.Title), strings.TrimSpace(c.ChatID)
	c.PublicUsername = strings.TrimPrefix(strings.TrimSpace(c.PublicUsername), "@")
	if c.Title == "" || c.ChatID == "" {
		return c, errors.New("نام کانال و شناسه الزامی است")
	}
	if c.ID == 0 {
		if _, err := a.store.Account(c.AccountID); err != nil {
			return c, errors.New("حساب انتخاب نشده است")
		}
		err := a.store.CreateChannel(&c)
		if err != nil && strings.Contains(err.Error(), "UNIQUE") {
			return c, errors.New("این کانال قبلاً برای این حساب ثبت شده است")
		}
		return c, err
	}
	return c, a.store.UpdateChannel(c)
}

func (a *App) DeleteChannel(id int64) error { return a.store.DeleteChannel(id) }

// ---------- posts

type NewPostRequest struct {
	ChannelIDs   []int64 `json:"channelIds"`
	Text         string  `json:"text"`
	FilePath     string  `json:"filePath"`
	AddSignature bool    `json:"addSignature"`
	ScheduledAt  string  `json:"scheduledAt"` // RFC3339; empty = now
}

func (a *App) PickFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "انتخاب فایل پست"})
}

func (a *App) CreatePosts(r NewPostRequest) (int, error) {
	if len(r.ChannelIDs) == 0 {
		return 0, errors.New("حداقل یک کانال انتخاب کنید")
	}
	if strings.TrimSpace(r.Text) == "" && r.FilePath == "" {
		return 0, errors.New("متن یا فایل پست خالی است")
	}
	if r.FilePath != "" {
		if _, err := os.Stat(r.FilePath); err != nil {
			return 0, errors.New("فایل انتخاب‌شده پیدا نشد")
		}
	}
	at := time.Now()
	if r.ScheduledAt != "" {
		t, err := time.Parse(time.RFC3339, r.ScheduledAt)
		if err != nil {
			return 0, errors.New("زمان انتشار نامعتبر است")
		}
		at = t
	}
	n := 0
	for _, id := range r.ChannelIDs {
		p := store.Post{ChannelID: id, Text: r.Text, FilePath: r.FilePath, AddSignature: r.AddSignature, Status: "scheduled", ScheduledAt: at}
		if err := a.store.CreatePost(&p); err != nil {
			return n, err
		}
		n++
	}
	a.worker.Kick()
	return n, nil
}

func (a *App) ListPosts(status string) ([]store.Post, error) { return a.store.Posts(status, 200) }

func (a *App) RetryPost(id int64) error {
	if err := a.store.RetryPost(id, time.Now()); err != nil {
		return err
	}
	a.worker.Kick()
	return nil
}

func (a *App) DeletePost(id int64) error { return a.store.DeletePost(id) }

// ---------- member statistics

// GetMemberChart: channelID 0 = all channels; granularity "day" | "month"; span = number of buckets.
func (a *App) GetMemberChart(channelID int64, granularity string, span int) (stats.Chart, error) {
	if span > 400 {
		span = 400
	}
	return stats.Build(a.store, channelID, granularity, span, time.Now())
}

// CollectStats reads member counts for all channels now and returns per-channel results.
func (a *App) CollectStats() []stats.Result {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return a.stats.CollectNow(ctx)
}

// ---------- settings

const aiKeyRef = "ai-api-key"

type Settings struct {
	Theme              string `json:"theme"`
	AIBaseURL          string `json:"aiBaseUrl"`
	AIModel            string `json:"aiModel"`
	AIPrompt           string `json:"aiPrompt"`
	AIKey              string `json:"aiKey,omitempty"` // write-only: empty on read; empty on save keeps the current key
	AIKeySet           bool   `json:"aiKeySet"`
	StatsIntervalHours int    `json:"statsIntervalHours"`
}

func (a *App) GetSettings() Settings {
	_, keyErr := secrets.Get(aiKeyRef)
	return Settings{
		Theme:              a.store.Setting("theme", "dark"),
		AIBaseURL:          a.store.Setting("ai_base_url", ai.DefaultBaseURL),
		AIModel:            a.store.Setting("ai_model", ai.DefaultModel),
		AIPrompt:           a.store.Setting("ai_prompt", ai.DefaultPrompt),
		AIKeySet:           keyErr == nil,
		StatsIntervalHours: a.stats.IntervalHours(),
	}
}

func (a *App) SaveSettings(in Settings) (Settings, error) {
	if in.Theme != "light" {
		in.Theme = "dark"
	}
	in.AIBaseURL = strings.TrimSpace(in.AIBaseURL)
	if in.AIBaseURL == "" {
		in.AIBaseURL = ai.DefaultBaseURL
	}
	if !strings.HasPrefix(in.AIBaseURL, "https://") && !strings.HasPrefix(in.AIBaseURL, "http://localhost") {
		return in, errors.New("آدرس API باید با https:// شروع شود")
	}
	if strings.TrimSpace(in.AIModel) == "" {
		in.AIModel = ai.DefaultModel
	}
	if strings.TrimSpace(in.AIPrompt) == "" {
		in.AIPrompt = ai.DefaultPrompt
	}
	if in.StatsIntervalHours < 1 || in.StatsIntervalHours > 168 {
		in.StatsIntervalHours = 6
	}
	pairs := map[string]string{
		"theme": in.Theme, "ai_base_url": in.AIBaseURL, "ai_model": strings.TrimSpace(in.AIModel),
		"ai_prompt": in.AIPrompt, "stats_interval_hours": fmt.Sprint(in.StatsIntervalHours),
	}
	for k, v := range pairs {
		if err := a.store.SetSetting(k, v); err != nil {
			return in, err
		}
	}
	if k := strings.TrimSpace(in.AIKey); k != "" {
		if err := secrets.Set(aiKeyRef, k); err != nil {
			return in, fmt.Errorf("ذخیره کلید در Keychain ناموفق بود: %w", err)
		}
	}
	return a.GetSettings(), nil
}

func (a *App) SetTheme(theme string) error {
	if theme != "light" {
		theme = "dark"
	}
	return a.store.SetSetting("theme", theme)
}

func (a *App) DeleteAIKey() error { return secrets.Delete(aiKeyRef) }

func (a *App) aiClient() *ai.Client {
	key, _ := secrets.Get(aiKeyRef)
	return &ai.Client{
		BaseURL: a.store.Setting("ai_base_url", ai.DefaultBaseURL),
		APIKey:  key,
		Model:   a.store.Setting("ai_model", ai.DefaultModel),
	}
}

// RewriteText runs the configured AI rewrite on text (used by the settings test box and later by the source monitor).
func (a *App) RewriteText(text string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return a.aiClient().Rewrite(ctx, a.store.Setting("ai_prompt", ai.DefaultPrompt), text)
}
