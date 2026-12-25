for (const card of document.querySelectorAll('[data-yd="card"]')) {
  card.addEventListener('click', () => card.classList.toggle('open'));
}
