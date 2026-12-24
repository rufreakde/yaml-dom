// Reverses the volumes and the chapters inside each of them.
for (const list of document.querySelectorAll("[data-chapter-list]")) {
  const button = list.querySelector("[data-reverse]");
  button?.addEventListener("click", () => {
    for (const ordered of list.querySelectorAll("ol[data-order]")) {
      ordered.append(...[...ordered.children].reverse());
    }
    button.setAttribute("aria-pressed", String(button.getAttribute("aria-pressed") !== "true"));
  });
}
