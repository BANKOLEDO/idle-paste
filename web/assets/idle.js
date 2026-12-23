const demo = document.querySelector("#idle-demo");
const stateLabel = document.querySelector("#idle-state");
const mastState = document.querySelector("#mast-state");
const countLabel = document.querySelector("#idle-count");
const fill = document.querySelector("#idle-fill");
const preview = document.querySelector("#idle-preview");
const textarea = document.querySelector("#paste-body");

const WINDOW_MS = 8000;
const SAMPLE = "a secret for someone, not for forever";
let remaining = WINDOW_MS;
let last = performance.now();
let phase = "watched";
let scramble = null;

function previewText() {
  const typed = textarea.value.trim().split("\n")[0].trim();
  return typed ? typed.slice(0, 72) : SAMPLE;
}

function setPhase(next) {
  phase = next;
  demo.dataset.phase = next;
  document.body.dataset.phase = next;
  stateLabel.textContent = next;
  mastState.textContent = next === "gone" ? "expired" : next === "live" ? "clock running" : "watching";
}

function redact() {
  const text = previewText();
  let step = 0;
  preview.textContent = " ".repeat(text.length);
  preview.classList.add("idle-revive");
  scramble = window.setInterval(() => {
    step++;
    preview.textContent = Array.from(text, (ch, i) =>
      ch === " " ? " " : i < step ? "▒" : ch
    ).join("");
    if (step >= text.length) window.clearInterval(scramble);
  }, 40);
}

function reset() {
  if (scramble) window.clearInterval(scramble);
  remaining = WINDOW_MS;
  last = performance.now();
  preview.classList.remove("idle-revive");
  preview.textContent = previewText();
  setPhase("watched");
  paint();
}

function paint() {
  fill.style.width = Math.max(0, (remaining / WINDOW_MS) * 100) + "%";
  countLabel.textContent = (remaining / 1000).toFixed(1) + "s";
}

function tick(now) {
  const dt = Math.min(now - last, 250);
  last = now;
  if (phase !== "gone") {
    remaining -= dt;
    if (phase === "watched") setPhase("live");
    if (remaining <= 0) {
      remaining = 0;
      setPhase("gone");
      redact();
    }
    paint();
  }
  requestAnimationFrame(tick);
}

for (const event of ["pointermove", "pointerdown", "keydown", "focusin", "scroll", "touchstart"]) {
  window.addEventListener(event, reset, { passive: true });
}
textarea.addEventListener("input", () => {
  if (phase !== "gone") preview.textContent = previewText();
  reset();
});
preview.addEventListener("click", () => {
  if (phase === "gone") reset();
});
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") reset();
});

preview.textContent = previewText();
setPhase("watched");
paint();
requestAnimationFrame(tick);
