(() => {
  const root = document.documentElement;
  const defaults = document.currentScript.dataset;
  const fields = [
    { name: "font", key: "myblog.reading.font", values: ["system", "sans", "serif"] },
    { name: "readingTheme", key: "myblog.reading.theme", values: ["reimu", "paper", "focus"] }
  ];

  function readPreference(key) {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  }

  function writePreference(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch {
      // The choice still applies on the current page when storage is unavailable.
    }
  }

  for (const { name, key, values } of fields) {
    const saved = readPreference(key);
    root.dataset[name] = [saved, defaults[name], values[0]].find(value => values.includes(value));
  }

  const systemColor = matchMedia("(prefers-color-scheme: dark)");
  const initialMode = [readPreference("dark_mode"), root.dataset.themeMode, "auto"]
    .find(value => ["auto", "false", "true"].includes(value));
  root.dataset.theme = initialMode === "true" || (initialMode === "auto" && systemColor.matches)
    ? "dark" : "light";

  document.addEventListener("DOMContentLoaded", () => {
    const nav = document.getElementById("sub-nav");
    if (!nav || !root.dataset.themePreference) return;

    const settings = document.createElement("details");
    settings.className = "reading-settings";
    settings.innerHTML = `
      <summary>外观</summary>
      <div class="reading-settings-panel">
        <label>明暗模式
          <select name="mode">
            <option value="auto">跟随系统</option>
            <option value="false">浅色</option>
            <option value="true">深色</option>
          </select>
        </label>
        <label>正文字体
          <select name="font">
            <option value="system">Reimu 默认</option>
            <option value="sans">无衬线</option>
            <option value="serif">衬线</option>
          </select>
        </label>
        <label>阅读主题
          <select name="readingTheme">
            <option value="reimu">Reimu 默认</option>
            <option value="paper">纸页</option>
            <option value="focus">专注</option>
          </select>
        </label>
      </div>`;

    const mode = settings.querySelector('[name="mode"]');
    mode.value = root.dataset.themePreference;
    mode.addEventListener("change", () => {
      document.body.dispatchEvent(new CustomEvent("myblog:theme-preference", { detail: mode.value }));
    });
    document.body.addEventListener("reimu:theme-set", event => {
      mode.value = event.detail.mode;
    });

    for (const { name, key } of fields) {
      const select = settings.querySelector(`[name="${name}"]`);
      select.value = root.dataset[name];
      select.addEventListener("change", () => {
        root.dataset[name] = select.value;
        writePreference(key, select.value);
      });
    }

    document.addEventListener("pointerdown", event => {
      if (settings.open && !settings.contains(event.target)) settings.open = false;
    });
    settings.addEventListener("keydown", event => {
      if (event.key === "Escape" && settings.open) {
        settings.open = false;
        settings.querySelector("summary").focus();
      }
    });

    nav.append(settings);
    root.dataset.myblogSettings = "ready";
  });
})();
