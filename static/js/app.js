document.querySelectorAll("[data-modal-open]").forEach((btn) => {
  btn.addEventListener("click", () => {
    const dialog = document.getElementById(btn.dataset.modalOpen);
    if (dialog?.showModal) dialog.showModal();
  });
});

document.querySelectorAll("[data-modal-close]").forEach((btn) => {
  btn.addEventListener("click", () => btn.closest("dialog")?.close());
});

document.querySelectorAll("dialog").forEach((dialog) => {
  dialog.addEventListener("click", (e) => {
    if (e.target === dialog) dialog.close();
  });
});

const showNotification = ({
  type = "info",
  title = "",
  message = "",
  timeout = 6000,
} = {}) => {
  const root = document.getElementById("toasts");
  if (!root) return;

  const el = document.createElement("div");
  el.className = "toast toast--" + type;
  el.setAttribute("role", type === "error" ? "alert" : "status");

  const dot = document.createElement("i");
  dot.className = "toast-dot";

  const body = document.createElement("div");
  body.className = "toast-body";

  if (title) {
    const p = document.createElement("p");
    p.className = "toast-title";
    p.textContent = title;
    body.append(p);
  }

  const text = document.createElement("p");
  text.className = "toast-text";
  text.textContent = message;
  body.append(text);

  const close = document.createElement("button");
  close.type = "button";
  close.className = "toast-close";
  close.setAttribute("aria-label", "Закрыть");
  close.textContent = "✕";

  el.append(dot, body, close);
  root.append(el);
  requestAnimationFrame(() => el.classList.add("is-in"));

  let timer = null;

  const dismiss = () => {
    clearTimeout(timer);
    el.classList.remove("is-in");
    el.classList.add("is-out");
    el.addEventListener("transitionend", () => el.remove(), { once: true });
    setTimeout(() => el.remove(), 400);
  };

  const start = () => {
    if (timeout > 0) timer = setTimeout(dismiss, timeout);
  };
  const pause = () => clearTimeout(timer);

  close.addEventListener("click", dismiss);
  el.addEventListener("mouseenter", pause);
  el.addEventListener("mouseleave", start);
  el.addEventListener("focusin", pause);
  el.addEventListener("focusout", start);

  start();
  return el;
};

(function () {
  const params = new URLSearchParams(window.location.search);
  const error = params.get("error");
  const info = params.get("info");
  if ((!error || !error.trim()) && (!info || !info.trim())) return;

  if (info) {
    showNotification({ title: "Info", message: info });
  }
  if (error) {
    showNotification({ type: "error", title: "Ошибка", message: error });
  }

  params.delete("error");
  params.delete("info");
  const qs = params.toString();
  history.replaceState(
    {},
    "",
    location.pathname + (qs ? "?" + qs : "") + location.hash,
  );
})();
