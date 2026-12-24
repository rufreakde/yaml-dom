// Filters the titles on the page while typing. On a page with nothing to filter,
// submitting goes to the home page with ?q=.
const input = document.querySelector("[data-title-search]");

if (input) {
  const items = [...document.querySelectorAll("[data-search-text]")];
  const shelves = [...document.querySelectorAll("[data-shelf]")];
  const banner = document.querySelector("[data-carousel]");

  const apply = () => {
    const words = input.value.toLowerCase().split(/\s+/).filter(Boolean);
    for (const item of items) {
      const text = item.dataset.searchText.toLowerCase();
      item.hidden = !words.every((word) => text.includes(word));
    }
    for (const shelf of shelves) {
      const empty = shelf.querySelector("[data-shelf-empty]");
      if (empty) empty.hidden = [...shelf.querySelectorAll("[data-search-text]")].some((item) => !item.hidden);
    }
    if (banner) banner.style.display = words.length > 0 ? "none" : "";
  };

  // The library page hides cards for its own reason, so it is left alone.
  if (shelves.length > 0) {
    input.value = new URLSearchParams(location.search).get("q") ?? "";
    input.addEventListener("input", apply);
    input.form?.addEventListener("submit", (event) => {
      event.preventDefault();
      apply();
    });
    apply();
  }
}
