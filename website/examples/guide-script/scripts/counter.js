import { plural } from "./words.js";

// Runs once per page, after the page is read.
// Every use of the Component has data-yd="counter" on its root.
document.querySelectorAll('[data-yd="counter"]').forEach((root) => {
  const button = root.querySelector("button");
  const output = root.querySelector("output");
  let count = 0;
  button.addEventListener("click", () => {
    count += 1;
    output.textContent = plural(count, "cup");
  });
});
