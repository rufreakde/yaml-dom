// Shows in the side navigation the channels the viewer is subscribed to.
const show = () => {
  let choices = {};
  try { choices = JSON.parse(localStorage.getItem("tidepane-subs")) ?? {}; } catch { /* keep defaults */ }
  for (const item of document.querySelectorAll("[data-side-channel]")) {
    const on = choices[item.dataset.sideChannel] ?? item.dataset.default === "true";
    item.hidden = !on;
  }
};

document.addEventListener("subs:changed", show);
show();
