// The list is built with every video in it: drop the one being watched and put
// videos on the same topic first.
const box = document.querySelector("[data-up-next]");
const list = box?.querySelector("ul");

if (list) {
  const items = [...list.querySelectorAll("li[data-video]")];
  for (const item of items) {
    if (item.dataset.video === box.dataset.upNext) item.remove();
  }
  const related = items.filter((item) => item.isConnected && item.dataset.topic === box.dataset.topic);
  list.prepend(...related);
}
