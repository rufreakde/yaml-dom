// Every title is in the page; only the saved ones are shown.
const shelf = document.querySelector("[data-library]");

if (shelf) {
  let saved = [];
  try { saved = JSON.parse(localStorage.getItem("quirefold-library")) ?? []; } catch {}
  if (!Array.isArray(saved)) saved = [];
  let shown = 0;
  for (const card of shelf.querySelectorAll("[data-slug]")) {
    card.hidden = !saved.includes(card.dataset.slug);
    if (!card.hidden) shown += 1;
  }
  const empty = shelf.querySelector("[data-library-empty]");
  if (empty) empty.hidden = shown > 0;
}
