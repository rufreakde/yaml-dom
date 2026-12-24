document.addEventListener("cart:changed", (event) => {
  const count = (event as CustomEvent<number>).detail;
  document.querySelectorAll("[data-cart-count]").forEach((el) => (el.textContent = String(count)));
});
