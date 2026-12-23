const shareURL = document.querySelector("#share-url");
const copyButton = document.querySelector("#copy-link");
const feedback = document.querySelector("#copy-feedback");
const absoluteURL = new URL(shareURL.dataset.path, globalThis.location.origin).href;

shareURL.textContent = absoluteURL;

copyButton.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(absoluteURL);
    feedback.textContent = "Copied. Ready to send.";
  } catch {
    feedback.textContent = "Couldn't copy automatically. Select the link above.";
  }
});
