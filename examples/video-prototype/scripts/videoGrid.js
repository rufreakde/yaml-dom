// Filters the grid by topic chip, search words, side-navigation view and, on a
// channel page, channel. Reads the data- attributes the Components write.
const grid = document.querySelector("[data-video-grid]");

const read = (key, fallback) => {
  try { return JSON.parse(localStorage.getItem(key)) ?? fallback; } catch { return fallback; }
};

if (grid) {
  const cards = [...grid.querySelectorAll("article[data-video]")];
  const empty = grid.querySelector(".videoGrid__empty");
  const chips = [...document.querySelectorAll("button[data-chip]")];
  const search = document.querySelector("[data-search]");
  const title = document.querySelector("[data-page-title]");
  const only = grid.dataset.onlyChannel;
  const params = new URLSearchParams(location.search);
  const view = only ? "" : (params.get("view") ?? "");
  let topic = only ? "" : (params.get("topic") ?? "");
  if (search) search.value = params.get("q") ?? "";

  const views = {
    subscriptions: { title: "Subscriptions", empty: "You are not subscribed to any channel yet." },
    history: { title: "History", empty: "Videos you open will show up here." },
    library: { title: "Library", empty: "Videos you save will show up here." },
  };

  const inView = (card) => {
    if (view === "history") return read("tidepane-history", []).includes(card.dataset.video);
    if (view === "library") return read("tidepane-saved", []).includes(card.dataset.video);
    if (view === "subscriptions") {
      const channel = card.dataset.channel;
      const fallback = document.querySelector(`[data-side-channel="${channel}"]`)?.dataset.default === "true";
      return read("tidepane-subs", {})[channel] ?? fallback;
    }
    return true;
  };

  const apply = () => {
    const words = (search?.value ?? "").toLowerCase().split(/\s+/).filter(Boolean);
    let shown = 0;
    let available = 0;
    for (const card of cards) {
      const data = card.dataset;
      const base = (!only || data.channel === only) && inView(card);
      const visible =
        base &&
        (!topic || data.topic === topic) &&
        words.every((word) => data.title.toLowerCase().includes(word));
      card.hidden = !visible;
      if (base) available += 1;
      if (visible) shown += 1;
    }
    if (empty) {
      empty.hidden = shown > 0;
      empty.textContent =
        available === 0 && views[view] ? views[view].empty : "No results. Try another word or topic.";
    }
    for (const chip of chips) chip.setAttribute("aria-pressed", String(chip.dataset.chip === topic));
  };

  // History is shown newest first, so the cards move into that order.
  if (view === "history" || view === "library") {
    const order = read(view === "history" ? "tidepane-history" : "tidepane-saved", []);
    const byRecency = order.map((slug) => cards.find((card) => card.dataset.video === slug)).filter(Boolean);
    grid.prepend(...byRecency);
  }
  if (views[view] && title) {
    title.textContent = views[view].title;
    document.title = `${views[view].title} · ${document.title}`;
  }

  for (const chip of chips) {
    chip.addEventListener("click", () => {
      topic = chip.dataset.chip;
      apply();
    });
  }
  search?.addEventListener("input", apply);
  search?.form?.addEventListener("submit", (event) => {
    event.preventDefault();
    apply();
  });
  document.addEventListener("subs:changed", apply);

  apply();
}
