package platform

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBaleSendText(t *testing.T) {
	var gotPath, gotChat, gotText string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = r.ParseMultipartForm(1 << 20)
		gotChat, gotText = r.FormValue("chat_id"), r.FormValue("text")
		io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
	}))
	defer srv.Close()
	b := &Bale{Token: "123:abc", BaseURL: srv.URL + "/"}
	if err := b.Send(context.Background(), "@ch", Message{Text: "سلام"}); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/bot123:abc/sendMessage" || gotChat != "@ch" || gotText != "سلام" {
		t.Fatalf("got %s %s %s", gotPath, gotChat, gotText)
	}
}

func TestBalePhotoAndError(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "a.jpg")
	os.WriteFile(img, []byte("fake"), 0o600)
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		if strings.HasSuffix(r.URL.Path, "sendPhoto") {
			if _, _, err := r.FormFile("photo"); err != nil {
				t.Error("photo missing", err)
			}
		}
		io.WriteString(w, `{"ok":true,"result":{}}`)
	}))
	defer srv.Close()
	b := &Bale{Token: "t", BaseURL: srv.URL + "/"}
	long := strings.Repeat("ا", 1500)
	if err := b.Send(context.Background(), "1", Message{Text: long, FilePath: img}); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || !strings.HasSuffix(paths[0], "sendPhoto") || !strings.HasSuffix(paths[1], "sendMessage") {
		t.Fatalf("unexpected calls %v", paths)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		io.WriteString(w, `{"ok":false,"description":"Unauthorized"}`)
	}))
	defer bad.Close()
	b.BaseURL = bad.URL + "/"
	if _, err := b.Check(context.Background()); err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("expected Unauthorized, got %v", err)
	}
}

func TestEitaayar(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		_ = r.ParseMultipartForm(1 << 20)
		if strings.HasSuffix(r.URL.Path, "sendFile") {
			if _, _, err := r.FormFile("file"); err != nil {
				t.Error("file missing")
			}
		}
		io.WriteString(w, `{"ok":true,"result":{"first_name":"bot"}}`)
	}))
	defer srv.Close()
	e := &Eitaayar{Token: "TOK", BaseURL: srv.URL + "/api/"}
	name, err := e.Check(context.Background())
	if err != nil || name != "bot" {
		t.Fatal(name, err)
	}
	f := filepath.Join(t.TempDir(), "v.mp4")
	os.WriteFile(f, []byte("x"), 0o600)
	if err := e.Send(context.Background(), "c", Message{Text: "t", FilePath: f}); err != nil {
		t.Fatal(err)
	}
	if paths[0] != "/api/TOK/getMe" || paths[1] != "/api/TOK/sendFile" {
		t.Fatal(paths)
	}
	// non-JSON response must be an error, not silent success
	html := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html>") }))
	defer html.Close()
	e.BaseURL = html.URL + "/"
	if err := e.Send(context.Background(), "c", Message{Text: "t"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseEitaaCount(t *testing.T) {
	html := `<div class="etme_channel_info_counters">
	<div class="etme_channel_info_counter"><span class="counter_value" data-count="936634">936.6هزار</span> <span class="counter_type">دنبال‌کننده</span></div>
	<div class="etme_channel_info_counter"><span class="counter_value" data-count="29">29</span> <span class="counter_type">عکس</span></div>`
	n, err := parseEitaaCount(html)
	if err != nil || n != 936634 {
		t.Fatal(n, err)
	}
	if _, err := parseEitaaCount("<html></html>"); err == nil {
		t.Fatal("expected error")
	}
}

func TestBaleMemberCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/getChatMemberCount") {
			t.Error(r.URL.Path)
		}
		io.WriteString(w, `{"ok":true,"result":5230}`)
	}))
	defer srv.Close()
	n, err := (&Bale{Token: "t", BaseURL: srv.URL + "/"}).MemberCount(context.Background(), "@c")
	if err != nil || n != 5230 {
		t.Fatal(n, err)
	}
}
