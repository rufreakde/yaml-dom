document.querySelectorAll<HTMLFormElement>("form.newsletterForm").forEach((form) => {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    await fetch(form.action, { method: "post", body: new FormData(form) });
    form.replaceChildren("Thanks, you are subscribed.");
  });
});
