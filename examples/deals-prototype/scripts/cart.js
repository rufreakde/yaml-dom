// Shows how many items are in the cart, kept in the browser's local storage.
const read = () => JSON.parse(localStorage.getItem("kontor-cart") ?? "[]");

const show = () => {
  for (const element of document.querySelectorAll("[data-cart-count]")) {
    element.textContent = String(read().length);
  }
};

document.addEventListener("cart:changed", show);
show();
