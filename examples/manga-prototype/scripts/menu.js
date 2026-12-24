// The menu button opens or closes the side navigation.
const root = document.querySelector("[data-nav-root]");
const button = document.querySelector("[data-menu-toggle]");

if (root && button) {
  const narrow = matchMedia("(max-width: 56rem)");
  const isOpen = () => (root.dataset.nav ? root.dataset.nav === "open" : !narrow.matches);
  const show = () => button.setAttribute("aria-expanded", String(isOpen()));
  const set = (state) => {
    if (state) root.dataset.nav = state;
    else delete root.dataset.nav;
    show();
  };
  button.addEventListener("click", () => set(isOpen() ? "closed" : "open"));
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && narrow.matches && isOpen()) {
      set("closed");
      button.focus();
    }
  });
  // A link in the drawer may only scroll the current page, so close it.
  document.getElementById(button.getAttribute("aria-controls"))?.addEventListener("click", (event) => {
    if (narrow.matches && event.target.closest("a")) set("closed");
  });
  narrow.addEventListener("change", () => set(""));
  show();
}
