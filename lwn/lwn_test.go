package lwn_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/lwn-cli/lwn"
)

// rssXML wraps items in a minimal valid RSS 2.0 feed.
func rssXML(items string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <channel>
` + items + `
  </channel>
</rss>`
}

func singleItem(title, link, pubDate, description string) string {
	return `<item>
  <title>` + title + `</title>
  <link>` + link + `</link>
  <pubDate>` + pubDate + `</pubDate>
  <description><![CDATA[` + description + `]]></description>
</item>`
}

func newTestClient(ts *httptest.Server) *lwn.Client {
	cfg := lwn.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return lwn.NewClient(cfg)
}

func TestLatestParsesTitle(t *testing.T) {
	xml := rssXML(singleItem(
		"[$] An overlayfs update",
		"https://lwn.net/Articles/1077052/",
		"Fri, 12 Jun 2026 19:38:09 +0000",
		"<p>A summary about overlayfs changes.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
	if articles[0].Title != "[$] An overlayfs update" {
		t.Errorf("Title = %q", articles[0].Title)
	}
}

func TestLatestParsesURL(t *testing.T) {
	wantURL := "https://lwn.net/Articles/1077052/"
	xml := rssXML(singleItem(
		"[$] An overlayfs update",
		wantURL,
		"Fri, 12 Jun 2026 19:38:09 +0000",
		"<p>Summary.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if articles[0].URL != wantURL {
		t.Errorf("URL = %q, want %q", articles[0].URL, wantURL)
	}
}

func TestLatestParsesDate(t *testing.T) {
	xml := rssXML(singleItem(
		"Security updates for Friday",
		"https://lwn.net/Articles/1077703/",
		"Fri, 12 Jun 2026 13:41:22 +0000",
		"<p>Details.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if articles[0].Published != "2026-06-12" {
		t.Errorf("Published = %q, want %q", articles[0].Published, "2026-06-12")
	}
}

func TestLatestStripsSummaryHTML(t *testing.T) {
	xml := rssXML(singleItem(
		"HTML Stripping",
		"https://lwn.net/Articles/1234/",
		"Sat, 20 Jan 2024 10:00:00 +0000",
		"<p>This is the <b>summary</b> text.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(articles[0].Summary, "<") || strings.Contains(articles[0].Summary, ">") {
		t.Errorf("Summary contains HTML tags: %q", articles[0].Summary)
	}
	if !strings.Contains(articles[0].Summary, "summary") {
		t.Errorf("Summary text missing: %q", articles[0].Summary)
	}
}

func TestLatestTruncatesSummary(t *testing.T) {
	long := strings.Repeat("x", 300)
	xml := rssXML(singleItem(
		"Long Article",
		"https://lwn.net/Articles/5678/",
		"Mon, 01 Jan 2024 00:00:00 +0000",
		"<p>"+long+"</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	runes := []rune(articles[0].Summary)
	if len(runes) > 150 {
		t.Errorf("Summary too long: %d runes", len(runes))
	}
	if !strings.HasSuffix(articles[0].Summary, "…") {
		t.Errorf("Summary missing ellipsis: %q", articles[0].Summary)
	}
}

func TestLatestRankOrder(t *testing.T) {
	items := singleItem("A", "https://lwn.net/Articles/1/", "Mon, 01 Jan 2024 00:00:00 +0000", "") +
		singleItem("B", "https://lwn.net/Articles/2/", "Tue, 02 Jan 2024 00:00:00 +0000", "") +
		singleItem("C", "https://lwn.net/Articles/3/", "Wed, 03 Jan 2024 00:00:00 +0000", "")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 3 {
		t.Fatalf("got %d articles, want 3", len(articles))
	}
	for i, a := range articles {
		if a.Rank != i+1 {
			t.Errorf("articles[%d].Rank = %d, want %d", i, a.Rank, i+1)
		}
	}
}

func TestLatestLimit(t *testing.T) {
	items := ""
	for i := 0; i < 5; i++ {
		items += singleItem("T", "https://lwn.net/Articles/9/", "Mon, 01 Jan 2024 00:00:00 +0000", "")
	}
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Latest(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 {
		t.Errorf("got %d articles with limit=2, want 2", len(articles))
	}
}

func TestSearchFiltersByTitle(t *testing.T) {
	items := singleItem("Kernel security update", "https://lwn.net/Articles/10/", "Mon, 01 Jan 2024 00:00:00 +0000", "All about the kernel.") +
		singleItem("Distributions weekly", "https://lwn.net/Articles/11/", "Tue, 02 Jan 2024 00:00:00 +0000", "Distro news.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Search(context.Background(), "kernel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
	if articles[0].Title != "Kernel security update" {
		t.Errorf("Title = %q", articles[0].Title)
	}
}

func TestSearchFiltersBySummary(t *testing.T) {
	items := singleItem("Random Article", "https://lwn.net/Articles/20/", "Mon, 01 Jan 2024 00:00:00 +0000", "This talks about filesystems.") +
		singleItem("Another Article", "https://lwn.net/Articles/21/", "Tue, 02 Jan 2024 00:00:00 +0000", "Nothing relevant here.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Search(context.Background(), "filesystems", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
}

func TestSearchReturnsEmpty(t *testing.T) {
	items := singleItem("Linux news", "https://lwn.net/Articles/30/", "Mon, 01 Jan 2024 00:00:00 +0000", "Open source is great.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	articles, err := newTestClient(ts).Search(context.Background(), "zyxwvutsrq", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 0 {
		t.Errorf("got %d articles, want 0", len(articles))
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	items := singleItem("Retry Test", "https://lwn.net/Articles/40/", "Mon, 01 Jan 2024 00:00:00 +0000", "")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	cfg := lwn.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := lwn.NewClient(cfg)

	start := time.Now()
	_, err := c.Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestGetUserAgent(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(rssXML("")))
	}))
	defer ts.Close()

	cfg := lwn.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	c := lwn.NewClient(cfg)
	_, _ = c.Latest(context.Background(), 0)

	if gotUA == "" {
		t.Error("request carried no User-Agent")
	}
}
