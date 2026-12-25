import { plural } from "./words.js";

for (const button of document.querySelectorAll('[data-yd="counter"]')) {
  let clicks = 0;
  button.addEventListener("click", () => {
    clicks += 1;
    button.textContent = plural(clicks, "click");
  });
}
