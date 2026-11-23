(() => {
  const storageKey = "volt-theme-v1";
  const root = document.documentElement;
  const systemLight = window.matchMedia("(prefers-color-scheme: light)").matches;
  let savedTheme = null;
  try { savedTheme = localStorage.getItem(storageKey); } catch { /* Use the system theme when storage is unavailable. */ }
  let theme = savedTheme === "light" || savedTheme === "dark" ? savedTheme : systemLight ? "light" : "dark";

  const applyTheme = () => {
    root.dataset.theme = theme;
    root.style.colorScheme = theme;
    document.querySelectorAll("[data-theme-toggle]").forEach(button => {
      const light = theme === "light";
      button.setAttribute("aria-pressed", String(light));
      button.setAttribute("aria-label", light ? "Включить тёмную тему" : "Включить светлую тему");
      button.title = light ? "Тёмная тема" : "Светлая тема";
    });
  };

  const bindToggles = () => {
    document.querySelectorAll("[data-theme-toggle]").forEach(button => {
      button.addEventListener("click", () => {
        theme = theme === "light" ? "dark" : "light";
        try { localStorage.setItem(storageKey, theme); } catch { /* Keep the selected theme for this page view. */ }
        applyTheme();
      });
    });
    applyTheme();
  };

  applyTheme();
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", bindToggles, { once: true });
  else bindToggles();
})();
