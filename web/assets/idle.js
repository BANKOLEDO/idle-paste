const demo = document.querySelector("#idle-demo");
if (!demo) throw new Error("idle demo missing");
const stateLabel = document.querySelector("#idle-state");
const mastState = document.querySelector("#mast-state");
const countLabel = document.querySelector("#idle-count");
const fill = document.querySelector("#idle-fill");
const preview = document.querySelector("#idle-preview");
const textarea = document.querySelector("#paste-body");

const WINDOW_MS = 8000;
const SAMPLE = "a secret for someone, not for forever";
const canvas = document.querySelector("#field");
const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
let pointer = { x: -9999, y: -9999 };
let dots = [];
if (canvas) {
  const resize = () => {
    const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
    canvas.width = Math.floor(innerWidth * dpr);
    canvas.height = Math.floor(innerHeight * dpr);
    const ctx = canvas.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    dots = [];
    const gap = 26;
    for (let y = gap / 2; y < innerHeight; y += gap) {
      for (let x = gap / 2; x < innerWidth; x += gap) {
        const dx = x - innerWidth * 0.62, dy = y - innerHeight * 0.42;
        const dist = Math.hypot(dx, dy);
        const max = Math.hypot(innerWidth, innerHeight) * 0.72;
        dots.push({ x, y, rank: dist / max, seed: Math.random() });
      }
    }
  };
  resize();
  addEventListener("resize", resize, { passive: true });
  addEventListener("pointermove", (e) => { pointer = { x: e.clientX, y: e.clientY }; }, { passive: true });
}
function drawField() {
  if (!canvas) return;
  const ctx = canvas.getContext("2d");
  ctx.clearRect(0, 0, innerWidth, innerHeight);
  const energy = remaining / WINDOW_MS;
  for (const d of dots) {
    const alive = phase === "gone" ? d.seed < 0.03 : d.rank < energy;
    if (!alive) continue;
    const pd = Math.hypot(d.x - pointer.x, d.y - pointer.y);
    const near = pd < 180 ? 1 - pd / 180 : 0;
    const a = 0.05 + d.rank * 0.1 + near * 0.35;
    ctx.beginPath();
    ctx.arc(d.x, d.y, 1 + near * 1.4, 0, Math.PI * 2);
    ctx.fillStyle = near > 0.15 ? `rgba(255,106,51,${a})` : `rgba(233,232,226,${a})`;
    ctx.fill();
  }
}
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
  if (!reduced) drawField();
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
if (reduced) drawField();
requestAnimationFrame(tick);
