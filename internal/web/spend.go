package web

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/spend"
	"github.com/elijah688/metal-poster/internal/studio"
)

// DailyLimit is the most the app spends on Gemini in one day, as the ledger
// estimates it. Generate and regenerate are refused when today's spend
// plus their estimated cost would pass it.
const DailyLimit spend.Cents = 500

// Option changes how the server works.
type Option func(*config)

type config struct {
	studio []studio.Option
	ledger string
	now    func() time.Time
	costs  spend.Costs
}

// WithRetry sets how the server retries when Gemini is busy.
func WithRetry(r gemini.Retry) Option {
	return func(c *config) { c.studio = append(c.studio, studio.WithRetry(r)) }
}

// WithLedger saves the spend ledger at path.
func WithLedger(path string) Option { return func(c *config) { c.ledger = path } }

// WithClock makes the ledger tell the time with now, so a test can move to
// the next day.
func WithClock(now func() time.Time) Option { return func(c *config) { c.now = now } }

// WithCosts sets the estimated cost of each Gemini call.
func WithCosts(costs spend.Costs) Option { return func(c *config) { c.costs = costs } }

type spendResponse struct {
	Day   string  `json:"day"`   // YYYY-MM-DD
	Spent float64 `json:"spent"` // dollars
	Limit float64 `json:"limit"` // dollars
}

// reserve holds the estimated cost of a job against DailyLimit. If the job
// would pass the limit, it writes the refusal to w and ok is false. After
// ok, call release when the job ends.
func (s *server) reserve(w http.ResponseWriter, cost spend.Cents) (release func(), ok bool) {
	release, spent, held, ok, err := s.ledger.Reserve(cost, DailyLimit)
	if err != nil {
		log.Printf("spend: %v", err)
		writeError(w, http.StatusInternalServerError, "Today's spend could not be read, so nothing was made: "+err.Error())
		return nil, false
	}
	if !ok && held > 0 && spent+cost <= DailyLimit {
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf(
			"Other requests are still running, and with this one they could pass the daily limit of %s. Try again when they finish.",
			DailyLimit))
		return nil, false
	}
	if !ok {
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf(
			"Today's estimated spend is %s. This costs about %s more, which would pass the daily limit of %s. Try again tomorrow.",
			spent, cost, DailyLimit))
		return nil, false
	}
	return release, true
}

func (s *server) spend(w http.ResponseWriter, _ *http.Request) {
	day, spent, err := s.ledger.Today()
	if err != nil {
		log.Printf("spend: %v", err)
		writeError(w, http.StatusInternalServerError, "Today's spend could not be read: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, spendResponse{Day: day, Spent: spent.Dollars(), Limit: DailyLimit.Dollars()})
}
