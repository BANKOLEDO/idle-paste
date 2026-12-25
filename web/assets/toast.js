(() => {
  const root = () => {
    let el = document.querySelector(".toast-stack");
    if (!el) {
      el = document.createElement("div");
      el.className = "toast-stack";
      el.setAttribute("aria-live", "polite");
      el.setAttribute("aria-atomic", "false");
      document.body.append(el);
    }
    return el;
  };

  window.showToast = (message, type = "info") => {
    const stack = root();
    const toast = document.createElement("div");
    toast.className = `toast toast-${type}`;
    toast.setAttribute("role", type === "error" ? "alert" : "status");

    const dot = document.createElement("span");
    dot.className = "toast-dot";
    dot.setAttribute("aria-hidden", "true");

    const text = document.createElement("p");
    text.className = "toast-text";
    text.textContent = message;

    toast.append(dot, text);
    stack.append(toast);

    requestAnimationFrame(() => {
      toast.classList.add("is-in");
    });

    const remove = () => {
      if (toast.classList.contains("is-out")) return;
      toast.classList.remove("is-in");
      toast.classList.add("is-out");
      toast.addEventListener("animationend", () => toast.remove(), {
        once: true,
      });
    };

    const timer = window.setTimeout(remove, 3200);
    toast.addEventListener("mouseenter", () => window.clearTimeout(timer));
    toast.addEventListener("mouseleave", () => {
      window.setTimeout(remove, 900);
    });
  };
})();
