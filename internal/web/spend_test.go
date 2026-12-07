package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
	"github.com/elijah688/metal-poster/internal/spend"
	"github.com/elijah688/metal-poster/internal/web"
)

// spendToday is the body of GET /api/spend.
type spendToday struct {
	Day   string  `json:"day"`
	Spent float64 `json:"spent"`
	Limit float64 `json:"limit"`
}

func getSpend(t *testing.T, srv *httptest.Server) spendToday {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/spend")
	if err != nil {
		t.Fatalf("GET /api/spend: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/spend: status = %d, want 200", resp.StatusCode)
	}
	var s spendToday
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		t.Fatalf("decode spend: %v", err)
	}
	return s
}

func TestSpendStartsAtZeroWithAFiveDollarLimit(t *testing.T) {
	srv := newServer(t, gemini.NewFake())

	got := getSpend(t, srv)

	if got.Spent != 0 || got.Limit != 5 {
		t.Errorf("spend = %+v, want $0 spent of a $5 limit", got)
	}
}

// fakeCosts make the sums easy: a whole Poster costs $1 + 2 × $0.50 = $2.
var fakeCosts = web.WithCosts(spend.Costs{Words: 100, Image: 50})

func TestEachGeminiCallAddsItsCost(t *testing.T) {
	srv, _ := newServerIn(t, gemini.NewFake(), fakeCosts)

	_, p := generate(t, srv, `{}`)
	if got := getSpend(t, srv).Spent; got != 2 {
		t.Fatalf("after generate: spent = $%v, want $2 (words $1 + two images $0.50)", got)
	}
	regenerate(t, srv, p.ID, `{"part":"cover"}`)
	if got := getSpend(t, srv).Spent; got != 2.5 {
		t.Errorf("after a new Album Cover: spent = $%v, want $2.50", got)
	}
	regenerate(t, srv, p.ID, `{"part":"words"}`)
	if got := getSpend(t, srv).Spent; got != 3.5 {
		t.Errorf("after new words: spent = $%v, want $3.50", got)
	}
}

// fiveDollarPoster makes one Poster cost exactly the daily limit.
var fiveDollarPoster = web.WithCosts(spend.Costs{Words: 100, Image: 200})

// refusal posts body to path and returns the status and error message.
func refusal(t *testing.T, srv *httptest.Server, path, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	var b struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return resp.StatusCode, b.Error
}

func TestRequestsAreRefusedOnceTodaysSpendReachesFiveDollars(t *testing.T) {
	fake := gemini.NewFake()
	srv, _ := newServerIn(t, fake, fiveDollarPoster)
	_, p := generate(t, srv, `{}`)
	if got := getSpend(t, srv).Spent; got != 5 {
		t.Fatalf("spent = $%v, want $5", got)
	}

	cases := []struct{ name, path, body string }{
		{"generate", "/api/posters", `{}`},
		{"regenerate words", "/api/posters/" + p.ID + "/regenerate", `{"part":"words"}`},
		{"regenerate cover", "/api/posters/" + p.ID + "/regenerate", `{"part":"cover"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, msg := refusal(t, srv, c.path, c.body)
			if status != http.StatusTooManyRequests {
				t.Errorf("status = %d, want 429", status)
			}
			if !strings.Contains(msg, "$5.00") || !strings.Contains(msg, "tomorrow") {
				t.Errorf("message = %q, want it to name the $5.00 limit and say to come back tomorrow", msg)
			}
		})
	}
	if n := len(fake.Vibes()); n != 1 {
		t.Errorf("Gemini wrote words %d times, want 1: a refused request must not call Gemini", n)
	}
	if n := fake.AlbumCoverCalls(); n != 1 {
		t.Errorf("Gemini made %d Album Covers, want 1", n)
	}
	if got := getSpend(t, srv).Spent; got != 5 {
		t.Errorf("spent = $%v after refusals, want $5", got)
	}
}

func TestARequestThatWouldPassFiveDollarsIsRefused(t *testing.T) {
	fake := gemini.NewFake()
	srv, _ := newServerIn(t, fake, fakeCosts)
	generate(t, srv, `{}`)
	_, p := generate(t, srv, `{}`)
	if got := getSpend(t, srv).Spent; got != 4 {
		t.Fatalf("spent = $%v, want $4", got)
	}

	// A third Poster costs $2, and $4 + $2 passes the limit.
	status, msg := refusal(t, srv, "/api/posters", `{}`)
	if status != http.StatusTooManyRequests {
		t.Errorf("generate: status = %d, want 429", status)
	}
	if !strings.Contains(msg, "$5.00") {
		t.Errorf("message = %q, want it to name the $5.00 limit", msg)
	}
	if n := len(fake.Vibes()); n != 2 {
		t.Errorf("Gemini wrote words %d times, want 2: a refused request must not call Gemini", n)
	}

	// A new Album Cover costs $0.50, and $4.50 is inside the limit.
	if resp, _ := regenerate(t, srv, p.ID, `{"part":"cover"}`); resp.StatusCode != http.StatusOK {
		t.Errorf("new Album Cover: status = %d, want 200", resp.StatusCode)
	}
}

// gatedWords is a Gemini client whose Words calls wait until open is
// closed. A test uses it to keep requests in flight at the same time.
type gatedWords struct {
	*gemini.Fake
	open chan struct{}
}

func (g gatedWords) Words(ctx context.Context, vibe string) (poster.Words, error) {
	<-g.open
	return g.Fake.Words(ctx, vibe)
}

func TestRequestsAtTheSameTimeCannotTogetherPassFiveDollars(t *testing.T) {
	g := gatedWords{Fake: gemini.NewFake(), open: make(chan struct{})}
	srv, _ := newServerIn(t, g, fakeCosts)

	// Three $2 Posters at once: only two fit in $5.
	type answer struct {
		status int
		msg    string
	}
	answers := make(chan answer, 3)
	for range 3 {
		go func() {
			resp, err := http.Post(srv.URL+"/api/posters", "application/json", strings.NewReader(`{}`))
			if err != nil {
				answers <- answer{msg: err.Error()}
				return
			}
			defer resp.Body.Close()
			var b struct {
				Error string `json:"error"`
			}
			json.NewDecoder(resp.Body).Decode(&b)
			answers <- answer{resp.StatusCode, b.Error}
		}()
	}
	select {
	case a := <-answers:
		if a.status != http.StatusTooManyRequests {
			t.Errorf("first answer: status = %d, want 429", a.status)
		}
		if !strings.Contains(a.msg, "still running") {
			t.Errorf("message = %q, want it to say that other requests are still running", a.msg)
		}
	case <-time.After(2 * time.Second):
		t.Error("no request was refused while three were in flight")
	}
	close(g.open)
	for range 2 {
		if a := <-answers; a.status != http.StatusOK {
			t.Errorf("status = %d (%s), want 200 for the two Posters that fit", a.status, a.msg)
		}
	}

	if got := getSpend(t, srv).Spent; got != 4 {
		t.Errorf("spent = $%v, want $4 for two Posters", got)
	}
}

// clock is a test clock that a test can move forward.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func TestTheLimitResetsTheNextDay(t *testing.T) {
	clk := &clock{now: time.Date(2026, 12, 7, 23, 59, 0, 0, time.Local)}
	srv, _ := newServerIn(t, gemini.NewFake(), fiveDollarPoster, web.WithClock(clk.Now))
	generate(t, srv, `{}`)
	if status, _ := refusal(t, srv, "/api/posters", `{}`); status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 at the limit", status)
	}

	clk.Set(time.Date(2026, 12, 8, 0, 1, 0, 0, time.Local))

	if got := getSpend(t, srv); got.Spent != 0 || got.Day != "2026-12-08" {
		t.Errorf("spend = %+v, want $0 on 2026-12-08", got)
	}
	if resp, _ := generate(t, srv, `{}`); resp.StatusCode != http.StatusOK {
		t.Errorf("generate on the next day: status = %d, want 200", resp.StatusCode)
	}
}

func TestTodaysSpendSurvivesARestart(t *testing.T) {
	ledger := web.WithLedger(filepath.Join(t.TempDir(), "spend.json"))
	first, _ := newServerIn(t, gemini.NewFake(), fakeCosts, ledger)
	generate(t, first, `{}`)
	first.Close()

	second, _ := newServerIn(t, gemini.NewFake(), fakeCosts, ledger)

	if got := getSpend(t, second).Spent; got != 2 {
		t.Errorf("spent = $%v after a restart, want the $2 from before", got)
	}
}

func TestABadAnswerFromGeminiStillCosts(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailAlbumCover(errors.New("Gemini returned no Album Cover"), -1)
	srv, _ := newServerIn(t, fake, fakeCosts)

	if resp, _ := generate(t, srv, `{}`); resp.StatusCode == http.StatusOK {
		t.Fatal("generate: status = 200, want an error")
	}

	if got := getSpend(t, srv).Spent; got != 2 {
		t.Errorf("spent = $%v, want $2: Gemini answered each call, so each one is billed", got)
	}
}

func TestBusyTriesCostNothing(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailWords(gemini.ErrBusy, 2)
	fake.FailBandPhoto(gemini.ErrBusy, 1)
	srv, _ := newServerIn(t, fake, fakeCosts, fastRetry)

	if resp, _ := generate(t, srv, `{}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("generate: status = %d, want 200 after retries", resp.StatusCode)
	}

	if got := getSpend(t, srv).Spent; got != 2 {
		t.Errorf("spent = $%v, want $2: Vertex AI does not bill a busy call", got)
	}
}

func TestFailedPosterStillCountsTheCallsThatWorked(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailAlbumCover(gemini.ErrNotSignedIn, -1)
	srv, _ := newServerIn(t, fake, fakeCosts)

	if resp, _ := generate(t, srv, `{}`); resp.StatusCode == http.StatusOK {
		t.Fatal("generate: status = 200, want an error")
	}

	if got := getSpend(t, srv).Spent; got != 1.5 {
		t.Errorf("spent = $%v, want $1.50 for the words and the Band Photo", got)
	}
}
