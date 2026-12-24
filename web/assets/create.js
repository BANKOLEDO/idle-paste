const form = document.querySelector("#create-form");
const textarea = document.querySelector("#paste-body");
const message = document.querySelector("#form-message");
const button = form.querySelector("button[type=submit]");
const label = button.querySelector(".create-label");
const customTtl = document.querySelector("#custom-ttl");
if (customTtl) {
  form.elements.ttl.forEach((radio) => {
    radio.addEventListener("change", () => {
      customTtl.hidden = form.elements.ttl.value !== "custom";
    });
  });

  const amountInput = document.querySelector("#custom-amount");
  const preview = document.querySelector("#custom-preview");
  const formatTotal = (secs) => {
    if (secs >= 86400) return Math.round((secs / 86400) * 10) / 10 + "d";
    if (secs >= 3600) return Math.round((secs / 3600) * 10) / 10 + "h";
    return Math.floor(secs / 60) + "m";
  };
  const updatePreview = () => {
    const secs =
      Number(amountInput.value) * Number(form.elements["custom-unit"].value);
    if (Number.isFinite(secs) && secs > 0)
      preview.textContent = "≈ " + formatTotal(secs);
  };
  amountInput.addEventListener("input", updatePreview);
  form.elements["custom-unit"].forEach((radio) =>
    radio.addEventListener("change", updatePreview),
  );
  document.querySelector("#custom-minus").addEventListener("click", () => {
    amountInput.value = Math.max(1, Number(amountInput.value || 1) - 1);
    updatePreview();
  });
  document.querySelector("#custom-plus").addEventListener("click", () => {
    amountInput.value = Math.min(9999, Number(amountInput.value || 0) + 1);
    updatePreview();
  });
  updatePreview();
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  message.textContent = "";
  button.disabled = true;
  if (label) label.textContent = "creating...";

  let ttlSeconds = Number(form.elements.ttl.value);
  if (form.elements.ttl.value === "custom") {
    const amount = Number(document.querySelector("#custom-amount").value);
    const unit = Number(form.elements["custom-unit"].value);
    ttlSeconds = Math.floor(amount * unit);
    if (
      !Number.isInteger(amount) ||
      amount < 1 ||
      ttlSeconds < 60 ||
      ttlSeconds > 2592000
    ) {
      message.textContent =
        "custom expiry must be between 1 minute and 30 days";
      button.disabled = false;
      if (label) label.textContent = "create link";
      return;
    }
  }

  const payload = {
    body: textarea.value,
    ttl_seconds: ttlSeconds,
    burn_after_read: document.querySelector("#burn-after-read").checked,
  };

  try {
    const apiBase = window.IDLE_PASTE_API || "";
    const response = await fetch(apiBase + "/api/pastes", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const result = await response.json();
    if (!response.ok) {
      message.textContent =
        result.error || "Could not create it. Your text is still in the box.";
      return;
    }
    window.location.assign(result.url);
  } catch {
    message.textContent =
      "Could not reach the server. Your text never left this tab.";
  } finally {
    button.disabled = false;
    if (label) label.textContent = "create link";
  }
});
