// The side navigation and the "current page" mark in it.
const frame = document.querySelector("[data-frame]");
const toggle = document.querySelector("[data-nav-toggle]");

if (frame && toggle) {
  const narrow = window.matchMedia("(max-width: 60rem)");
  const key = "tidepane-nav";
  const stored = () => {
    try { return localStorage.getItem(key); } catch { return null; }
  };
  const isOpen = () => (frame.dataset.nav ? frame.dataset.nav === "open" : !narrow.matches);
  const sync = () => toggle.setAttribute("aria-expanded", String(isOpen()));
  const restore = () => {
    if (!narrow.matches && stored() === "closed") frame.dataset.nav = "closed";
    else delete frame.dataset.nav;
    sync();
  };
  const set = (open) => {
    frame.dataset.nav = open ? "open" : "closed";
    if (!narrow.matches) {
      try { localStorage.setItem(key, frame.dataset.nav); } catch { /* storage is off */ }
    }
    sync();
  };

  toggle.addEventListener("click", () => set(!isOpen()));
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && narrow.matches && isOpen()) {
      set(false);
      toggle.focus();
    }
  });
  narrow.addEventListener("change", restore);
  restore();
}

const here = location.pathname + (new URLSearchParams(location.search).has("q") ? "" : location.search);
for (const link of document.querySelectorAll("a[data-nav-link]")) {
  if (link.getAttribute("href") === here) link.setAttribute("aria-current", "page");
}
