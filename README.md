# metal-poster

A local web app that invents a nu metal band and makes a platinum-award poster for it, with Gemini on Vertex AI.

It runs only on your own machine, with your own Google Cloud account. There is no public website, and the repo has no keys or project ID.

## Cost

Each Poster costs about $0.30 on your Google Cloud bill (two images). The app keeps a local daily spend ledger in `posters/spend.json` and refuses to generate more after $5 in one day. The figures are estimates.

## Set up

1. Install [Go](https://go.dev/doc/install) 1.26 or later and the [gcloud CLI](https://cloud.google.com/sdk/docs/install).
2. Sign in:

   ```sh
   gcloud auth application-default login
   ```

3. Pick a Google Cloud project that has billing and the Vertex AI API enabled:

   ```sh
   gcloud config set project YOUR_PROJECT_ID
   gcloud services enable aiplatform.googleapis.com
   ```

   Or set `GOOGLE_CLOUD_PROJECT=YOUR_PROJECT_ID`. It has priority over the gcloud project.

## Run

```sh
make run        # real Gemini on Vertex AI
make run-fake   # fake Gemini: no network calls, no cost
make test       # run the tests (no network calls, no cost)
```

Then open http://127.0.0.1:7666. To use a different port: `make run PORT=8080`.

Each Poster is saved under `posters/<id>/`.

## License

MIT
