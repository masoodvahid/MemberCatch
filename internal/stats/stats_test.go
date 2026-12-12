package stats

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"membercatch/internal/jalali"
	"membercatch/internal/store"
)

func TestCollectAndBuild(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := store.Account{Platform: "eitaa", Name: "e", Method: "eitaayar", SecretRef: "r"}
	s.CreateAccount(&a)
	ok := store.Channel{AccountID: a.ID, Title: "ok", ChatID: "1", PublicUsername: "ok"}
	bad := store.Channel{AccountID: a.ID, Title: "bad", ChatID: "2"}
	s.CreateChannel(&ok)
	s.CreateChannel(&bad)

	c := New(s, func(string) (string, error) { return "", nil })
	c.Count = func(_ context.Context, _ store.Account, ch store.Channel, _ string) (int64, string, error) {
		if ch.Title == "bad" {
			return 0, "", errors.New("private")
		}
		return 1200, "test", nil
	}
	res := c.CollectNow(context.Background())
	if len(res) != 2 {
		t.Fatal(res)
	}
	for _, r := range res {
		if r.Title == "ok" && (r.Count != 1200 || r.Error != "") || r.Title == "bad" && r.Error == "" {
			t.Fatalf("%+v", r)
		}
	}

	now := time.Now()
	s.AddSnapshot(ok.ID, 1000, "t", now.AddDate(0, 0, -2))
	s.AddSnapshot(ok.ID, 1100, "t", now.AddDate(0, 0, -2).Add(time.Minute)) // same day, later wins

	ch, err := Build(s, 0, "day", 7, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Labels) != 7 || ch.Labels[6] != jalali.Date(now) || len(ch.Series) != 2 {
		t.Fatalf("%+v", ch)
	}
	var okSeries Series
	for _, sr := range ch.Series {
		if sr.ChannelID == ok.ID {
			okSeries = sr
		}
	}
	if okSeries.Values[6] == nil || *okSeries.Values[6] != 1200 || okSeries.Values[4] == nil || *okSeries.Values[4] != 1100 || okSeries.Values[0] != nil {
		t.Fatalf("values %v", okSeries.Values)
	}
	m, err := Build(s, ok.ID, "month", 6, now)
	if err != nil || len(m.Labels) != 6 || m.Labels[5] != jalali.Month(now) || len(m.Series) != 1 || m.Series[0].Values[5] == nil {
		t.Fatalf("%v %+v", err, m)
	}
}
