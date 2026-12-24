// Long strip or one page at a time, with a page indicator and arrow keys.
const reader = document.querySelector("[data-reader]");

if (reader) {
  const KEY = "quirefold-reading-mode";
  const pages = [...reader.querySelectorAll("[data-page]")];
  const indicator = reader.querySelector("[data-page-indicator]");
  const prev = reader.querySelector("[data-page-prev]");
  const next = reader.querySelector("[data-page-next]");
  const toggle = document.querySelector("[data-reading-mode]");
  let index = 0;
  let single = false;

  const label = () => {
    if (indicator) indicator.textContent = `Page ${index + 1} of ${pages.length}`;
  };
  const show = () => {
    pages.forEach((page, i) => { page.hidden = single && i !== index; });
    if (prev) prev.hidden = !single;
    if (next) next.hidden = !single;
    label();
  };
  const setMode = (value) => {
    single = value;
    reader.dataset.mode = single ? "single" : "strip";
    toggle?.setAttribute("aria-pressed", String(single));
    show();
    if (!single && index > 0) pages[index].scrollIntoView();
  };
  // Stepping past the first or last page moves to the neighbouring chapter.
  const step = (by) => {
    const target = index + by;
    if (target < 0 || target >= pages.length) {
      const link = document.querySelector(by < 0 ? "[data-prev-chapter]" : "[data-next-chapter]");
      if (link) location.assign(link.href);
      return;
    }
    index = target;
    show();
    reader.scrollIntoView();
  };

  // In the strip, the current page is the one crossing the middle of the window.
  const observer = new IntersectionObserver(
    (entries) => {
      if (single) return;
      for (const entry of entries) {
        if (entry.isIntersecting) {
          index = pages.indexOf(entry.target);
          label();
        }
      }
    },
    { rootMargin: "-50% 0px -50% 0px" },
  );
  for (const page of pages) observer.observe(page);

  toggle?.addEventListener("click", () => {
    setMode(!single);
    try { localStorage.setItem(KEY, single ? "single" : "strip"); } catch {}
  });
  prev?.addEventListener("click", () => step(-1));
  next?.addEventListener("click", () => step(1));
  document.addEventListener("keydown", (event) => {
    if (!single || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key === "ArrowLeft") step(-1);
    if (event.key === "ArrowRight") step(1);
  });

  let saved = null;
  try { saved = localStorage.getItem(KEY); } catch {}
  if (pages.length > 0) setMode(saved === "single");
}
