const form = document.querySelector("#create-form");
const textarea = document.querySelector("#paste-body");
const message = document.querySelector("#form-message");
const button = form.querySelector("button[type=submit]");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  message.textContent = "";
  button.disabled = true;
  button.textContent = "creating link…";

  const payload = {
    body: textarea.value,
    ttl_seconds: Number(form.elements.ttl.value),
    burn_after_read: document.querySelector("#burn-after-read").checked,
  };

  try {
    const response = await fetch("/api/pastes", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const result = await response.json();
    if (!response.ok) {
      message.textContent = result.error || "couldn't create it — your text is still in the box, nothing was sent.";
      return;
    }
    window.location.assign(result.url);
  } catch {
    message.textContent = "couldn't reach the server — your text never left this tab. try again when it's back.";
  } finally {
    button.disabled = false;
    button.textContent = "[ create link ]";
  }
});
