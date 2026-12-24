// Library membership and the reader's own rating, kept in local storage.
const read = (key, fallback) => {
  try { return JSON.parse(localStorage.getItem(key)) ?? fallback; } catch { return fallback; }
};
const write = (key, value) => {
  try { localStorage.setItem(key, JSON.stringify(value)); } catch {}
};

for (const actions of document.querySelectorAll("[data-title-slug]")) {
  const slug = actions.dataset.titleSlug;
  const toggle = actions.querySelector("[data-library-toggle]");
  const rating = actions.querySelector("[data-rating]");
  const status = actions.querySelector("[data-share-status]");
  const library = () => {
    const value = read("quirefold-library", []);
    return Array.isArray(value) ? value : [];
  };
  const show = () => {
    const saved = library().includes(slug);
    toggle?.setAttribute("aria-pressed", String(saved));
    if (toggle) toggle.textContent = saved ? "In your library" : "Add to library";
  };

  toggle?.addEventListener("click", () => {
    const list = library();
    write("quirefold-library", list.includes(slug) ? list.filter((item) => item !== slug) : [...list, slug]);
    show();
  });
  if (rating) {
    rating.value = String(read(`quirefold-rating-${slug}`, ""));
    rating.addEventListener("change", () => write(`quirefold-rating-${slug}`, rating.value));
  }
  actions.querySelector("[data-share]")?.addEventListener("click", async () => {
    let message = "Link copied";
    try { await navigator.clipboard.writeText(location.href); } catch { message = "Copy the address from your browser"; }
    if (status) status.textContent = message;
  });
  show();
}
