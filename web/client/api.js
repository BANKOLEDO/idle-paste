window.idlePasteAPI = (path) => (window.IDLE_PASTE_API || "") + path;

window.idlePasteID = () =>
  decodeURIComponent(location.pathname.split("/").pop() || "");

window.idlePasteGone = (reason) => {
  const heading = document.querySelector(".flow-head, .read-heading");
  const card = document.querySelector(".share-card, .paste-card");
  const actions = document.querySelector(
    ".link-note, .open-link, .read-actions",
  );
  for (const el of [heading, card, actions]) {
    if (el) el.remove();
  }
  const stage = document.querySelector(".flow-page");
  const box = document.createElement("div");
  box.className = "paste-card gone-card";
  const p = document.createElement("p");
  p.className = "gone-reason";
  p.textContent = reason;
  box.append(p);
  stage.prepend(box);
  const title = document.createElement("h1");
  title.className = "flow-title";
  title.innerHTML = 'gone<i class="gone-dot">.</i>';
  stage.prepend(title);
};
