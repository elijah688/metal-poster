// Regenerate buttons: each one asks the server to make one part of the shown
// Poster again (words, cover or photo) and shows the Poster it returns. The
// server saves it in place. app.js fires a "poster" event with the Poster
// each time it shows one, and showPoster (app.js) shows the new one.
"use strict";

(() => {
  const group = document.getElementById("regenerate");
  const buttons = group.querySelectorAll("button[data-part]");
  const generate = document.getElementById("generate");
  const vibe = document.getElementById("vibe");
  const status = document.getElementById("status");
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
    // Each request saves the whole Poster, so allow only one at a time.
    setBusy(true);
    status.textContent = "Regenerating…";
    try {
      const resp = await fetch(`/api/posters/${encodeURIComponent(current.id)}/regenerate`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ part, vibe: vibe.value.trim() }),
      });
      const body = await resp.json();
      if (!resp.ok) {
        throw new Error(body.error || `The server answered ${resp.status}.`);
      }
      showPoster(body);
      status.textContent = "";
    } catch (err) {
      status.textContent = err.message;
    } finally {
      setBusy(false);
    }
  }

  function setBusy(busy) {
    generate.disabled = busy;
    for (const button of buttons) button.disabled = busy;
  }
})();
