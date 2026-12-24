// Shows one featured title at a time.
for (const carousel of document.querySelectorAll("[data-carousel]")) {
  const slides = [...carousel.querySelectorAll("[data-slide]")];
  const controls = carousel.querySelector("[data-carousel-controls]");
  const position = carousel.querySelector("[data-carousel-position]");
  if (slides.length < 2 || !controls) continue;

  let index = 0;
  const show = (next) => {
    index = (next + slides.length) % slides.length;
    slides.forEach((slide, i) => { slide.hidden = i !== index; });
    if (position) position.textContent = `${index + 1} / ${slides.length}`;
  };

  controls.hidden = false;
  carousel.querySelector("[data-carousel-prev]")?.addEventListener("click", () => show(index - 1));
  carousel.querySelector("[data-carousel-next]")?.addEventListener("click", () => show(index + 1));
  show(0);
}
