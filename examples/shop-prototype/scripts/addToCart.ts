// Opaque to yamldom. Finds its buttons by the data attribute the component emits.
document.querySelectorAll<HTMLButtonElement>("button[data-product-id]").forEach((button) => {
  button.addEventListener("click", () => {
    const cart: string[] = JSON.parse(localStorage.getItem("cart") ?? "[]");
    cart.push(button.dataset.productId!);
    localStorage.setItem("cart", JSON.stringify(cart));
    document.dispatchEvent(new CustomEvent("cart:changed", { detail: cart.length }));
  });
});
