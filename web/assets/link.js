const shareURL = document.querySelector("#share-url");
const copyButton = document.querySelector("#copy-link");
const feedback = document.querySelector("#copy-feedback");
const absoluteURL = new URL(shareURL.dataset.path, globalThis.location.origin).href;

shareURL.textContent = absoluteURL;

copyButton.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(absoluteURL);
    feedback.textContent = "copied. send it — the clock's already running.";
  } catch {
    feedback.textContent = "couldn't copy automatically — select the link above and copy it by hand.";
  }
});
