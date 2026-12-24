// Like, dislike, share and save on the watch page.
const read = (key, fallback) => {
  try { return JSON.parse(localStorage.getItem(key)) ?? fallback; } catch { return fallback; }
};
const write = (key, value) => {
  try { localStorage.setItem(key, JSON.stringify(value)); } catch { /* storage is off */ }
};

const bar = document.querySelector("[data-actions]");

if (bar) {
  const slug = bar.dataset.actions;
  const votes = [...bar.querySelectorAll("button[data-vote]")];
  const save = bar.querySelector("[data-save]");
  const share = bar.querySelector("[data-share]");
  const status = bar.querySelector("[data-status]");

  const showVote = () => {
    const mine = read("tidepane-votes", {})[slug];
    for (const button of votes) {
      const on = button.dataset.vote === mine;
      button.setAttribute("aria-pressed", String(on));
      const count = button.querySelector("[data-count]");
      count.textContent = (Number(count.dataset.count) + (on ? 1 : 0)).toLocaleString("en-US");
    }
  };
  for (const button of votes) {
    button.addEventListener("click", () => {
      const all = read("tidepane-votes", {});
      if (all[slug] === button.dataset.vote) delete all[slug];
      else all[slug] = button.dataset.vote;
      write("tidepane-votes", all);
      showVote();
    });
  }
  showVote();

  const showSaved = () => {
    const on = read("tidepane-saved", []).includes(slug);
    save.setAttribute("aria-pressed", String(on));
    save.textContent = on ? "✔ Saved" : "✚ Save";
  };
  save?.addEventListener("click", () => {
    const saved = read("tidepane-saved", []);
    write("tidepane-saved", saved.includes(slug) ? saved.filter((item) => item !== slug) : [slug, ...saved]);
    showSaved();
  });
  if (save) showSaved();

  share?.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(location.href);
      status.textContent = "Link copied";
    } catch {
      status.textContent = `Copy this link: ${location.href}`;
    }
  });
}
