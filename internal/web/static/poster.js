// The Poster design, shared by the page and the PNG export. All sizes are in
// Poster units: the Poster is 2400 × 3600 units, the size of the PNG. The
// page scales units to the screen (style.css: --u), and the canvas draws
// them 1:1, so both show the same design.
//
// layoutPoster places the words. drawArt paints the Band Photo, scrims,
// grain and the Platinum Disc's shadow. drawDisc paints the Platinum Disc
// with the Album Cover as its label. drawWords sets the words on a canvas.
"use strict";

const Poster = (() => {
  const W = 2400;
  const H = 3600;
  const MARGIN = 150;
  const INNER = W - 2 * MARGIN;

  const INK = "#ece6da"; // bone
  const RUST = "#d8643f"; // lighter than the UI rust, for contrast on the scrim
  const GROUND = "#0b0d10";

  // The Platinum Disc sits in the lower right corner, on the type's right
  // margin, with its foot just above the rule. The Band Photo prompt puts
  // the band in the lower two thirds, so the faces land in the middle of
  // the Poster; down here the disc covers only legs and floor.
  const DISC_R = 400;
  const DISC = { cx: W - MARGIN - DISC_R, cy: 2800 - DISC_R, r: DISC_R, label: 0.36, hole: 12 };
  // The Album title stops this far left of the disc.
  const DISC_GAP = 80;

  const FONTS = {
    band: (s) => `900 ${s}px "Big Shoulders Display"`,
    album: (s) => `800 ${s}px "Big Shoulders Display"`,
    num: (s) => `700 ${s}px "Archivo Narrow"`,
    track: (s) => `500 ${s}px "Archivo Narrow"`,
    length: (s) => `400 ${s}px "Archivo Narrow"`,
  };

  // A one-line Band name may grow to max; a name that still does not fill
  // the width is centred, so the name owns the top of the Poster.
  const BAND = { top: 140, max: 680, twoLineMax: 560, twoLineBelow: 460, leading: 0.86 };
  const ALBUM = { top: 2660, max: 150 };
  const RULE = { y: 2830, height: 4 };
  // The Tracklist runs from top down to the bottom margin: the rows spread
  // to fill it, up to maxRow apart.
  const TRACKS = { top: 2880, bottom: H - MARGIN, maxRow: 128, size: 64, gutter: 120, numW: 96 };

  // fontsReady loads every face the Poster uses, so canvas text and
  // measurements use the real fonts. document.fonts.ready alone does not
  // fetch a face the page has not shown yet.
  function fontsReady() {
    const sample = "AZaz0:9";
    return Promise.all(
      Object.values(FONTS).map((f) => document.fonts.load(f(40), sample)),
    ).catch(() => {});
  }

  let measureCtx = null;
  function measure(font, text) {
    if (!measureCtx) measureCtx = document.createElement("canvas").getContext("2d");
    measureCtx.font = font;
    return measureCtx.measureText(text);
  }

  // fit returns the largest size up to max at which text fits in width.
  function fit(fontOf, text, width, max) {
    const w = measure(fontOf(max), text).width;
    if (w <= width) return max;
    return Math.floor(((max * width) / w) * 2) / 2;
  }

  // baseline returns the distance from a line box's top to the baseline, as
  // the browser places it for line-height: 1. drawWords uses it so canvas
  // text sits where the page's text sits.
  function baseline(font, size) {
    const m = measure(font, "H");
    const asc = m.fontBoundingBoxAscent;
    const desc = m.fontBoundingBoxDescent;
    return (size - (asc + desc)) / 2 + asc;
  }

  // layoutPoster returns where each word goes. Both the page and the canvas
  // use it.
  function layoutPoster(p) {
    const band = p.band.toLocaleUpperCase();
    let lines = [band];
    let size = fit(FONTS.band, band, INNER, BAND.max);

    // A long name breaks onto two lines when that sets it much larger.
    const words = band.split(/\s+/);
    if (words.length > 1 && size < BAND.twoLineBelow) {
      let best = null;
      for (let i = 1; i < words.length; i++) {
        const two = [words.slice(0, i).join(" "), words.slice(i).join(" ")];
        const s = Math.min(...two.map((l) => fit(FONTS.band, l, INNER, BAND.twoLineMax)));
        if (!best || s > best.size) best = { lines: two, size: s };
      }
      if (best.size > size * 1.15) ({ lines, size } = best);
    }

    const bandLines = lines.map((text, i) => ({
      text,
      x: MARGIN + Math.max(0, (INNER - measure(FONTS.band(size), text).width) / 2),
      y: BAND.top + i * size * BAND.leading,
      size,
    }));

    // The Album title shares its row with the disc, so it fits in the room
    // left of it.
    const albumText = p.album.title.toLocaleUpperCase();
    const albumW = DISC.cx - DISC.r - DISC_GAP - MARGIN;
    const album = {
      text: albumText,
      x: MARGIN,
      y: ALBUM.top,
      size: fit(FONTS.album, albumText, albumW, ALBUM.max),
    };

    const list = p.album.tracklist;
    const perCol = Math.ceil(list.length / 2);
    const colW = (INNER - TRACKS.gutter) / 2;
    const rowH = perCol > 1
      ? Math.min(TRACKS.maxRow, (TRACKS.bottom - TRACKS.top - TRACKS.size) / (perCol - 1))
      : 0;
    const tracks = list.map((t, i) => {
      const col = Math.floor(i / perCol);
      const row = i % perCol;
      const x = MARGIN + col * (colW + TRACKS.gutter);
      const y = TRACKS.top + row * rowH;
      const lenW = measure(FONTS.length(TRACKS.size), t.length).width;
      const titleW = colW - TRACKS.numW - lenW - 40;
      return {
        num: String(i + 1).padStart(2, "0"),
        title: t.title,
        length: t.length,
        x,
        y,
        width: colW,
        size: TRACKS.size,
        titleX: x + TRACKS.numW,
        titleSize: fit(FONTS.track, t.title, titleW, TRACKS.size),
      };
    });

    return { band: bandLines, album, rule: { ...RULE, x: MARGIN, width: INNER }, tracks };
  }

  // drawWords sets the words of layout l on a canvas in Poster units.
  function drawWords(ctx, l) {
    ctx.save();
    ctx.textBaseline = "alphabetic";
    ctx.fillStyle = INK;
    const text = (font, s, str, x, y, align = "left") => {
      ctx.font = font;
      ctx.textAlign = align;
      ctx.fillText(str, x, y + baseline(font, s));
    };
    for (const b of l.band) text(FONTS.band(b.size), b.size, b.text, b.x, b.y);
    text(FONTS.album(l.album.size), l.album.size, l.album.text, l.album.x, l.album.y);

    ctx.globalAlpha = 0.45;
    ctx.fillRect(l.rule.x, l.rule.y, l.rule.width, l.rule.height);
    ctx.globalAlpha = 1;

    for (const t of l.tracks) {
      ctx.fillStyle = RUST;
      text(FONTS.num(t.size), t.size, t.num, t.x, t.y);
      ctx.fillStyle = INK;
      text(FONTS.track(t.titleSize), t.titleSize, t.title, t.titleX, t.y + (t.size - t.titleSize) / 2);
      ctx.globalAlpha = 0.8;
      text(FONTS.length(t.size), t.size, t.length, t.x + t.width, t.y, "right");
      ctx.globalAlpha = 1;
    }
    ctx.restore();
  }

  // drawCover draws img to fill the box, cropped like CSS object-fit: cover.
  function drawCover(ctx, img, x, y, w, h) {
    const iw = img.naturalWidth || img.width;
    const ih = img.naturalHeight || img.height;
    const scale = Math.max(w / iw, h / ih);
    const sw = w / scale;
    const sh = h / scale;
    ctx.drawImage(img, (iw - sw) / 2, (ih - sh) / 2, sw, sh, x, y, w, h);
  }

  // grain is one fixed noise tile, the same on every Poster.
  let grainTile = null;
  function grain() {
    if (grainTile) return grainTile;
    const n = 256;
    grainTile = document.createElement("canvas");
    grainTile.width = grainTile.height = n;
    const g = grainTile.getContext("2d");
    const data = g.createImageData(n, n);
    let seed = 0x6d65746c;
    const rand = () => {
      seed = (seed + 0x6d2b79f5) | 0;
      let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
    for (let i = 0; i < data.data.length; i += 4) {
      const v = 128 + (rand() - 0.5) * 220;
      data.data[i] = data.data[i + 1] = data.data[i + 2] = v;
      data.data[i + 3] = 255;
    }
    g.putImageData(data, 0, 0);
    return grainTile;
  }

  // drawArt paints everything behind the words and the disc: the Band Photo
  // crushed to a cold mono print, the scrims that keep the words readable,
  // the grain, and the disc's shadow. photo may be null (empty Poster).
  function drawArt(ctx, photo) {
    ctx.save();
    ctx.fillStyle = GROUND;
    ctx.fillRect(0, 0, W, H);
    if (photo) {
      drawCover(ctx, photo, 0, 0, W, H);
      // Overlaying the photo on itself crushes it like a cheap print.
      ctx.globalCompositeOperation = "overlay";
      drawCover(ctx, photo, 0, 0, W, H);
      ctx.globalCompositeOperation = "saturation";
      ctx.fillStyle = "#808080";
      ctx.fillRect(0, 0, W, H);
      ctx.globalCompositeOperation = "multiply";
      ctx.fillStyle = "#8c97a3";
      ctx.fillRect(0, 0, W, H);
      ctx.globalCompositeOperation = "source-over";
    }

    const top = ctx.createLinearGradient(0, 0, 0, 1350);
    top.addColorStop(0, "rgba(11,13,16,0.94)");
    top.addColorStop(0.55, "rgba(11,13,16,0.6)");
    top.addColorStop(1, "rgba(11,13,16,0)");
    ctx.fillStyle = top;
    ctx.fillRect(0, 0, W, 1350);

    const bottom = ctx.createLinearGradient(0, 2250, 0, H);
    bottom.addColorStop(0, "rgba(11,13,16,0)");
    bottom.addColorStop(0.3, "rgba(11,13,16,0.82)");
    bottom.addColorStop(1, "rgba(11,13,16,0.97)");
    ctx.fillStyle = bottom;
    ctx.fillRect(0, 2250, W, H - 2250);

    const vignette = ctx.createRadialGradient(W / 2, H / 2, W * 0.45, W / 2, H / 2, H * 0.72);
    vignette.addColorStop(0, "rgba(0,0,0,0)");
    vignette.addColorStop(1, "rgba(0,0,0,0.55)");
    ctx.fillStyle = vignette;
    ctx.fillRect(0, 0, W, H);

    const pattern = ctx.createPattern(grain(), "repeat");
    pattern.setTransform(new DOMMatrix().scale(3));
    ctx.globalCompositeOperation = "overlay";
    ctx.globalAlpha = 0.34;
    ctx.fillStyle = pattern;
    ctx.fillRect(0, 0, W, H);
    ctx.globalAlpha = 1;
    ctx.globalCompositeOperation = "source-over";

    const { cx, cy, r } = DISC;
    const shadow = ctx.createRadialGradient(cx, cy + 50, r * 0.8, cx, cy + 50, r * 1.16);
    shadow.addColorStop(0, "rgba(0,0,0,0.75)");
    shadow.addColorStop(1, "rgba(0,0,0,0)");
    ctx.fillStyle = shadow;
    ctx.fillRect(cx - r * 1.3, cy - r * 1.3, r * 2.6, r * 2.8);
    ctx.restore();
  }

  // drawDisc paints the Platinum Disc into a square of side 2r units, with
  // its centre at (r, r). The grooves follow the Tracklist: each song gets
  // a band as wide as its share of the Album's running time. cover may be
  // null (empty Poster).
  function drawDisc(ctx, cover, tracklist) {
    const r = DISC.r;
    ctx.save();
    ctx.translate(r, r);

    ctx.beginPath();
    ctx.arc(0, 0, r, 0, Math.PI * 2);
    const sheen = ctx.createConicGradient(-Math.PI / 5, 0, 0);
    const stops = [
      "#8b9198", "#eef1f4", "#9ba1a8", "#5d636a", "#c5cad0", "#f6f8fa",
      "#8a9097", "#e2e6ea", "#5a6067", "#a8aeb4", "#edf0f3", "#7c8289",
    ];
    stops.forEach((c, i) => sheen.addColorStop(i / stops.length, c));
    sheen.addColorStop(1, stops[0]);
    ctx.fillStyle = sheen;
    ctx.fill();

    // Grooves: fine rings over the playing area.
    const outer = r * 0.965;
    const inner = r * (DISC.label + 0.05);
    ctx.lineWidth = 1.6;
    for (let rad = outer; rad > inner; rad -= 6) {
      ctx.strokeStyle = (Math.round(rad / 6) % 3 === 0) ? "rgba(255,255,255,0.10)" : "rgba(20,24,28,0.10)";
      ctx.beginPath();
      ctx.arc(0, 0, rad, 0, Math.PI * 2);
      ctx.stroke();
    }

    // Gaps between songs, read from the Tracklist.
    const secs = (tracklist || []).map((t) => {
      const [m, s] = String(t.length).split(":").map(Number);
      return (m || 0) * 60 + (s || 0);
    });
    const total = secs.reduce((a, b) => a + b, 0);
    if (total > 0) {
      let rad = outer;
      for (let i = 0; i < secs.length - 1; i++) {
        rad -= ((outer - inner) * secs[i]) / total;
        ctx.lineWidth = 5;
        ctx.strokeStyle = "rgba(15,18,22,0.5)";
        ctx.beginPath();
        ctx.arc(0, 0, rad, 0, Math.PI * 2);
        ctx.stroke();
        ctx.lineWidth = 2;
        ctx.strokeStyle = "rgba(255,255,255,0.5)";
        ctx.beginPath();
        ctx.arc(0, 0, rad + 4, 0, Math.PI * 2);
        ctx.stroke();
      }
    }

    // Rim.
    ctx.lineWidth = 6;
    ctx.strokeStyle = "rgba(255,255,255,0.55)";
    ctx.beginPath();
    ctx.arc(0, 0, r - 3, 0, Math.PI * 2);
    ctx.stroke();
    ctx.lineWidth = 3;
    ctx.strokeStyle = "rgba(0,0,0,0.35)";
    ctx.beginPath();
    ctx.arc(0, 0, r - 10, 0, Math.PI * 2);
    ctx.stroke();

    // Label: the Album Cover.
    const lr = r * DISC.label;
    ctx.save();
    ctx.beginPath();
    ctx.arc(0, 0, lr, 0, Math.PI * 2);
    ctx.clip();
    ctx.fillStyle = "#16191d";
    ctx.fillRect(-lr, -lr, lr * 2, lr * 2);
    if (cover) drawCover(ctx, cover, -lr, -lr, lr * 2, lr * 2);
    ctx.restore();
    ctx.lineWidth = 5;
    ctx.strokeStyle = "rgba(0,0,0,0.5)";
    ctx.beginPath();
    ctx.arc(0, 0, lr, 0, Math.PI * 2);
    ctx.stroke();

    // The same print grain as the photo, so the disc is not spotless.
    ctx.save();
    ctx.beginPath();
    ctx.arc(0, 0, r, 0, Math.PI * 2);
    ctx.clip();
    const pattern = ctx.createPattern(grain(), "repeat");
    pattern.setTransform(new DOMMatrix().scale(3));
    ctx.globalCompositeOperation = "overlay";
    ctx.globalAlpha = 0.28;
    ctx.fillStyle = pattern;
    ctx.fillRect(-r, -r, 2 * r, 2 * r);
    ctx.restore();

    // Spindle hole: cut through, so the photo shows.
    ctx.globalCompositeOperation = "destination-out";
    ctx.beginPath();
    ctx.arc(0, 0, DISC.hole, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
  }

  return { W, H, DISC, FONTS, fontsReady, layoutPoster, drawWords, drawArt, drawDisc, drawCover };
})();
