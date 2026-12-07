// Regenerate buttons: each one asks the server to make one part of the shown
// Poster again (words, cover or photo) and shows the Poster it returns. The
// server saves it in place. app.js fires a "poster" event with the Poster
// each time it shows one, and runJob (app.js) runs the request.
//
// New words use the Vibe saved with the Poster, not the Vibe box: the group
// shows that Vibe, and says so when the box no longer matches it.
"use strict";

(() => {
  const group = document.getElementById("regenerate");
  const buttons = group.querySelectorAll("button[data-part]");
  const vibe = document.getElementById("vibe");
  const posterVibe = document.getElementById("poster-vibe");
  const changed = document.getElementById("vibe-changed");
  let current = null;

  document.addEventListener("poster", (event) => {
    current = event.detail;
    document.getElementById("result").hidden = false;
    showVibe();
  });
  vibe.addEventListener("input", showVibe);

  function showVibe() {
    if (!current) return;
    const v = current.vibe || "";
    if (v) {
      const q = document.createElement("q");
      q.textContent = v;
      posterVibe.replaceChildren("Vibe: ", q);
    } else {
      posterVibe.textContent = "Vibe: Gemini picked.";
    }
    changed.hidden = vibe.value.trim() === v;
  }

  for (const button of buttons) {
    button.addEventListener("click", () => regenerate(button.dataset.part));
  }

  function regenerate(part) {
    if (!current) return;
    // Each request saves the whole Poster, so allow only one at a time:
    // runJob (app.js) disables every control until it is done.
    runJob({
      url: `/api/posters/${encodeURIComponent(current.id)}/regenerate`,
      body: { part },
      busy: LABELS[part],
      failed: `${NAMES[part]} failed.`,
      unchanged: true,
    });
  }

  const NAMES = { words: "New words", cover: "New Album Cover", photo: "New Band Photo" };

  const LABELS = {
    words: "Gemini is writing new words.",
    cover: "Gemini is painting a new Album Cover.",
    photo: "Gemini is painting a new Band Photo.",
  };
})();
