// Calls the local web API and shows the Poster that it returns. The Poster
// design lives in poster.js; this file puts it on the page, runs the status
// box (progress, Cancel, errors with Retry) and keeps the Poster shown
// before the last replace, for Undo.
"use strict";

const form = document.getElementById("controls");
const vibe = document.getElementById("vibe");
const button = document.getElementById("generate");
const download = document.getElementById("download");
const undoButton = document.getElementById("undo");
const statusBox = document.getElementById("status-box");
const status = document.getElementById("status");
const posterEl = document.getElementById("poster");

form.addEventListener("submit", (event) => {
  event.preventDefault();
  const v = vibe.value.trim();
  if (window.matchMedia("(max-width: 760px)").matches) {
    posterEl.scrollIntoView({ behavior: "smooth", block: "start" });
  }
  runJob({
    url: "/api/posters",
    body: { vibe: v },
    busy: "Gemini is writing the Band and painting two pictures. This takes up to a minute.",
    failed: "Generate failed.",
    label: "Generating…",
  });
});

// job is the request to Gemini that is running, if any.
let job = null;

// runJob sends one paid request to Gemini and shows the Poster it returns.
// While it runs the disc spins, the rail is locked and the status box
// offers Cancel. A failure offers Retry with the same request. After a
// cancelled regenerate, it shows what the server has saved, in case the
// cancel came too late.
async function runJob(spec) {
  const { url, body, busy, failed, label, unchanged } = spec;
  const controller = new AbortController();
  job = { controller };
  if (label) button.textContent = label;
  setBusy(true, busy);
  try {
    const resp = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
      signal: controller.signal,
    });
    const p = await readBody(resp);
    await showPoster(p);
    setStatus("");
  } catch (err) {
    // An abort can also surface as a failed body read, so ask the signal.
    if (controller.signal.aborted) {
      await cancelled(Boolean(unchanged));
    } else {
      showError(failed, err, unchanged ? "The Poster is unchanged." : "", () => runJob(spec));
    }
  } finally {
    job = null;
    setBusy(false);
  }
}

// cancelJob stops the running request. The browser closes the connection,
// and the server stops calling Gemini.
function cancelJob() {
  if (job) job.controller.abort();
}

const CHARGE_NOTE = "Gemini may still charge for a call it had already started.";

async function cancelled(regenerate) {
  if (!regenerate || !view.p) {
    setStatus(`Cancelled. ${CHARGE_NOTE}`, "note");
    return;
  }
  // The server may have saved the new part just before the cancel.
  try {
    const saved = await readBody(await fetch(`/api/posters/${encodeURIComponent(view.p.id)}`));
    if (!samePoster(saved, view.p)) {
      await showPoster(saved);
      setStatus(`The cancel came too late: the new part is already saved. Back to previous Poster puts the old one back. ${CHARGE_NOTE}`, "note");
      return;
    }
  } catch {
    // Keep what is on screen; the cancel message below still holds.
  }
  setStatus(`Cancelled. The Poster is unchanged. ${CHARGE_NOTE}`, "note");
}

function samePoster(a, b) {
  return JSON.stringify(a) === JSON.stringify(b);
}

document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && job) cancelJob();
});

// Example Vibes fill the Vibe box, for a first try.
for (const example of document.querySelectorAll(".vibe-examples .example")) {
  example.addEventListener("click", () => {
    vibe.value = example.textContent;
    vibe.dispatchEvent(new Event("input", { bubbles: true }));
    vibe.focus();
  });
}

// Shortcuts for a shown Poster: W, C and P make one part again, D
// downloads. They do nothing while the user types in a field, with a
// modifier key held, or while the controls are locked.
const SHORTCUTS = {
  w: "regenerate-words",
  c: "regenerate-cover",
  p: "regenerate-photo",
  d: "download",
};

document.addEventListener("keydown", (event) => {
  if (event.repeat || event.ctrlKey || event.metaKey || event.altKey) return;
  const t = event.target;
  if (t instanceof Element && t.closest("input, textarea, select, [contenteditable]")) return;
  const id = SHORTCUTS[event.key.toLowerCase()];
  const b = id && document.getElementById(id);
  if (!b || b.disabled || document.getElementById("result").hidden) return;
  event.preventDefault();
  b.click();
});

// The status box. setStatus shows text in it: kind is "busy" for progress,
// "error" for a failure, "note" for a result to read, or empty to clear it.
// opts.retry adds a Retry button and opts.command a command to copy.
const statusActions = {
  cancel: document.getElementById("status-cancel"),
  retry: document.getElementById("status-retry"),
  copy: document.getElementById("status-copy"),
  dismiss: document.getElementById("status-dismiss"),
};
let retryAction = null;
let copyText = "";

function setStatus(text, kind = "", opts = {}) {
  const command = opts.command || "";
  const nodes = [text];
  if (command) {
    // Each word stays whole, so a narrow box breaks the command only at
    // spaces, never at the hyphen in "application-default".
    const code = document.createElement("code");
    command.split(" ").forEach((word, i) => {
      const span = document.createElement("span");
      span.textContent = word;
      if (i) code.append(" ");
      code.append(span);
    });
    nodes.push(" ", code);
  }
  status.replaceChildren(...nodes);
  statusBox.hidden = !text;
  if (kind) statusBox.dataset.kind = kind;
  else delete statusBox.dataset.kind;

  retryAction = opts.retry || null;
  copyText = command;
  statusActions.cancel.hidden = !(kind === "busy" && opts.cancel);
  statusActions.retry.hidden = !retryAction;
  statusActions.copy.hidden = !command;
  statusActions.copy.textContent = "Copy command";
  statusActions.dismiss.hidden = kind === "busy" || !text;
  setClock(kind === "busy" && opts.cancel);
}

// The elapsed time of a running request, next to Cancel. It is
// aria-hidden: the status text already says what runs, and a reader does
// not need a new number each second.
const elapsed = document.getElementById("status-elapsed");
let clock = null;

function setClock(on) {
  if (!on) {
    clearInterval(clock);
    clock = null;
    elapsed.hidden = true;
    return;
  }
  if (clock) return;
  const start = Date.now();
  const tick = () => {
    const s = Math.floor((Date.now() - start) / 1000);
    elapsed.textContent = `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
  };
  tick();
  elapsed.hidden = false;
  clock = setInterval(tick, 1000);
}

// showError shows "failed" plus the reason in err, with what stays the
// same (kept) and a Retry button for retry. A reason that ends with a
// command to run shows the command on its own, ready to copy.
function showError(failed, err, kept, retry) {
  let reason = failText(err);
  const command = err && err.command;
  let text = [failed, reason, kept].filter(Boolean).join(" ");
  if (command && reason.endsWith(command)) {
    reason = reason.slice(0, -command.length).trimEnd();
    text = [failed, kept, reason].filter(Boolean).join(" ");
  }
  setStatus(text, "error", { retry, command });
  // On a short window the error can sit below the rail's fold.
  statusBox.scrollIntoView({ block: "nearest" });
  (retry ? statusActions.retry : statusActions.dismiss).focus({ preventScroll: true });
}

statusActions.cancel.addEventListener("click", cancelJob);
statusActions.retry.addEventListener("click", () => retryAction && retryAction());
statusActions.dismiss.addEventListener("click", () => setStatus(""));
statusActions.copy.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(copyText);
    statusActions.copy.textContent = "Copied";
  } catch {
    const code = status.querySelector("code");
    if (code) window.getSelection().selectAllChildren(code);
    statusActions.copy.textContent = "Selected: copy it with your keyboard";
  }
});

// readBody returns the JSON body of resp, or throws an Error with the
// server's message (and err.command, a command that fixes it, if the
// server sent one). A body that is not JSON (a proxy page) gives a plain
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
    const err = new Error((body && body.error) || `The server answered ${resp.status}.`);
    if (body && body.command) err.command = body.command;
    throw err;
  }
  return body;
}

// failText turns an Error into one or more full sentences for the status box.
function failText(err) {
  if (err instanceof TypeError) {
    return "The app server did not answer. Check that it is still running.";
  }
  const text = String((err && err.message) || "Something went wrong.").trim();
  if (err && err.command && text.endsWith(err.command)) return text;
  return /[.!?]$/.test(text) ? text : `${text}.`;
}

// lockControls disables every control in the rail, except the status box's
// own buttons (Cancel must work while busy). It only locks while the app
// works, so a locked button shows the progress cursor (style.css).
function lockControls(locked) {
  for (const b of document.querySelectorAll(".rail button:not(.status-action)")) b.disabled = locked;
  vibe.readOnly = locked;
  if (locked) document.body.dataset.working = "";
  else delete document.body.dataset.working;
}

// setBusy spins the Platinum Disc and disables every control while the
// server works, so only one request runs at a time.
function setBusy(busy, text) {
  lockControls(busy);
  if (busy) {
    posterEl.dataset.busy = "";
    setStatus(text, "busy", { cancel: true });
  } else {
    delete posterEl.dataset.busy;
    setRank();
  }
}

// setRank picks the primary action. With no Poster, Generate is primary.
// Once a Poster is shown, Download PNG is primary and Generate becomes the
// quiet "New Poster", so a stray click does not spend money by accident.
function setRank() {
  const shown = Boolean(view.p);
  button.classList.toggle("primary", !shown);
  download.classList.toggle("primary", shown);
  button.textContent = shown ? "New Poster" : "Generate";
}

// showPoster decodes p's images and shows it. The Poster it replaces is
// kept for Undo.
async function showPoster(p) {
  const [photo, cover] = await Promise.all([
    loadImage(p.bandPhoto),
    loadImage(p.albumCover),
    Poster.fontsReady(),
  ]);
  present({ p, photo, cover });
}

// present puts v on screen and keeps the Poster it replaces as previous.
function present(v) {
  if (view.p) previous = view;
  view = v;
  paint();
  posterEl.dataset.state = "shown";
  undoButton.hidden = !previous;
  setRank();
  document.dispatchEvent(new CustomEvent("poster", { detail: v.p }));
}

// view is the Poster on screen, with its decoded images. previous is the
// Poster shown before the last replace.
let view = { p: null, photo: null, cover: null };
let previous = null;

// Undo: Back to previous Poster. A Poster from an earlier Generate is still
// saved under its own ID, so it only comes back on screen. After a
// regenerate both share one ID, so the server gets the old one back first;
// otherwise the next regenerate or Download would use the new one. Pressing
// it again goes forward to the Poster it replaced.
undoButton.addEventListener("click", async () => {
  if (!previous) return;
  const back = previous;
  if (back.p.id === view.p.id) {
    lockControls(true);
    setStatus("Putting the previous Poster back…", "busy");
    try {
      const resp = await fetch(`/api/posters/${encodeURIComponent(back.p.id)}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(back.p),
      });
      await readBody(resp);
    } catch (err) {
      lockControls(false);
      setRank();
      showError("The previous Poster did not come back.", err, "The Poster is unchanged.", () => undoButton.click());
      return;
    }
    lockControls(false);
  }
  present(back);
  setStatus("");
});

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

  // The disc's place comes from Poster.DISC, as in the PNG.
  const { cx, cy, r } = Poster.DISC;
  const u = (n) => `calc(${n} * var(--u))`;
  disc.style.left = u(cx - r);
  disc.style.top = u(cy - r);
  disc.style.width = disc.style.height = u(2 * r);
  disc.width = disc.height = Math.round(2 * r * scale);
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
