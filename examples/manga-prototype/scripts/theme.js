// Applies the remembered theme and wires the toggle. Without a stored choice the
// stylesheet follows the system setting.
const KEY = "quirefold-theme";
const root = document.querySelector("[data-theme-root]");
const button = document.querySelector("[data-theme-toggle]");

const stored = () => {
  try { return localStorage.getItem(KEY); } catch { return null; }
};
const current = () =>
  root.dataset.theme || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
const show = () => button?.setAttribute("aria-pressed", String(current() === "dark"));

if (root) {
  const saved = stored();
  if (saved === "dark" || saved === "light") root.dataset.theme = saved;
  show();
  button?.addEventListener("click", () => {
    root.dataset.theme = current() === "dark" ? "light" : "dark";
    try { localStorage.setItem(KEY, root.dataset.theme); } catch {}
    show();
  });
}
