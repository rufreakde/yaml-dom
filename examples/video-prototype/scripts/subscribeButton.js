// Subscribe toggles, remembered in localStorage over the defaults from the data.
const key = "tidepane-subs";
const read = () => {
  try { return JSON.parse(localStorage.getItem(key)) ?? {}; } catch { return {}; }
};
let choices = read();

for (const button of document.querySelectorAll("button[data-subscribe]")) {
  const channel = button.dataset.subscribe;
  const show = (on) => {
    button.setAttribute("aria-pressed", String(on));
    button.textContent = on ? "Subscribed" : "Subscribe";
  };
  show(choices[channel] ?? button.dataset.default === "true");
  button.addEventListener("click", () => {
    const on = button.getAttribute("aria-pressed") !== "true";
    choices = { ...read(), [channel]: on };
    try { localStorage.setItem(key, JSON.stringify(choices)); } catch { /* storage is off */ }
    show(on);
    document.dispatchEvent(new CustomEvent("subs:changed"));
  });
}
