# Product

<!-- impeccable:product-schema 1 -->

Source: `docs/specs/metal-poster.md`, `GLOSSARY.md` and `docs/adr/`, which the user confirmed as product truth. No live interview was run (the work ran as a subagent with no question channel); the user approved the direction in the session brief.

## Platform

web

## Users

One person on their own machine, for fun: they want a platinum-award-style Poster for a nu metal Band that doesn't exist, without hours of writing, image prompting and layout. Open-source users run the same app with their own Google Cloud account.

## Product Purpose

A small local web app. The user types an optional Vibe and clicks Generate. Gemini invents the Band, the Album and its Tracklist, and generates a Band Photo and an Album Cover. The app lays them out as a Poster: Band name on top, the Platinum Disc (Album Cover as its label) over the Band Photo, Tracklist with lengths at the bottom. Success: a Poster good enough to share or print, made in one click.

## Positioning

Gemini writes the words and paints only pictures; the page sets every word as real type (ADR-0001), and the app draws the Platinum Disc itself. Text is always sharp and spelled right.

## Operating Context

- Runs on localhost only, no hosting (ADR-0002). Works offline in fake mode (`make run-fake`), which returns canned words and flat placeholder images.
- Actions: Generate (optional Vibe), regenerate one part (words, Album Cover or Band Photo), Download PNG (2400×3600, 2:3; a copy is saved in the Poster's folder under `posters/`).
- A daily spend ledger keeps an estimate of what Gemini costs each day; the page shows today's estimated spend. A request is refused when its estimated cost would take today's spend past $5.
- Generation takes several seconds (text, then two images in parallel), so progress and clear errors matter.

## Capabilities and Constraints

- Terms follow `GLOSSARY.md`: Poster, Band, Album, Tracklist, Album Cover, Band Photo, Platinum Disc, Vibe.
- Gemini returns images at sizes it chooses; the app crops to fit.
- Tracklist: 10–12 songs, each 2:30–4:00.
- Fonts must be self-hosted or system fonts: no network at runtime.
- The on-screen Poster and the PNG export must match.
- Out of scope: hand-editing words, more than two generated images, galleries, accounts.

## Brand Commitments

- Every Band is nu metal.
- The look is dark, grungy and editorial, taking a reference only as loose inspiration. All content is original.
- No words on the Poster except those Gemini wrote (ADR-0001).

## Evidence on Hand

No real Posters, Band Photos or Album Covers are in the repo. Fake mode supplies two canned Bands (Rust Hymnal, Velvet Shrapnel) and flat colour placeholders.

## Product Principles

1. One click makes a whole Poster; everything else is optional.
2. The Poster is the product; the controls stay out of its way.
3. Words are type, never pixels in a generated image.
4. What you see is what you download.
5. Cost stays visible and capped.
