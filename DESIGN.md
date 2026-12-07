---
name: Metal Poster
description: A platinum-award Poster for a nu metal Band that does not exist, set in real type over Gemini's pictures.
colors:
  steel-ground: "#0b0d10"
  rail-steel: "#111418"
  hairline: "#2a2f36"
  hairline-strong: "#444b54"
  bone: "#ece6da"
  bone-dim: "#a9a49a"
  bone-faint: "#8a857c"
  rust: "#c4502f"
  rust-deep: "#9c3b20"
  rust-poster: "#d8643f"
  on-rust: "#fff8ee"
  on-rust-muted: "#e3c9bd"
  rust-hover: "#d65c39"
  error-ground: "#2a1410"
  error-line: "#7a3020"
  photo-tint: "#8c97a3"
typography:
  band:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "680 Poster units max (fit to width, centred; two lines at 560 max)"
    fontWeight: 900
    lineHeight: 0.86
    letterSpacing: "0em"
  album:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "150 Poster units max (fit to width)"
    fontWeight: 800
    lineHeight: 1
  track:
    fontFamily: "Archivo Narrow, Arial Narrow, sans-serif"
    fontSize: "64 Poster units"
    fontWeight: 500
    lineHeight: 1
    fontFeature: "tnum"
  wordmark:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "2rem"
    fontWeight: 900
    lineHeight: 0.9
  generate:
    fontFamily: "Big Shoulders Display, Arial Narrow, sans-serif"
    fontSize: "1.6rem"
    fontWeight: 900
    letterSpacing: "0.02em"
  button:
    fontFamily: "Archivo Narrow, Arial Narrow, system-ui, sans-serif"
    fontSize: "0.95rem"
    fontWeight: 700
    letterSpacing: "0.05em"
  status:
    fontFamily: "Archivo Narrow, Arial Narrow, system-ui, sans-serif"
    fontSize: "0.98rem"
    fontWeight: 400
  spend:
    fontFamily: "Archivo Narrow, Arial Narrow, system-ui, sans-serif"
    fontSize: "0.9rem"
    fontWeight: 400
    fontFeature: "tnum"
  code:
    fontFamily: "ui-monospace, Menlo, Consolas, monospace"
    fontSize: "0.85rem"
    fontWeight: 400
    lineHeight: 1.35
  body:
    fontFamily: "Archivo Narrow, Arial Narrow, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 400
    lineHeight: 1.4
  label:
    fontFamily: "Archivo Narrow, Arial Narrow, system-ui, sans-serif"
    fontSize: "0.82rem"
    fontWeight: 700
    letterSpacing: "0.06em"
rounded:
  control: "2px"
  disc: "50%"
spacing:
  rail-gap: "1.75rem"
  rail-pad: "1.75rem 1.5rem"
  control-gap: "0.5rem"
  poster-margin: "150 Poster units"
components:
  button-primary:
    backgroundColor: "{colors.rust}"
    textColor: "{colors.on-rust}"
    typography: "{typography.generate}"
    rounded: "{rounded.control}"
    padding: "0.55rem 0.9rem 0.6rem"
  button-primary-hover:
    backgroundColor: "{colors.rust-hover}"
  button-primary-disabled:
    backgroundColor: "{colors.rust-deep}"
  button-secondary:
    backgroundColor: "transparent"
    textColor: "{colors.bone}"
    typography: "{typography.button}"
    rounded: "{rounded.control}"
    padding: "0.7rem 0.9rem"
  button-secondary-hover:
    backgroundColor: "#1b1f24"
  input:
    backgroundColor: "{colors.steel-ground}"
    textColor: "{colors.bone}"
    rounded: "{rounded.control}"
    padding: "0.7rem 0.75rem"
  status-error:
    backgroundColor: "{colors.error-ground}"
    textColor: "#f3d6cb"
    rounded: "{rounded.control}"
    padding: "0.7rem 0.8rem"
---

# Design System: Metal Poster

## Overview

**Creative North Star: "The Label Rep's Wall Award"**

A 90s nu metal record-company award crossed with a grunge-era music-magazine spread. The Poster is the product: a crushed, cold mono Band Photo, a heavy compressed Band name across the top, a real-looking Platinum Disc in the lower right corner with the Album Cover as its label, and the Tracklist set like the back of a sleeve. The app around it is a quiet steel rail that stays out of the Poster's way.

Grit comes from the subject's own print world: a photo overlaid on itself and desaturated like a cheap print, one fixed grain tile, and a vignette. It never comes from distressed fonts or fake scratches. All words are real type (ADR-0001), sharp at any size, and only Gemini's words appear on the Poster.

The page and the 2400 × 3600 PNG share one layout and one set of drawing functions (`internal/web/static/poster.js`), in Poster units. What you see is what you download.

**Key Characteristics:**
- Dark, cold, steel-blue ground; bone type; one rust accent.
- Compressed display face, huge, fitted to the Poster width.
- An app-drawn Platinum Disc whose grooves show the gaps between songs.
- Hard-edged, flat controls with hairline borders.
- The disc spins while Gemini works.

## Colors

Restrained: tinted near-black neutrals, bone type, and one rust accent that does real jobs.

### Primary
- **Rust** (#c4502f): the one primary button. With no Poster it is Generate; once a Poster is shown it is Download PNG. Nothing else in the UI.
- **Rust Poster** (#d8643f): the track numbers on the Poster. It is lighter than the UI rust so that it reads on the dark scrim.
- **Rust Deep** (#9c3b20): the primary button while busy.

### Neutral
- **Steel Ground** (#0b0d10): page and Poster ground; the colour of the scrims.
- **Rail Steel** (#111418): the controls rail.
- **Hairline** (#2a2f36) and **Hairline Strong** (#444b54): borders of the rail, inputs and buttons.
- **Bone** (#ece6da): all Poster words and the main UI text.
- **Bone Dim** (#a9a49a) and **Bone Faint** (#8a857c): labels, hints, placeholders, progress text.
- **Photo Tint** (#8c97a3): multiplied over the desaturated Band Photo to make it cold.
- **Error Ground** (#2a1410) with **Error Line** (#7a3020): the error box.

### Named Rules
**The One Rust Rule.** Rust marks the primary action and the track numbers. It is never a glow, a gradient or a decoration.

**The Gemini Paints No Words Rule.** The Poster carries only the Band name, the Album title and the Tracklist that Gemini wrote, plus track numbers. No app copy, no "certified" inscriptions.

## Typography

**Display Font:** Big Shoulders Display (self-hosted variable WOFF2, OFL)
**Body Font:** Archivo Narrow (self-hosted variable WOFF2, OFL)

**Character:** an industrial, compressed poster face for names, against a narrow, sturdy grotesque that reads like sleeve credits.

### Hierarchy
- **Band** (900, fitted up to 680 units, leading 0.86, uppercase): the first thing you see, and it owns the width. A name that is under 460 units on one line breaks onto two lines (up to 560) when that sets it at least 15% larger. A line that does not fill the width at its cap is centred, so the top never reads lopsided.
- **Album** (800, fitted up to 150 units, uppercase): sits above a bone hairline over the Tracklist. It shares its row with the disc, so it fits in the room left of the disc, not the full width.
- **Track** (500, 60 units; numbers 700 in rust; lengths 400 at 80% opacity, tabular): two columns, about 94 units per row. A long title shrinks on its own; it never squeezes.
- **Wordmark** (900, 2rem, uppercase): the app name in the rail; the page's h1. The Band name is the h2 and the Album title the h3.
- **Label** (700, 0.82rem, 0.06em tracking, uppercase): field labels and the rail heading.
- **Body** (400, 17px, 1.4): status and hints.

### Named Rules
**The Fit Not Squeeze Rule.** Text that is too long gets a smaller font size, measured once and shared by the page and the canvas. Never use canvas `maxWidth`, which squeezes glyphs and breaks parity.

## Layout

Desktop: a 19rem rail on the left (sticky, full height) and a stage that centres the Poster at the largest 2:3 size that fits the viewport height. Below 760px the rail stacks on top and the Poster goes full width.

The Poster is a 2400 × 3600 unit canvas. CSS uses `--u: calc(100cqw / 2400)` on the Poster container, so every position is `calc(N * var(--u))` with the same N the canvas uses. Margins are 150 units; the Band name starts at 140; the disc has radius 400 and its centre at (1850, 2400): its right edge on the right margin and its foot at 2800, just above the rule; the Album title is at 2660 and stops 80 units left of the disc, the rule at 2830 and the Tracklist from 2880 down to the bottom margin (3450): its rows spread to fill that space, at most 128 units apart, so no empty band is left under it. `Poster.DISC` holds these numbers; the page places the disc element from it, so the screen and the PNG cannot drift.

Rail rhythm: 1.75rem between groups, 0.5rem inside a group. The rail reads top to bottom: Vibe, three example Vibes and Generate; then, once a Poster is shown, Download PNG, Back to previous Poster and the regenerate group; then the status box; the spend readout (#9) sits at the foot of the rail. Below 760px the status box docks to the bottom of the screen, so progress, Cancel and errors stay in view while the page is scrolled to the Poster.

### Named Rules
**The Faces Stay Clear Rule.** The Band Photo prompt puts the band in the lower two thirds with empty space above, so the faces land in the middle of the Poster. Nothing opaque sits over the middle band of the Poster. The disc lives in the lower right corner, over legs and floor, never over faces.

## Elevation & Depth

Flat UI. Depth lives only in the Poster: the disc has a soft radial shadow painted under it, scrims fall off from the top and bottom, and a vignette darkens the corners. The Poster itself floats on the stage with one ambient shadow.

### Shadow Vocabulary
- **Poster lift** (`box-shadow: 0 1.5rem 4rem rgba(0,0,0,0.55)` plus a 1px hairline outline): the Poster on the stage. The outline keeps a dark Poster from melting into the stage.
- **Status dock** (`box-shadow: 0 -0.75rem 2rem rgba(0,0,0,0.55)` plus a hairline-strong top border): below 760px only, so the docked status box reads as above the Poster it covers.
- **Disc shadow** (radial gradient, black 75% to 0, offset 50 units down): painted on the art canvas, so it does not turn when the disc spins.

## Shapes

Hard edges. Controls use a 2px radius, which reads as square. The only round things are the Platinum Disc, its label and its spindle hole, which cuts through to the photo.

## Components

### Buttons
- **Shape:** near-square (2px).
- **Primary:** rust fill, display face 900 at 1.6rem, uppercase. Hover lightens to #d65c39. Only one button is primary at a time (`setRank`): Generate while there is no Poster, Download PNG once there is one. Busy Generate reads "Generating…" on Rust Deep.
- **Secondary (New Poster, Back to previous Poster, New words, New Album Cover, New Band Photo):** transparent with a hairline-strong border, label face uppercase. Hover shows a bone border and a #1b1f24 fill. Active nudges down 1px. Once a Poster is shown, Generate becomes the secondary "New Poster", so a stray click does not spend money on a Poster the user did not mean to replace.
- **Disabled:** every rail button disables while a request or a PNG render runs (`lockControls`), except the status box's own buttons, so Cancel always works. A disabled button shows `cursor: progress` only while the app works (`body[data-working]`); otherwise `not-allowed`.
- **Regenerate labels:** "New words", "New Album Cover", "New Band Photo" on desktop; below 760px the three sit in one row as "Words", "Cover", "Photo" under the "Make one part again" heading (the full name stays the accessible name).
- **Shortcuts:** with a Poster shown, W, C and P make one part again and D downloads. Each button shows its key as a small hairline `kbd` at its right edge; the hints hide on touch screens and below 760px. Keys do nothing while focus is in a field, with a modifier held, or while the rail is locked.
- **Example Vibes:** three quiet hairline chips under the Vibe box (label face, sentence case, ink-2). A click fills the box and focuses it. They are original phrases, not real bands.

### Poster's Vibe
The Vibe that made the Poster is saved with it (`vibe.txt` in its folder) and shown under "Make one part again" ("Vibe: “…”" or "Vibe: Gemini picked."). New words use that saved Vibe, not the box. When the box no longer matches, a hairline rust-line note says so: "The Vibe box has changed. New words keep this Poster’s Vibe; New Poster uses the box."

### Inputs / Fields
- **Style:** steel ground, hairline-strong border, 2px radius, rust caret.
- **Focus:** the border turns bone. The focus ring elsewhere is a 2px bone outline at 2px offset.

### Status
- **Progress:** bone text, a Cancel button (Escape also cancels) and the elapsed time (m:ss, tabular, ink-2) at the right of the Cancel row. The clock is `aria-hidden`, so a screen reader is not told a new number each second. The spinning disc is the only motion; there is no second spinner. While busy the Poster's empty-state line hides, so it never says "press Generate" while Gemini works.
- **Cancel:** aborts the request; the server stops calling Gemini. The copy is honest: "Gemini may still charge for a call it had already started." After a cancelled regenerate the page reloads the saved Poster, in case the cancel came too late.
- **Error:** a tinted rust box (error ground, error line) with light text, a Retry button that repeats the same request, and Dismiss. Errors are full sentences that name the action that failed, the problem and the recovery ("New Album Cover failed. Gemini is busy, try again in a minute. The Poster is unchanged."). A fix that is a command (`gcloud …`) comes from the server's `command` field and shows in its own code box with Copy command. Focus moves to Retry.
- **Undo (Back to previous Poster):** the page keeps the Poster it showed before the last Generate or regenerate. After a regenerate it sends the old Poster back with `PUT /api/posters/{id}` (no Gemini call, no cost), so the saved Poster matches the screen. Pressing it again goes forward.

### Platinum Disc (signature)
Drawn by `Poster.drawDisc`: a conic platinum sheen, fine concentric grooves, darker gap rings placed by each song's share of the running time, a bright rim, the photo's grain at low strength so the metal looks printed, the Album Cover clipped to a label of 36% radius, and a spindle hole. It sits in the lower right corner at radius 400 (see Layout), small enough to leave the Band's faces clear. It spins at 1.6s per turn while Gemini works; with reduced motion it pulses instead.

## Do's and Don'ts

### Do:
- **Do** change the Poster only in `poster.js`, in Poster units, so the page and the PNG stay the same.
- **Do** load every face with `Poster.fontsReady()` before you measure or draw text on a canvas.
- **Do** keep scrims strong enough that bone type reads on a bright, busy Band Photo.
- **Do** keep the rail quiet: one rust button, hairline controls.

### Don't:
- **Don't** add words to the Poster that Gemini did not write.
- **Don't** use CSS `filter` on the Poster images; the canvas export cannot match it everywhere. Use canvas blend modes.
- **Don't** load fonts from the network; the app must work offline in fake mode.
- **Don't** add glows, gradients on text, or rounded cards.
