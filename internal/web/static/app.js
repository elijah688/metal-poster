// Calls the local web API and shows the Poster that it returns. The Poster
// design lives in poster.js; this file puts it on the page.
"use strict";

const form = document.getElementById("controls");
const vibe = document.getElementById("vibe");
const button = document.getElementById("generate");
const status = document.getElementById("status");
const posterEl = document.getElementById("poster");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  button.textContent = "Generating…";
  setBusy(true, "Gemini is writing the Band and painting two pictures. This takes up to a minute.");
  if (window.matchMedia("(max-width: 760px)").matches) {
    posterEl.scrollIntoView({ behavior: "smooth", block: "start" });
  }
  try {
    const resp = await fetch("/api/posters", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ vibe: vibe.value.trim() }),
    });
    const body = await readBody(resp);
    await showPoster(body);
    setStatus("");
  } catch (err) {
    setStatus(`Generate failed. ${failText(err)}`, "error");
  } finally {
    setBusy(false);
    button.textContent = "Generate";
  }
});

// setStatus shows a message under the controls. kind is "busy" for
// progress, "error" for a failure, or empty.
function setStatus(text, kind = "") {
  status.textContent = text;
  if (kind) status.dataset.kind = kind;
  else delete status.dataset.kind;
}

// readBody returns the JSON body of resp, or throws an Error with the
// server's message. A body that is not JSON (a proxy page) gives a plain
// message, not a parse error. A 204 No Content gives null. All the page's
// scripts use it.
async function readBody(resp) {
  if (resp.status === 204) return null;
  let body = null;
  try {
    body = await resp.json();
  } catch {
    body = null;
  }
  if (!resp.ok || !body) {
    throw new Error((body && body.error) || `The server answered ${resp.status}.`);
  }
  return body;
}

// failText turns an Error into text for the status box.
function failText(err) {
  if (err instanceof TypeError) {
    return "The app server did not answer. Check that it is still running.";
  }
  return err.message;
}

// lockControls disables every control in the rail.
function lockControls(locked) {
  for (const b of document.querySelectorAll(".rail button")) b.disabled = locked;
}

// setBusy spins the Platinum Disc and disables every control while the
// server works, so only one request runs at a time.
function setBusy(busy, text) {
  lockControls(busy);
  if (busy) {
    posterEl.dataset.busy = "";
    setStatus(text, "busy");
  } else {
    delete posterEl.dataset.busy;
  }
}

async function showPoster(p) {
  const [photo, cover] = await Promise.all([
    loadImage(p.bandPhoto),
    loadImage(p.albumCover),
    Poster.fontsReady(),
  ]);
  view = { p, photo, cover };
  paint();
  posterEl.dataset.state = "shown";
  document.dispatchEvent(new CustomEvent("poster", { detail: p }));
}

// view is the Poster on screen, with its decoded images.
let view = { p: null, photo: null, cover: null };

const art = document.getElementById("poster-art");
const disc = document.getElementById("poster-disc");

// paint draws the canvases at the Poster's on-screen size and sets the
// words from the shared layout.
function paint() {
  const { p, photo, cover } = view;
  const dpr = window.devicePixelRatio || 1;
  const width = posterEl.clientWidth;
  if (!width) return;
  const scale = (width * dpr) / Poster.W;

  art.width = Math.round(Poster.W * scale);
  art.height = Math.round(Poster.H * scale);
  const a = art.getContext("2d");
  a.setTransform(scale, 0, 0, scale, 0, 0);
  Poster.drawArt(a, photo);

  const side = Poster.DISC.r * 2;
  disc.width = disc.height = Math.round(side * scale);
  const d = disc.getContext("2d");
  d.setTransform(scale, 0, 0, scale, 0, 0);
  Poster.drawDisc(d, cover, p ? p.album.tracklist : null);

  setWords(p);
}

function setWords(p) {
  const band = document.getElementById("band");
  const album = document.getElementById("album");
  const rule = document.getElementById("rule");
  const list = document.getElementById("tracklist");
  if (!p) {
    band.replaceChildren();
    album.textContent = "";
    rule.hidden = true;
    list.replaceChildren();
    return;
  }
  const l = Poster.layoutPoster(p);
  const u = (n) => `calc(${n} * var(--u))`;
  const place = (el, x, y, size) => {
    el.style.left = u(x);
    el.style.top = u(y);
    el.style.fontSize = u(size);
  };

  band.setAttribute("aria-label", p.band);
  band.replaceChildren(
    ...l.band.map((b) => {
      const span = document.createElement("span");
      span.setAttribute("aria-hidden", "true");
      span.textContent = b.text;
      place(span, b.x, b.y, b.size);
      return span;
    }),
  );

  album.textContent = l.album.text;
  album.setAttribute("aria-label", p.album.title);
  place(album, l.album.x, l.album.y, l.album.size);

  rule.hidden = false;
  rule.style.left = u(l.rule.x);
  rule.style.top = u(l.rule.y);
  rule.style.width = u(l.rule.width);
  rule.style.height = u(l.rule.height);

  list.replaceChildren(
    ...l.tracks.map((t) => {
      const li = document.createElement("li");
      const num = document.createElement("span");
      num.className = "num";
      num.textContent = t.num;
      num.setAttribute("aria-hidden", "true");
      place(num, t.x, t.y, t.size);

      const title = document.createElement("span");
      title.className = "title";
      title.textContent = t.title;
      place(title, t.titleX, t.y + (t.size - t.titleSize) / 2, t.titleSize);

      const len = document.createElement("span");
      len.className = "len";
      len.textContent = t.length;
      place(len, t.x, t.y, t.size);
      len.style.left = "auto";
      len.style.right = u(Poster.W - t.x - t.width);

      li.append(num, title, len);
      return li;
    }),
  );
}

new ResizeObserver(() => paint()).observe(posterEl);
Poster.fontsReady().then(paint);

function loadImage(img) {
  return new Promise((resolve, reject) => {
    const el = new Image();
    el.onload = () => resolve(el);
    el.onerror = () => reject(new Error("An image from the server did not load."));
    el.src = dataURL(img);
  });
}

function dataURL(img) {
  return `data:${img.mimeType};base64,${img.data}`;
}
