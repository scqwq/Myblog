(() => {
  async function api(path, method = "GET", data) {
    const options = { method, credentials: "same-origin", cache: "no-store" };
    if (data !== undefined) {
      options.headers = { "Content-Type": "application/json" };
      options.body = JSON.stringify(data);
    }
    const response = await fetch("/api" + path, options);
    if (response.ok) {
      if (!response.headers.get("content-type")?.includes("application/json")) return null;
      const text = await response.text();
      return text ? JSON.parse(text) : null;
    }
    const error = await response.json().catch(() => ({}));
    throw Object.assign(new Error(error.message || "请求失败，请稍后重试。"), { status: response.status });
  }

  function request(action) {
    return action().catch((error) => {
      throw error instanceof TypeError ? new Error("无法连接博客服务，请稍后重试。") : error;
    });
  }

  function action(form, status, onSubmit) {
    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const buttons = [...form.querySelectorAll("button")];
      if (buttons.some((button) => button.disabled)) return;
      buttons.forEach((button) => { button.disabled = true; });
      status.textContent = "";
      try {
        await request(() => onSubmit(Object.fromEntries(new FormData(form))));
      } catch (error) {
        status.textContent = error.message;
      } finally {
        buttons.forEach((button) => { button.disabled = false; });
      }
    });
  }

  function articleReturn(raw) {
    if (!raw) return "";
    try {
      const url = new URL(raw, location.origin);
      if (url.origin === location.origin && url.pathname.startsWith("/post/")) {
        return url.pathname + url.search + url.hash;
      }
    } catch {}
    return "";
  }

  async function initAccount(panel) {
    const query = new URLSearchParams(location.search);
    const back = articleReturn(query.get("next"));
    const status = panel.querySelector("[data-status]");
    const title = panel.querySelector("h2");
    const forms = Object.fromEntries([...panel.querySelectorAll("[data-form]")].map((form) => [form.dataset.form, form]));
    const heading = { login: "登录", register: "注册", profile: "个人资料" };

    function show(mode, profile) {
      title.textContent = heading[mode];
      for (const [name, form] of Object.entries(forms)) form.hidden = name !== mode;
      if (profile) {
        forms.profile.elements.nickname.value = profile.nickname;
        forms.profile.elements.bio.value = profile.bio;
      }
    }

    for (const link of panel.querySelectorAll("[data-mode]")) {
      const url = new URL(link.href);
      if (back) url.searchParams.set("next", back);
      link.href = url.href;
    }
    action(forms.login, status, async (data) => {
      const profile = await api("/auth/login", "POST", data);
      forms.login.reset();
      if (back) {
        location.assign(back);
        return;
      }
      show("profile", profile);
    });
    action(forms.register, status, async (data) => {
      await api("/auth/register", "POST", data);
      forms.register.reset();
      forms.login.elements.email.value = data.email;
      show("login");
      status.textContent = "注册成功，请登录。";
    });
    action(forms.profile, status, async (data) => {
      const profile = await api("/me", "PATCH", data);
      show("profile", profile);
      status.textContent = "资料已保存。";
    });

    panel.querySelector("[data-send-code]").addEventListener("click", async (event) => {
      const button = event.currentTarget;
      const email = forms.register.elements.email;
      if (!email.reportValidity()) return;
      button.disabled = true;
      status.textContent = "正在发送验证码…";
      try {
        await request(() => api("/auth/register/code", "POST", { email: email.value }));
        status.textContent = "请查收验证码，10 分钟内有效。";
      } catch (error) {
        status.textContent = error.message;
      } finally {
        button.disabled = false;
      }
    });
    panel.querySelector("[data-logout]").addEventListener("click", async (event) => {
      const button = event.currentTarget;
      button.disabled = true;
      status.textContent = "";
      try {
        await request(() => api("/auth/logout", "POST"));
        forms.profile.reset();
        show("login");
        status.textContent = "已退出登录。";
      } catch (error) {
        status.textContent = error.message;
      } finally {
        button.disabled = false;
      }
    });

    status.textContent = "正在检查登录状态…";
    try {
      show("profile", await request(() => api("/me")));
      status.textContent = "";
    } catch (error) {
      show(query.get("mode") === "register" ? "register" : "login");
      status.textContent = error.status === 401 ? "" : error.message;
    }
  }

  function element(tag, text) {
    const node = document.createElement(tag);
    node.textContent = text;
    return node;
  }

  async function initComments(panel) {
    const path = "/posts/" + encodeURIComponent(panel.dataset.comments) + "/comments";
    const status = panel.querySelector("[data-status]");
    const guest = panel.querySelector("[data-guest]");
    const login = panel.querySelector("[data-comment-login]");
    const form = panel.querySelector("[data-comment-form]");
    const list = panel.querySelector("[data-comment-list]");
    const template = panel.querySelector("[data-edit-template]");
    const loginURL = new URL(login.href);
    loginURL.searchParams.set("next", location.pathname + location.search + "#comments");
    login.href = loginURL.href;
    const dateFormat = new Intl.DateTimeFormat(document.documentElement.lang || "zh-CN", {
      dateStyle: "medium", timeStyle: "short"
    });

    function renderComment(comment) {
      const article = document.createElement("article");
      article.className = "myblog-comment";
      const header = document.createElement("header");
      const time = element("time", dateFormat.format(new Date(comment.editedAt || comment.createdAt)));
      time.dateTime = comment.editedAt || comment.createdAt;
      header.append(element("strong", comment.author), time);
      const body = element("p", comment.body);
      article.append(header, body);
      if (comment.canEdit) {
        const edit = element("button", "编辑");
        edit.type = "button";
        edit.className = "myblog-secondary";
        header.append(edit);
        edit.addEventListener("click", () => {
          const editor = template.content.firstElementChild.cloneNode(true);
          editor.elements.body.value = comment.body;
          const close = () => {
            editor.remove();
            body.hidden = false;
            edit.hidden = false;
            edit.focus();
          };
          editor.querySelector("[data-cancel]").addEventListener("click", close);
          action(editor, status, async (data) => {
            const updated = await api(path + "/" + encodeURIComponent(comment.id), "PATCH", data);
            const replacement = renderComment(updated);
            article.replaceWith(replacement);
            replacement.querySelector("button")?.focus();
            status.textContent = "评论已更新。";
          });
          body.hidden = true;
          edit.hidden = true;
          article.append(editor);
          editor.elements.body.focus();
        });
      }
      return article;
    }

    action(form, status, async (data) => {
      try {
        const comment = await api(path, "POST", data);
        list.querySelector("[data-empty]")?.remove();
        list.prepend(renderComment(comment));
        form.reset();
        status.textContent = "评论已发布。";
      } catch (error) {
        if (error.status === 401) {
          guest.hidden = false;
          login.focus();
        }
        throw error;
      }
    });

    status.textContent = "正在加载评论…";
    // Public comments can load even when account lookup is unavailable.
    const profileRequest = api("/me").then(() => true, () => false);
    try {
      const { comments } = await request(() => api(path));
      if (comments.length) {
        list.replaceChildren(...comments.map(renderComment));
      } else {
        const empty = element("p", "暂无评论。");
        empty.dataset.empty = "";
        list.replaceChildren(empty);
      }
      status.textContent = "";
    } catch (error) {
      status.textContent = error.message;
      return;
    }
    const signedIn = await profileRequest;
    form.hidden = !signedIn;
    guest.hidden = signedIn;
  }

  function init() {
    const account = document.querySelector("[data-account]");
    if (account && !account.dataset.initialized) {
      account.dataset.initialized = "true";
      initAccount(account);
    }
    const comments = document.querySelector("[data-comments]");
    if (comments && !comments.dataset.initialized) {
      comments.dataset.initialized = "true";
      initComments(comments);
    }
  }

  init();
  document.addEventListener("pjax:complete", init);
})();
