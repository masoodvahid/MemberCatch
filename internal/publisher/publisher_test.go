package publisher

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"membercatch/internal/platform"
	"membercatch/internal/store"
)

type fakeClient struct {
	sent []string
	fail bool
}

func (f *fakeClient) Check(context.Context) (string, error) { return "ok", nil }
func (f *fakeClient) Send(_ context.Context, chat string, m platform.Message) error {
	if f.fail {
		return errors.New("boom")
	}
	f.sent = append(f.sent, chat+"|"+m.Text)
	return nil
}

func setup(t *testing.T) (*store.Store, store.Channel) {
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	acc := store.Account{Platform: "bale", Name: "b", Method: "bale_bot", SecretRef: "r"}
	if err := s.CreateAccount(&acc); err != nil {
		t.Fatal(err)
	}
	ch := store.Channel{AccountID: acc.ID, Title: "کانال", ChatID: "@c", Signature: "@our_channel"}
	if err := s.CreateChannel(&ch); err != nil {
		t.Fatal(err)
	}
	return s, ch
}

func TestWorkerSendsDueOnly(t *testing.T) {
	s, ch := setup(t)
	fc := &fakeClient{}
	w := New(s, func(string) (string, error) { return "tok", nil })
	w.Client = func(string, string) (platform.Client, error) { return fc, nil }

	due := store.Post{ChannelID: ch.ID, Text: "متن", AddSignature: true, Status: "scheduled", ScheduledAt: time.Now().Add(-time.Minute)}
	later := store.Post{ChannelID: ch.ID, Text: "بعدا", Status: "scheduled", ScheduledAt: time.Now().Add(time.Hour)}
	s.CreatePost(&due)
	s.CreatePost(&later)

	w.RunOnce(context.Background())
	w.RunOnce(context.Background()) // must not resend
	if len(fc.sent) != 1 || fc.sent[0] != "@c|متن\n\n@our_channel" {
		t.Fatalf("sent %q", fc.sent)
	}
	sent, _ := s.Posts("sent", 10)
	sched, _ := s.Posts("scheduled", 10)
	if len(sent) != 1 || len(sched) != 1 || sent[0].SentAt == nil {
		t.Fatalf("sent=%v sched=%v", sent, sched)
	}
}

func TestWorkerFailureAndRetry(t *testing.T) {
	s, ch := setup(t)
	fc := &fakeClient{fail: true}
	w := New(s, func(string) (string, error) { return "tok", nil })
	w.Client = func(string, string) (platform.Client, error) { return fc, nil }
	p := store.Post{ChannelID: ch.ID, Text: "x", Status: "scheduled", ScheduledAt: time.Now()}
	s.CreatePost(&p)
	w.RunOnce(context.Background())
	failed, _ := s.Posts("failed", 10)
	if len(failed) != 1 || failed[0].Error != "boom" {
		t.Fatalf("%+v", failed)
	}
	fc.fail = false
	s.RetryPost(p.ID, time.Now())
	w.RunOnce(context.Background())
	if len(fc.sent) != 1 {
		t.Fatal("retry not sent")
	}
}

func TestWithSignature(t *testing.T) {
	cases := [][3]string{{"a", "@s", "a\n\n@s"}, {"a\n\n@s", "@s", "a\n\n@s"}, {"a", "", "a"}, {"", "@s", "@s"}}
	for _, c := range cases {
		if got := WithSignature(c[0], c[1]); got != c[2] {
			t.Errorf("%q+%q=%q want %q", c[0], c[1], got, c[2])
		}
	}
}
