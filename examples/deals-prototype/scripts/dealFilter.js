// Filters the deal grid in the browser. Everything it needs is in data attributes
// the components write: data-department, data-discount, data-price, data-rating
// and data-title on each card, data-filter on each filter input.
const grid = document.querySelector("[data-deal-grid]");

if (grid) {
  const cards = [...grid.querySelectorAll("article[data-department]")];
  const empty = grid.querySelector(".dealGrid__empty");
  const count = document.querySelector("[data-result-count]");
  const search = document.querySelector("[data-deal-search]");
  const chips = [...document.querySelectorAll("[data-chip]")];
  const inputs = (group) => [...document.querySelectorAll(`[data-filter="${group}"]`)];
  const picked = (group) => inputs(group).find((input) => input.checked)?.value ?? "";

  const apply = () => {
    const departments = inputs("department").filter((input) => input.checked).map((input) => input.value);
    const discount = Number(picked("discount"));
    const rating = Number(picked("rating"));
    const [low, high] = picked("price") ? picked("price").split("-").map(Number) : [0, Infinity];
    const words = (search?.value ?? "").toLowerCase().split(/\s+/).filter(Boolean);

    let shown = 0;
    for (const card of cards) {
      const data = card.dataset;
      const price = Number(data.price);
      const visible =
        (departments.length === 0 || departments.includes(data.department)) &&
        Number(data.discount) >= discount &&
        Number(data.rating) >= rating &&
        price >= low && price < high &&
        words.every((word) => data.title.toLowerCase().includes(word));
      card.hidden = !visible;
      if (visible) shown += 1;
    }
    if (count) count.textContent = String(shown);
    if (empty) empty.hidden = shown > 0;

    // The chips mirror the department checkboxes.
    for (const chip of chips) {
      const on = chip.dataset.chip === "" ? departments.length === 0 : departments.length === 1 && departments[0] === chip.dataset.chip;
      chip.setAttribute("aria-pressed", String(on));
    }
  };

  document.addEventListener("change", (event) => {
    if (event.target.matches("[data-filter]")) apply();
  });

  for (const chip of chips) {
    chip.addEventListener("click", () => {
      for (const input of inputs("department")) input.checked = input.value === chip.dataset.chip;
      apply();
    });
  }

  search?.addEventListener("input", apply);
  search?.form?.addEventListener("submit", (event) => event.preventDefault());

  document.querySelector("[data-clear-filters]")?.addEventListener("click", () => {
    for (const input of inputs("department")) input.checked = false;
    for (const group of ["discount", "price", "rating"]) inputs(group)[0].checked = true;
    if (search) search.value = "";
    apply();
  });

  apply();
}
