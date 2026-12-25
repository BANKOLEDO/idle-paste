const shareURL = document.querySelector("#share-url");
const copyButton = document.querySelector("#copy-link");
const feedback = document.querySelector("#copy-feedback");
const note = document.querySelector("#link-note");
const openLink = document.querySelector("#open-link");
const id = window.idlePasteID();
const absoluteURL = new URL("/p/" + id, globalThis.location.origin).href;

shareURL.textContent = absoluteURL;
openLink.href = "/p/" + id;

copyButton.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(absoluteURL);
    window.showToast(
      "copied. send it now. the clock's already running.",
      "success",
    );
  } catch {
    window.showToast(
      "could not copy automatically. select the link above and copy it by hand.",
      "error",
    );
  }
});

(async () => {
  try {
    const response = await fetch(
      window.idlePasteAPI("/api/pastes/" + encodeURIComponent(id) + "/link"),
    );
    if (!response.ok) throw new Error("could not reach the server");
    const data = await response.json();
    if (
      data.state === "gone" ||
      data.state === "expired" ||
      data.state === "burnt"
    ) {
      window.idlePasteGone(data.reason);
    } else {
      if (data.burn) {
        note.innerHTML =
          "<strong>burn copy.</strong> the first opener sees it once. opening wipes the body, so this page cannot bring it back either. do not open it yourself just to check it works.";
        openLink.querySelector("span").textContent =
          "counts as a read, and kills it";
      } else if (data.state === "watched") {
        note.innerHTML =
          "<strong>watched.</strong> someone has already opened it, so its clock restarted at that read instead of running from creation.";
      } else {
        note.innerHTML =
          "<strong>live.</strong> the clock runs from creation, and every open resets it to a full window. whoever opens it next buys it another hour.";
      }
    }
  } catch {
    window.showToast(
      "could not reach the server. the link is still ready to send.",
      "error",
    );
  }
})();
