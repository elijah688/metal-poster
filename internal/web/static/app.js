// Calls the local web API and shows the Poster that it returns.
"use strict";

const form = document.getElementById("controls");
const vibe = document.getElementById("vibe");
const button = document.getElementById("generate");
const status = document.getElementById("status");
const posterEl = document.getElementById("poster");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  button.disabled = true;
  status.textContent = "Generating…";
  try {
    const resp = await fetch("/api/posters", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ vibe: vibe.value.trim() }),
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
    button.disabled = false;
  }
});

function showPoster(p) {
  document.getElementById("band").textContent = p.band;
  document.getElementById("album").textContent = p.album.title;
  document.getElementById("band-photo").src = dataURL(p.bandPhoto);
  document.getElementById("album-cover").src = dataURL(p.albumCover);

  const list = document.getElementById("tracklist");
  list.replaceChildren(
    ...p.album.tracklist.map((t) => {
      const li = document.createElement("li");
      li.textContent = `${t.title} ${t.length}`;
      return li;
    }),
  );
  posterEl.hidden = false;
  document.dispatchEvent(new CustomEvent("poster", { detail: p }));
}

function dataURL(img) {
  return `data:${img.mimeType};base64,${img.data}`;
}
