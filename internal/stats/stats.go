// Package stats collects channel member counts and builds daily/monthly series in Jalali dates.
package stats

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"membercatch/internal/jalali"
	"membercatch/internal/platform"
	"membercatch/internal/store"
)

type TokenFunc func(ref string) (string, error)

// CountFunc returns the member count of one channel; replaceable in tests.
type CountFunc func(ctx context.Context, acc store.Account, ch store.Channel, token string) (int64, string, error)

type Collector struct {
	Store    *store.Store
	Token    TokenFunc
	Count    CountFunc
	OnChange func()
	mu       sync.Mutex // one collection at a time
}

func New(s *store.Store, tok TokenFunc) *Collector {
	return &Collector{Store: s, Token: tok, Count: DefaultCount}
}

// DefaultCount: Bale via Bot API getChatMemberCount; Eitaa via the public eitaa.com page (Eitaayar has no stats API).
func DefaultCount(ctx context.Context, acc store.Account, ch store.Channel, token string) (int64, string, error) {
	switch acc.Platform {
	case "bale":
		n, err := (&platform.Bale{Token: token, BaseURL: platform.BaleBaseURL}).MemberCount(ctx, ch.ChatID)
		return n, "bale_api", err
	case "eitaa":
		u := ch.PublicUsername
		if u == "" && len(ch.ChatID) > 1 && ch.ChatID[0] == '@' {
			u = ch.ChatID
		}
		n, err := platform.EitaaMemberCount(ctx, u)
		return n, "eitaa_web", err
	}
	return 0, "", fmt.Errorf("unknown platform %q", acc.Platform)
}

type Result struct {
	ChannelID int64  `json:"channelId"`
	Title     string `json:"title"`
	Count     int64  `json:"count"`
	Error     string `json:"error"`
}

// IntervalHours reads the collection interval from settings (default 6, min 1).
func (c *Collector) IntervalHours() int {
	n, err := strconv.Atoi(c.Store.Setting("stats_interval_hours", "6"))
	if err != nil || n < 1 {
		return 6
	}
	return n
}

func (c *Collector) Run(ctx context.Context) {
	for {
		c.CollectNow(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(c.IntervalHours()) * time.Hour):
		}
	}
}

func (c *Collector) CollectNow(ctx context.Context) []Result {
	c.mu.Lock()
	defer c.mu.Unlock()
	channels, err := c.Store.Channels()
	if err != nil {
		log.Println("stats:", err)
		return nil
	}
	out := make([]Result, 0, len(channels))
	for _, ch := range channels {
		r := Result{ChannelID: ch.ID, Title: ch.Title}
		n, err := c.one(ctx, ch)
		if err != nil {
			r.Error = err.Error()
		} else {
			r.Count = n
		}
		out = append(out, r)
	}
	if c.OnChange != nil {
		c.OnChange()
	}
	return out
}

func (c *Collector) one(ctx context.Context, ch store.Channel) (int64, error) {
	acc, err := c.Store.Account(ch.AccountID)
	if err != nil {
		return 0, err
	}
	token := ""
	if acc.Platform == "bale" {
		if token, err = c.Token(acc.SecretRef); err != nil {
			return 0, err
		}
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	n, src, err := c.Count(cctx, acc, ch, token)
	if err != nil {
		return 0, err
	}
	return n, c.Store.AddSnapshot(ch.ID, n, src, time.Now())
}

// ---- series

type Series struct {
	ChannelID int64    `json:"channelId"`
	Title     string   `json:"title"`
	Platform  string   `json:"platform"`
	Values    []*int64 `json:"values"` // nil where no snapshot exists for that bucket
}

type Chart struct {
	Labels []string `json:"labels"` // Jalali: 1405/09/21 (day) or 1405/09 (month)
	Series []Series `json:"series"`
}

// Build returns one value per bucket (the last snapshot in that bucket, Tehran time).
// granularity: "day" (last `span` days) or "month" (last `span` Jalali months).
func Build(s *store.Store, channelID int64, granularity string, span int, now time.Time) (Chart, error) {
	now = now.In(jalali.Tehran)
	if span < 1 {
		span = 30
	}
	var labels []string
	var from time.Time
	label := jalali.Date
	if granularity == "month" {
		label = jalali.Month
		// walk back month by month in Jalali terms using day steps
		seen := map[string]bool{}
		for d := now; len(labels) < span; d = d.AddDate(0, 0, -1) {
			l := jalali.Month(d)
			if !seen[l] {
				seen[l] = true
				labels = append([]string{l}, labels...)
			}
			from = d
			if d.Before(now.AddDate(-5, 0, 0)) {
				break
			}
		}
		// start of the first month
		for jalali.Month(from.AddDate(0, 0, -1)) == labels[0] {
			from = from.AddDate(0, 0, -1)
		}
	} else {
		granularity = "day"
		for i := span - 1; i >= 0; i-- {
			labels = append(labels, jalali.Date(now.AddDate(0, 0, -i)))
		}
		from = now.AddDate(0, 0, -(span - 1))
	}
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, jalali.Tehran)

	idx := map[string]int{}
	for i, l := range labels {
		idx[l] = i
	}
	channels, err := s.Channels()
	if err != nil {
		return Chart{}, err
	}
	snaps, err := s.Snapshots(channelID, from)
	if err != nil {
		return Chart{}, err
	}
	byChan := map[int64]*Series{}
	chart := Chart{Labels: labels}
	for _, ch := range channels {
		if channelID > 0 && ch.ID != channelID {
			continue
		}
		chart.Series = append(chart.Series, Series{ChannelID: ch.ID, Title: ch.Title, Platform: ch.Platform, Values: make([]*int64, len(labels))})
	}
	for i := range chart.Series {
		byChan[chart.Series[i].ChannelID] = &chart.Series[i]
	}
	for _, sn := range snaps { // ordered by time: later snapshots overwrite earlier ones in the same bucket
		sr, ok := byChan[sn.ChannelID]
		if !ok {
			continue
		}
		if i, ok := idx[label(sn.TakenAt)]; ok {
			v := sn.Count
			sr.Values[i] = &v
		}
	}
	return chart, nil
}
