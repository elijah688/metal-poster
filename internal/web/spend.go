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
// estimates it. Generate and regenerate are refused once today's spend
// reaches it.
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

// underLimit tells if today's spend is below DailyLimit. If not, it writes
// the refusal to w.
func (s *server) underLimit(w http.ResponseWriter) bool {
	_, spent, err := s.ledger.Today()
	if err != nil {
		log.Printf("spend: %v", err)
		writeError(w, http.StatusInternalServerError, "Today's spend could not be read, so nothing was made: "+err.Error())
		return false
	}
	if spent >= DailyLimit {
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf(
			"Today's estimated spend is %s, which reaches the daily limit of %s. Try again tomorrow.",
			spent, DailyLimit))
		return false
	}
	return true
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
