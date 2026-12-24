const form = document.querySelector("#create-form");
const textarea = document.querySelector("#paste-body");
const message = document.querySelector("#form-message");
const button = form.querySelector("button[type=submit]");

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  message.textContent = "";
  button.disabled = true;
  button.textContent = "Creating link...";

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
      message.textContent = result.error || "Could not create it. Your text is still in the box.";
      return;
    }
    window.location.assign(result.url);
  } catch {
    message.textContent = "Could not reach the server. Your text never left this tab.";
  } finally {
    button.disabled = false;
    button.textContent = "Create link";
  }
});
