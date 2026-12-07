package gemini

import "errors"

// These errors are the app's words for what can go wrong at Google Cloud.
// The real client turns Vertex AI errors into them, and the fake returns
// them on request. Check them with errors.Is.
var (
	// ErrBusy means Gemini is busy (429 or 5xx). Retry it with backoff.
	ErrBusy = errors.New("Gemini is busy, try again in a minute")

	// ErrNotSignedIn means there are no Application Default Credentials,
	// or they expired.
	ErrNotSignedIn = errors.New("you are not signed in to Google Cloud. Run: gcloud auth application-default login")

	// ErrNoProject means gcloud has no active project.
	ErrNoProject = errors.New("no Google Cloud project is set. Run: gcloud config set project YOUR_PROJECT_ID")
)

// Known returns the error above that err wraps, or nil if it wraps none of
// them. A call that fails with a known error got no answer from Gemini, so
// it is not billed.
func Known(err error) error {
	for _, known := range []error{ErrBusy, ErrNotSignedIn, ErrNoProject} {
		if errors.Is(err, known) {
			return known
		}
	}
	return nil
}
