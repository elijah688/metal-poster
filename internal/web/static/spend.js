// Today's estimated spend: shows GET /api/spend in #spend. It refreshes on
// load and whenever a request ends. Each request changes #status when it
// starts and ends, also when it fails, and a failed request can still cost
// money.
"use strict";

(() => {
  const el = document.getElementById("spend");
  const status = document.getElementById("status");
  if (!el) return;

  async function refresh() {
    try {
      const resp = await fetch("/api/spend");
      const body = await resp.json();
      if (!resp.ok) throw new Error(body.error || `The server answered ${resp.status}.`);
      el.textContent = `Today: ~$${body.spent.toFixed(2)} of $${body.limit.toFixed(2)}`;
      el.classList.toggle("spend-limit", body.spent >= body.limit);
    } catch {
      el.textContent = "Today's spend is unknown.";
    }
  }

  refresh();
  if (status) new MutationObserver(refresh).observe(status, { childList: true, characterData: true, subtree: true });
})();
