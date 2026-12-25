const content = document.querySelector("#paste-content");
const status = document.querySelector("#paste-status");
const copyButton = document.querySelector("#copy-paste");
const heading = document.querySelector("#read-heading");
const doodle = document.querySelector("#read-doodle");
const id = window.idlePasteID();
let expiresAt = "";
let burnAfterRead = false;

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

function remainingLabel(value) {
  const minutes = Math.max(
    1,
    Math.round((Date.parse(value) - Date.now()) / 60_000),
  );
  if (minutes < 60) return `${minutes}m`;
  if (minutes < 1440) return `${Math.max(1, Math.round(minutes / 60))}h`;
  return "1d";
}

(async () => {
  try {
    const response = await fetch(
      window.idlePasteAPI("/api/pastes/" + encodeURIComponent(id)),
      {
        method: "GET",
      },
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
      burnAfterRead = Boolean(data.burn);
      expiresAt = data.expires_at;
      content.textContent = data.body;
      if (burnAfterRead) {
        heading.innerHTML =
          '<span class="st-gone">gone</span> <span class="read-heading-sub">/ burned after this read</span>';
        doodle.src = "/assets/doodles/gone.svg";
        status.textContent =
          "burned. the copy in the database is already wiped. this screen is the only one left, and reloading it gets the tombstone.";
      } else {
        status.textContent = `watched: expires in ${data.remaining} if nobody looks again. keep this tab open and it keeps resetting.`;
        const refresh = async () => {
          if (document.visibilityState !== "visible") return;
          try {
            const res = await fetch(
              window.idlePasteAPI(
                "/api/pastes/" + encodeURIComponent(id) + "/heartbeat",
              ),
              {
                method: "POST",
                headers: { "Content-Type": "application/json" },
              },
            );
            if (res.status === 410) {
              window.location.reload();
              return;
            }
            if (!res.ok) {
              window.showToast(
                "connection lost. this copy stays on screen, but the clock isn't resetting anymore.",
                "error",
              );
              return;
            }
            const result = await res.json();
            expiresAt = result.expires_at;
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
    }
  } catch {
    status.textContent =
      "could not reach the server. the paste never left the database.";
    window.showToast("could not reach the server.", "error");
  }
})();
