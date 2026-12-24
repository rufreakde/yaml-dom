// Turns "5 h" into a running clock. The data only says how many hours are left,
// so the clock counts down from the moment the page was opened.
const clocks = [...document.querySelectorAll("time[data-hours-left]")].map((element) => ({
  element,
  end: Date.now() + Number(element.dataset.hoursLeft) * 3600 * 1000,
}));

const two = (n) => String(n).padStart(2, "0");

const tick = () => {
  for (const { element, end } of clocks) {
    const left = Math.max(0, Math.floor((end - Date.now()) / 1000));
    element.textContent = `${two(Math.floor(left / 3600))}:${two(Math.floor(left / 60) % 60)}:${two(left % 60)}`;
  }
};

if (clocks.length > 0) {
  tick();
  setInterval(tick, 1000);
}
