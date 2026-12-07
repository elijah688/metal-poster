# Spec: Metal Poster generator

Tracking issue: #1. Tickets live as GitHub issues and link to #1.

## Problem Statement

I want a fun, platinum-award-style poster for a nu metal band that doesn't exist: a band name, an album, songs with lengths, a band photo and an album cover. Making that by hand takes hours of writing, image prompting and layout.

## Solution

A small local web app. I type an optional **Vibe** and click Generate. Gemini invents the **Band**, the **Album** and its **Tracklist**, and generates a **Band Photo** and an **Album Cover**. The app lays everything out as a **Poster**: the Band name on top, the **Platinum Disc** (with the Album Cover as its label) over the Band Photo, and the Tracklist at the bottom. I can regenerate single parts, download the Poster as a PNG, and every Poster is saved locally.

## User Stories

1. As a user, I want to open the app in my browser on my own machine, so that I don't need any hosting.
2. As a user, I want to type an optional Vibe, so that I can steer the Band and Album.
3. As a user, I want to leave the Vibe blank, so that Gemini surprises me.
4. As a user, I want one Generate button, so that one click makes a whole Poster.
5. As a user, I want every Band to be nu metal, so that the Posters fit one genre.
6. As a user, I want Gemini to invent the Band name, so that I don't have to.
7. As a user, I want Gemini to invent the Album title, so that the Poster has a headline record.
8. As a user, I want a Tracklist of 10–12 songs, so that it feels like a real Album.
9. As a user, I want each song to have a length between 2:30 and 4:00, so that the Tracklist looks believable.
10. As a user, I want Gemini to generate a Band Photo, so that the Band has faces and a look.
11. As a user, I want Gemini to generate an Album Cover, so that the Album has its own art.
12. As a user, I want the Album Cover shown as the label of a shiny Platinum Disc, so that the Poster reads as a platinum award.
13. As a user, I want the Band Photo filling the background, so that the Band is the backdrop of the Poster.
14. As a user, I want the Band name big at the top, so that it's the first thing I see.
15. As a user, I want the Tracklist with lengths at the bottom, so that the songs are easy to read.
16. As a user, I want all text sharp and spelled right, so that song titles are never garbled.
17. As a user, I want a progress state while generating, so that I know it's working.
18. As a user, I want a clear error if Gemini or Google Cloud fails, so that I know what went wrong.
19. As a user, I want to regenerate just the Band name and Album title, so that I can keep the pictures I like.
20. As a user, I want to regenerate just the Album Cover, so that I can try another cover.
21. As a user, I want to regenerate just the Band Photo, so that I can try another photo.
22. As a user, I want to download the Poster as a large 2:3 PNG, so that I can share or print it.
23. As a user, I want every Poster saved to a `posters/` folder, so that I keep a history.
24. As a user, I want the app to stop generating once it estimates $5 spent today, so that I can't overspend.
25. As a user, I want to see today's estimated spend, so that I know how close I am to the limit.
26. As a user, I want the app to use my existing gcloud login and project, so that there are no keys or config files.
27. As a user, I want clear instructions when I'm not signed in to gcloud, so that I know what to run.
28. As a user, I want the app to retry when Gemini is busy, so that one busy moment doesn't fail the whole Poster.
29. As a user, I want images cropped to fit the layout, so that the Poster looks right whatever size Gemini returns.
30. As an open-source user, I want to run it with my own Google Cloud account, so that I pay for my own Posters.
31. As an open-source user, I want a short README, so that I can get it running.
32. As a developer, I want `make run` to start the app, so that I don't need to remember commands.
33. As a developer, I want `make run-fake` to start the app with a fake Gemini, so that I can work on the layout for free and offline.
34. As a developer, I want `make test` and CI on every pull request, so that nothing merges to `main` until it passes.

## Implementation Decisions

- A Go server that listens on localhost only and serves one built-in web page. There is no public website (ADR-0002).
- Gemini 3.5 Flash on Vertex AI writes the Band, Album and Tracklist as structured output. Gemini 3 Pro Image generates the Band Photo and Album Cover.
- Gemini never paints text into images. The page sets all text over the images (ADR-0001). Image prompts ask for no text or logos.
- The app draws the Platinum Disc itself. Each Poster costs two images, about $0.30.
- Auth uses Google Application Default Credentials. The project comes from gcloud's active project. The repo holds no keys, project ID or config file.
- Gemini ignores exact sizes, so the app crops and fits images itself.
- Text first, then the two images in parallel. Busy (429) responses retry with backoff.
- Local web API: generate a Poster (optional Vibe), and regenerate one part of an existing Poster (words, Album Cover or Band Photo).
- Each Poster is saved under `posters/` with its words, both images and the PNG once it's downloaded.
- A local daily spend ledger with an estimated cost per call. Generation is refused at $5/day.
- PNG export: the page renders the Poster at 2400×3600, downloads it, and saves a copy to the Poster's folder.
- The layout takes the dark, grungy editorial look of the reference as loose inspiration only. All content is original.
- Public GitHub repo, MIT license.
- Makefile targets: `run` (real Gemini), `run-fake` (the fake Gemini returns canned words and placeholder images), `test`, `vet`, `build`, `check`. `build`, `test`, `vet` and `check` already exist.
- The fake Gemini is the same fake the tests use. It lives in the app, behind the Vertex client.
- CI already exists: GitHub Actions runs gofmt and `make check` on every pull request. `main` is protected. Merging needs a pull request with the `check` job green.

## Testing Decisions

- A good test drives the app only through its local web API and checks what a user would see: the returned Poster, the saved files, and refusals. It never checks internals.
- One seam: the web API, with a fake Gemini behind the Vertex client. There are no real network calls or costs in tests.
- Covered: a full Poster on generate, the Vibe passed through, the Tracklist rules (10–12 songs, 2:30–4:00), saving to `posters/`, regenerating each part while the other parts stay unchanged, the $5/day refusal, retry on busy, and clear errors when not signed in or Gemini fails.
- Not automated: how the Poster looks and the PNG download. Those are checked by eye and reviewed with `/impeccable`.
- There is no prior art in this repo. Use Go's standard testing and `httptest`.

## Out of Scope

- Hosting or a public website.
- Genres other than nu metal.
- Editing the words by hand.
- More than two generated images per Poster.
- Accounts, sharing or a gallery page.
- Printing services.
- Docker Compose or emulators. There is no emulator for Vertex AI or Gemini. The fake Gemini covers local work.

## Further Notes

- Terms follow `GLOSSARY.md`. Decisions are in `docs/adr/0001` and `0002`.
- Cost figures are estimates. Check them against Vertex pricing when building.
