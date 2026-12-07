// Regenerate buttons: each one asks the server to make one part of the shown
// Poster again (words, cover or photo) and shows the Poster it returns. The
// server saves it in place. app.js fires a "poster" event with the Poster
// each time it shows one, and showPoster (app.js) shows the new one.
"use strict";

(() => {
  const group = document.getElementById("regenerate");
  const buttons = group.querySelectorAll("button[data-part]");
  const vibe = document.getElementById("vibe");
  let current = null;

  document.addEventListener("poster", (event) => {
    current = event.detail;
    group.hidden = false;
  });

  for (const button of buttons) {
    button.addEventListener("click", () => regenerate(button.dataset.part));
  }

  async function regenerate(part) {
    if (!current) return;
    // Each request saves the whole Poster, so allow only one at a time:
    // setBusy (app.js) disables every control until it is done.
    setBusy(true, LABELS[part]);
    try {
      const resp = await fetch(`/api/posters/${encodeURIComponent(current.id)}/regenerate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ part, vibe: vibe.value.trim() }),
      });
      const body = await readBody(resp);
      await showPoster(body);
      setStatus("");
    } catch (err) {
      setStatus(`${NAMES[part]} failed. ${failText(err)} The Poster is unchanged.`, "error");
    } finally {
      setBusy(false);
    }
  }

  const NAMES = { words: "New words", cover: "New Album Cover", photo: "New Band Photo" };

  const LABELS = {
    words: "Gemini is writing new words.",
    cover: "Gemini is painting a new Album Cover.",
    photo: "Gemini is painting a new Band Photo.",
  };
})();
