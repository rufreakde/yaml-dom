for (const button of document.querySelectorAll("[data-add-to-cart]")) {
  button.addEventListener("click", () => {
    const cart = JSON.parse(localStorage.getItem("kontor-cart") ?? "[]");
    cart.push(button.dataset.addToCart);
    localStorage.setItem("kontor-cart", JSON.stringify(cart));
    document.dispatchEvent(new CustomEvent("cart:changed"));
    button.textContent = "Added to cart";
  });
}
