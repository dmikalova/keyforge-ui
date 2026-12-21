// The search examples of searchdoc: the sort button of a table, and the
// first-visit dialog (#intro).

// The sort button of a table sorts the rows A to Z, and back to the order
// of the file. The Help dialog loads the text after the page, so the
// handler is on the document.
document.addEventListener("click", (e) => {
  const btn = e.target.closest?.(".syntax-sort");
  const body = btn?.closest("table")?.tBodies[0];
  if (!body) return;
  const mode = btn.dataset.mode === "alpha" ? "natural" : "alpha";
  const rows = [...body.rows].sort((a, b) =>
    mode === "alpha"
      ? a.dataset.name.localeCompare(b.dataset.name)
      : Number(a.dataset.o) - Number(b.dataset.o),
  );
  body.append(...rows);
  btn.dataset.mode = mode;
  btn.querySelector(".mk-facet-mode").dataset.mode = mode;
  btn.title =
    mode === "alpha"
      ? "Sorted A to Z. Click to sort in the default order"
      : "Sorted in the default order. Click to sort A to Z";
});

// The first visit shows the intro section (#intro). The browser keeps the
// choice in localStorage: "seen" after the first time, or "always" after a
// click on "Show on each visit", which shows it on each visit. The HTML has
// the dialog open, so it paints with the page, and the inline script after
// it closes it for "seen" and for a linked dialog. For a signed-in reader
// the account keeps the choice too, so it follows the reader to each
// browser: the page waits for the account settings (mklv:account) before
// it decides, and closes the dialog if the account says "seen". The button
// names the setting (data-intro-always) and the storage key
// (data-intro-key).
(() => {
  // The names come from a button: the page or the Help text has one.
  const names = () => document.querySelector("[data-intro-always]")?.dataset ?? {};
  const get = () => {
    const KEY = names().introKey;
    if (!KEY) return null;
    try {
      return localStorage.getItem(KEY);
    } catch {
      return null;
    }
  };
  const set = (v) => {
    const KEY = names().introKey;
    if (!KEY) return;
    try {
      localStorage.setItem(KEY, v);
    } catch {
      // A browser without storage shows the examples on each visit.
    }
  };
  const save = (v) => {
    set(v);
    const SETTING = names().introAlways;
    if (SETTING) globalThis.mklvAccount?.save(SETTING, v);
  };
  const sync = () => {
    for (const b of document.querySelectorAll("[data-intro-always]")) {
      b.setAttribute("aria-pressed", String(get() === "always"));
    }
  };

  document.addEventListener("click", (e) => {
    if (!e.target.closest?.("[data-intro-always]")) return;
    save(get() === "always" ? "seen" : "always");
    sync();
  });
  // The Help dialog loads its text when it opens, with the button in it.
  document.addEventListener("mklv:open", () => setTimeout(sync, 300));

  const intro = document.getElementById("intro");
  const linked = new URLSearchParams(location.search).has("dialog");
  let decided = false;
  const decide = () => {
    if (decided) return;
    decided = true;
    const v = get();
    if (intro && !linked && (v === null || v === "always")) {
      if (v === null) save("seen");
      // The HTML has it open, so it painted with the page. It is closed
      // only for an account "always" after a "seen" in this browser, or
      // because the reader closed it: open it again only for "always".
      if (!intro.open && v === "always") {
        const show = () => globalThis.mklvUI?.open("intro");
        if (globalThis.mklvUI) show();
        else addEventListener("load", show, { once: true });
      }
    } else if (intro?.open && !linked) {
      // The account says "seen" after the page painted it.
      intro.close();
    }
    sync();
  };

  const settled = (settings) => {
    const SETTING = names().introAlways;
    if (!SETTING) return;
    const v = settings?.[SETTING];
    // The account wins; a first sign-in gives the account the choice of
    // this browser.
    if (v) set(v);
    else if (get()) globalThis.mklvAccount?.save(SETTING, get());
    decide();
    sync();
  };
  document.addEventListener("mklv:account", (e) => settled(e.detail?.settings));
  if (globalThis.mklvAccount?.settings) settled(globalThis.mklvAccount.settings);
  // Without an answer of the account, the page decides by the browser.
  setTimeout(decide, 1500);
  sync();
})();
