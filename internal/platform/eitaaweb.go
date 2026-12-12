package platform

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// EitaaWebBaseURL serves public channel pages, e.g. https://eitaa.com/<username>.
// The page shows the exact follower count in data-count; no login is needed for public channels.
var EitaaWebBaseURL = "https://eitaa.com/"

var counterRe = regexp.MustCompile(`class="counter_value"\s+data-count="(\d+)"[^<]*</span>\s*<span class="counter_type">([^<]+)</span>`)

// EitaaMemberCount reads the follower/member count from the public page of a channel or group.
func EitaaMemberCount(ctx context.Context, username string) (int64, error) {
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if username == "" {
		return 0, fmt.Errorf("نام کاربری عمومی کانال ایتا وارد نشده است")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, EitaaWebBaseURL+username, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) MemberCatch")
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("اتصال به eitaa.com برقرار نشد: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("eitaa.com پاسخ %d داد", resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return parseEitaaCount(string(body))
}

func parseEitaaCount(html string) (int64, error) {
	for _, m := range counterRe.FindAllStringSubmatch(html, -1) {
		kind := m[2]
		if strings.Contains(kind, "دنبال") || strings.Contains(kind, "عضو") || strings.Contains(kind, "مشترک") {
			return strconv.ParseInt(m[1], 10, 64)
		}
	}
	return 0, fmt.Errorf("تعداد اعضا در صفحه عمومی پیدا نشد (کانال خصوصی است یا قالب صفحه تغییر کرده)")
}
