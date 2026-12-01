(() => {
  const root = document.documentElement;
  const defaults = document.currentScript.dataset;
  const fields = [
    { name: "colorMode", key: "dark_mode", values: ["auto", "false", "true"] },
    { name: "font", key: "myblog.reading.font", values: ["system", "sans", "serif"] },
    { name: "readingTheme", key: "myblog.reading.theme", values: ["cyberpunk", "reimu", "paper", "focus"] }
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

  function guestPreferences() {
    return Object.fromEntries(fields.map(({ name, key, values }) => [
      name,
      [readPreference(key), defaults[name], name === "colorMode" ? root.dataset.themeMode : null, values[0]]
        .find(value => values.includes(value))
    ]));
  }

  const systemColor = matchMedia("(prefers-color-scheme: dark)");
  let current = guestPreferences();
  const initialMode = current.colorMode;
  root.dataset.font = current.font;
  root.dataset.readingTheme = current.readingTheme;
  root.dataset.theme = initialMode === "true" || (initialMode === "auto" && systemColor.matches)
    ? "dark" : "light";
  let activeProfile;
  let applySession;
  document.addEventListener("myblog:session", event => {
    activeProfile = event.detail;
    applySession?.();
  });

  document.addEventListener("DOMContentLoaded", () => {
    const nav = document.getElementById("sub-nav");
    if (!nav || !root.dataset.themePreference) return;

    const settings = document.createElement("details");
    settings.className = "reading-settings";
    settings.innerHTML = `
      <summary>外观</summary>
      <div class="reading-settings-panel">
        <label>明暗模式
          <select name="colorMode">
            <option value="auto">跟随系统</option>
            <option value="false">浅色</option>
            <option value="true">深色</option>
          </select>
        </label>
        <label>正文字体
          <select name="font">
            <option value="system">主题默认</option>
            <option value="sans">无衬线</option>
            <option value="serif">衬线</option>
          </select>
        </label>
        <label>阅读主题
          <select name="readingTheme">
            <option value="cyberpunk">Cyberpunk</option>
            <option value="reimu">Reimu 默认</option>
            <option value="paper">纸张</option>
            <option value="focus">专注</option>
          </select>
        </label>
        <p class="reading-settings-status" role="status"></p>
      </div>`;

    const status = settings.querySelector("[role=status]");
    let session = 0;
    let signedIn = false;
    let savedToAccount = false;
    let pending = Promise.resolve();

    function apply(preferences) {
      current = preferences;
      root.dataset.font = current.font;
      root.dataset.readingTheme = current.readingTheme;
      if (root.dataset.themePreference !== current.colorMode) {
        document.body.dispatchEvent(new CustomEvent("myblog:theme-preference", { detail: current.colorMode }));
      }
      for (const { name } of fields) {
        settings.querySelector(`[name="${name}"]`).value = current[name];
      }
    }

    applySession = () => {
      session++;
      signedIn = !!activeProfile;
      savedToAccount = !!activeProfile?.appearance;
      status.textContent = "";
      apply(activeProfile?.appearance ?? guestPreferences());
    };
    applySession();

    for (const { name, key } of fields) {
      const select = settings.querySelector(`[name="${name}"]`);
      select.addEventListener("change", () => {
        const changed = { [name]: select.value };
        const preferences = { ...current, ...changed };
        apply(preferences);
        if (!signedIn) {
          writePreference(key, select.value);
          return;
        }
        const activeSession = session;
        pending = pending.then(async () => {
          if (activeSession !== session) return;
          try {
            const response = await fetch("/api/me/appearance", {
              method: "PATCH",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify(savedToAccount ? changed : preferences)
            });
            if (!response.ok) throw new Error();
            if (activeSession === session) {
              savedToAccount = true;
              status.textContent = "";
            }
          } catch {
            if (activeSession === session) status.textContent = "账号外观未保存，请重试。";
          }
        });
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
