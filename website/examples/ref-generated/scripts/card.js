import { toggle } from './toggle.js';

for (const card of document.querySelectorAll('[data-yd="card"]')) {
  card.addEventListener('click', () => toggle(card));
}
