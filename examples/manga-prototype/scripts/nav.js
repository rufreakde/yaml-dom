// Marks the current page in the side navigation and makes "Random" random.
for (const link of document.querySelectorAll("nav a[href]")) {
  if (link.getAttribute("href") === location.pathname && !link.dataset.random) {
    link.setAttribute("aria-current", "page");
  }
}

for (const link of document.querySelectorAll("a[data-random]")) {
  link.addEventListener("click", (event) => {
    const pool = link.dataset.random.split(" ").filter((href) => href && href !== location.pathname);
    if (pool.length === 0) return;
    event.preventDefault();
    location.assign(pool[Math.floor(Math.random() * pool.length)]);
  });
}
