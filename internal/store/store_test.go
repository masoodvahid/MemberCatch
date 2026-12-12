package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStoreBasics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := Account{Platform: "eitaa", Name: "x", Method: "eitaayar", SecretRef: "r"}
	if err := s.CreateAccount(&a); err != nil {
		t.Fatal(err)
	}
	accs, err := s.Accounts()
	if err != nil || len(accs) != 1 || accs[0].CreatedAt.IsZero() {
		t.Fatalf("%v %+v", err, accs)
	}
	c := Channel{AccountID: a.ID, Title: "c", ChatID: "@c"}
	if err := s.CreateChannel(&c); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateChannel(&Channel{AccountID: a.ID, Title: "c2", ChatID: "@c"}); err == nil {
		t.Fatal("duplicate chat_id should fail")
	}
	p := Post{ChannelID: c.ID, Text: "t", Status: "scheduled", ScheduledAt: time.Now()}
	s.CreatePost(&p)
	st, err := s.Stats(time.Now().Add(-time.Hour))
	if err != nil || st.Scheduled != 1 || st.Channels != 1 {
		t.Fatalf("%v %+v", err, st)
	}
	// reopen: migrations must be idempotent
	s.Close()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// cascade: deleting the account removes channels and posts
	if err := s.DeleteAccount(a.ID); err != nil {
		t.Fatal(err)
	}
	ps, _ := s.Posts("", 10)
	if len(ps) != 0 {
		t.Fatal("cascade failed")
	}
	s.Close()
}
