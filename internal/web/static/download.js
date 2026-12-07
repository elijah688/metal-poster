// Download PNG: renders the shown Poster at 2400×3600 on a canvas, downloads
// the file and sends a copy to the server, which saves it in the Poster's
// folder. app.js fires a "poster" event with the Poster each time it shows one.
"use strict";

(() => {
  const WIDTH = 2400;
  const HEIGHT = 3600;

  const button = document.getElementById("download");
  const status = document.getElementById("status");
  let current = null;

  document.addEventListener("poster", (event) => {
    current = event.detail;
    button.hidden = false;
  });

  button.addEventListener("click", async () => {
    if (!current) return;
    const p = current;
    button.disabled = true;
    status.textContent = "Rendering the PNG…";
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
      status.textContent = "";
    } catch (err) {
      status.textContent = `The PNG was not saved: ${err.message}`;
    } finally {
      button.disabled = false;
    }
  });

  async function renderPNG(p) {
    const canvas = document.createElement("canvas");
    canvas.width = WIDTH;
    canvas.height = HEIGHT;
    const ctx = canvas.getContext("2d");
    const [photo, cover] = await Promise.all([
      loadImage(p.bandPhoto),
      loadImage(p.albumCover),
    ]);
    await document.fonts.ready;
    drawPoster(ctx, p, photo, cover);
    return new Promise((resolve, reject) =>
      canvas.toBlob(
        (b) => (b ? resolve(b) : reject(new Error("The canvas gave no PNG."))),
        "image/png",
      ),
    );
  }

  // drawPoster lays out the Poster. It follows the basic layout of the page;
  // the Poster design (#6) replaces it.
  function drawPoster(ctx, p, photo, cover) {
    ctx.fillStyle = "#111";
    ctx.fillRect(0, 0, WIDTH, HEIGHT);
    drawCover(ctx, photo, 0, 0, WIDTH, HEIGHT);

    ctx.fillStyle = "#eee";
    ctx.textAlign = "center";
    ctx.textBaseline = "top";
    ctx.font = "bold 200px system-ui, sans-serif";
    ctx.fillText(p.band, WIDTH / 2, 160, WIDTH - 240);

    const r = WIDTH * 0.2;
    const cx = WIDTH / 2;
    const cy = 1250;
    ctx.save();
    ctx.beginPath();
    ctx.arc(cx, cy, r, 0, Math.PI * 2);
    ctx.clip();
    drawCover(ctx, cover, cx - r, cy - r, r * 2, r * 2);
    ctx.restore();

    ctx.font = "bold 120px system-ui, sans-serif";
    ctx.fillText(p.album.title, WIDTH / 2, cy + r + 120, WIDTH - 240);

    ctx.textAlign = "left";
    ctx.font = "72px system-ui, sans-serif";
    const left = 600;
    let y = cy + r + 340;
    p.album.tracklist.forEach((t, i) => {
      ctx.fillText(`${i + 1}. ${t.title} ${t.length}`, left, y, WIDTH - left - 120);
      y += 100;
    });
  }

  // drawCover draws img to fill the box, cropped like CSS object-fit: cover.
  function drawCover(ctx, img, x, y, w, h) {
    const scale = Math.max(w / img.width, h / img.height);
    const sw = w / scale;
    const sh = h / scale;
    ctx.drawImage(img, (img.width - sw) / 2, (img.height - sh) / 2, sw, sh, x, y, w, h);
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
