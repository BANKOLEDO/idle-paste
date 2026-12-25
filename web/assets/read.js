const page = document.querySelector(".read-page");
const content = document.querySelector("#paste-content");
const status = document.querySelector("#paste-status");
const copyButton = document.querySelector("#copy-paste");
const burnAfterRead = page.dataset.burn === "true";

copyButton.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(content.textContent);
    window.showToast("copied.", "success");
  } catch {
    window.showToast(
      "could not copy automatically. select the text and copy it by hand.",
      "error",
    );
  }
});

function remainingLabel(expiresAt) {
  const minutes = Math.max(
    1,
    Math.round((Date.parse(expiresAt) - Date.now()) / 60_000),
  );
  if (minutes < 60) return `${minutes}m`;
  if (minutes < 1440) return `${Math.max(1, Math.round(minutes / 60))}h`;
  return "1d";
}

if (!burnAfterRead) {
  const refresh = async () => {
    if (document.visibilityState !== "visible") return;
    try {
      const response = await fetch(
        `/api/pastes/${encodeURIComponent(page.dataset.id)}/heartbeat`,
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
        },
      );
      if (response.status === 410) {
        window.location.replace(`/p/${encodeURIComponent(page.dataset.id)}`);
        return;
      }
      if (!response.ok) {
        window.showToast(
          "connection lost. this copy stays on screen, but the clock isn't resetting anymore.",
          "error",
        );
        return;
      }
      const result = await response.json();
      page.dataset.expiresAt = result.expires_at;
      status.textContent = `watched. looking keeps it alive, expires in ${remainingLabel(result.expires_at)} if you stop.`;
    } catch {
      window.showToast(
        "offline. this copy stays on screen, but the clock isn't resetting while you're disconnected.",
        "error",
      );
    }
  };

  window.setInterval(refresh, 20_000);
  document.addEventListener("visibilitychange", refresh);
}
