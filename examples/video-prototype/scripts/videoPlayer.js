// Records the opened video for the History view.
const player = document.querySelector("[data-watching]");

if (player) {
  const slug = player.dataset.watching;
  try {
    const seen = JSON.parse(localStorage.getItem("tidepane-history")) ?? [];
    localStorage.setItem("tidepane-history", JSON.stringify([slug, ...seen.filter((item) => item !== slug)]));
  } catch { /* storage is off */ }
}
