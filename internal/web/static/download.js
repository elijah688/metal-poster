// Download PNG: renders the shown Poster at 2400×3600 on a canvas, downloads
// the file and sends a copy to the server, which saves it in the Poster's
// folder. app.js fires a "poster" event with the Poster each time it shows one.
"use strict";

(() => {
  const WIDTH = 2400;
  const HEIGHT = 3600;

  const button = document.getElementById("download");
  let current = null;

  document.addEventListener("poster", (event) => {
    current = event.detail;
    button.hidden = false;
  });

  button.addEventListener("click", async () => {
    if (!current) return;
    const p = current;
    button.disabled = true;
    setStatus("Rendering the PNG…", "busy");
    try {
      const blob = await renderPNG(p);
      save(blob, `${fileName(p.band)}-${p.id}.png`);
      const resp = await fetch(`/api/posters/${encodeURIComponent(p.id)}/png`, {
        method: "POST",
        headers: { "Content-Type": "image/png" },
        body: blob,
      });
      if (!resp.ok) {
        const body = await resp.json().catch(() => ({}));
        throw new Error(body.error || `The server answered ${resp.status}.`);
      }
      setStatus("Downloaded. A copy is saved in the Poster's folder.");
    } catch (err) {
      setStatus(`The PNG was not saved: ${err.message}`, "error");
    } finally {
      button.disabled = false;
    }
  });

  async function renderPNG(p) {
    const [photo, cover] = await Promise.all([
      loadImage(p.bandPhoto),
      loadImage(p.albumCover),
      Poster.fontsReady(),
    ]);
    const canvas = document.createElement("canvas");
    canvas.width = WIDTH;
    canvas.height = HEIGHT;
    drawPoster(canvas.getContext("2d"), p, photo, cover);
    return new Promise((resolve, reject) =>
      canvas.toBlob(
        (b) => (b ? resolve(b) : reject(new Error("The canvas gave no PNG."))),
        "image/png",
      ),
    );
  }

  // drawPoster draws the Poster at 2400×3600 with the same design as the
  // page (poster.js). The disc is drawn on its own canvas first, so its
  // spindle hole cuts through to the photo, as on the page.
  function drawPoster(ctx, p, photo, cover) {
    Poster.drawArt(ctx, photo);
    const side = Poster.DISC.r * 2;
    const disc = document.createElement("canvas");
    disc.width = disc.height = side;
    Poster.drawDisc(disc.getContext("2d"), cover, p.album.tracklist);
    ctx.drawImage(disc, Poster.DISC.cx - Poster.DISC.r, Poster.DISC.cy - Poster.DISC.r);
    Poster.drawWords(ctx, Poster.layoutPoster(p));
  }

  function loadImage(img) {
    return new Promise((resolve, reject) => {
      const el = new Image();
      el.onload = () => resolve(el);
      el.onerror = () => reject(new Error("An image did not load."));
      el.src = `data:${img.mimeType};base64,${img.data}`;
    });
  }

  function save(blob, name) {
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = name;
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function fileName(s) {
    return s.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") || "poster";
  }
})();
