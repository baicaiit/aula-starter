const HIDDEN_ATTRIBUTE = "data-tabs-scope-hidden";
const ROW_ATTRIBUTE = "data-tabs-scope-row";
const STYLE_ID = "admin-tabs-scope-style";
const UI_STYLE_ID = "admin-tabs-scope-ui-style";
const TAB_STRIP_SELECTOR = '[data-testid="admin-tabs"]';
const TAB_OVERFLOW_SELECTOR = '[data-testid="admin-tabs-overflow-menu"]';
const TAB_ITEM_SELECTOR = ".lumi-shell-tab";
const MANIFEST_PATH = /\/manifest\.json$/;
const MODULE_LABEL_TEXTS = new Set(["显示功能名称", "Show module names"]);

export function normalizeTabPath(raw, basename = "") {
  let path = String(raw ?? "").trim();
  if (!path) {
    return "/";
  }
  try {
    if (/^[a-z][a-z0-9+.-]*:/i.test(path)) {
      path = new URL(path).pathname;
    }
  } catch {
    // Keep the raw path when it is not a valid absolute URL.
  }
  path = path.split(/[?#]/, 1)[0] || "/";
  path = path.replace(/\/{2,}/g, "/");
  if (!path.startsWith("/")) {
    path = `/${path}`;
  }
  const base = normalizeBase(basename);
  if (base && (path === base || path.startsWith(`${base}/`))) {
    path = path.slice(base.length) || "/";
  }
  if (path.length > 1) {
    path = path.replace(/\/+$/, "") || "/";
  }
  return path;
}

function normalizeBase(basename) {
  let base = String(basename ?? "").trim().split(/[?#]/, 1)[0];
  if (!base || base === "/") {
    return "";
  }
  if (!base.startsWith("/")) {
    base = `/${base}`;
  }
  base = base.replace(/\/{2,}/g, "/").replace(/\/+$/, "");
  return base === "/" ? "" : base;
}

function moduleNameOf(module) {
  if (typeof module === "string") {
    return module;
  }
  return module && typeof module.name === "string" ? module.name : "";
}

export function collectModulePages(menu, basename = "") {
  const pages = [];
  const walk = (items, inheritedModule) => {
    if (!Array.isArray(items)) {
      return;
    }
    for (const item of items) {
      if (!item || typeof item !== "object") {
        continue;
      }
      const moduleName = moduleNameOf(item.module) || inheritedModule;
      if (item.type === "directory") {
        walk(item.children, moduleName || item.name);
        continue;
      }
      if (typeof item.path !== "string" || !item.path) {
        continue;
      }
      const module = moduleName || item.name;
      if (!module) {
        continue;
      }
      pages.push({ path: normalizeTabPath(item.path, basename), module, order: pages.length });
    }
  };
  walk(menu, undefined);
  return pages;
}

export function moduleForPath(pages, path, basename = "") {
  const target = normalizeTabPath(path, basename);
  const exact = pages.find((page) => page.path === target);
  if (exact) {
    return exact.module;
  }
  if (target === "/") {
    return null;
  }
  const targetSegments = target.split("/").filter(Boolean);
  let best = null;
  for (const page of pages) {
    const segments = page.path.split("/").filter(Boolean);
    let shared = 0;
    while (
      shared < targetSegments.length &&
      shared < segments.length &&
      targetSegments[shared] === segments[shared]
    ) {
      shared += 1;
    }
    if (shared === 0) {
      continue;
    }
    if (
      !best ||
      shared > best.shared ||
      (shared === best.shared && segments.length > best.length) ||
      (shared === best.shared && segments.length === best.length && page.order < best.order)
    ) {
      best = { shared, length: segments.length, page };
    }
  }
  return best ? best.page.module : null;
}

// scopeTabVisibility returns one flag per tab. Tabs outside the current
// top-level menu are hidden; the home tab and tabs without a menu match stay
// visible, and an unresolvable current page leaves every tab visible.
export function scopeTabVisibility(tabs, currentPath, pages, basename = "", homePath = "/") {
  const currentModule = moduleForPath(pages, currentPath, basename);
  if (!currentModule) {
    return tabs.map(() => true);
  }
  const home = normalizeTabPath(homePath, basename);
  return tabs.map((tab) => {
    if (normalizeTabPath(tab.path, basename) === home) {
      return true;
    }
    const module = moduleForPath(pages, tab.path, basename);
    return !module || module === currentModule;
  });
}

export function isRedundantModuleTooltip(labelsOn, tooltipText, moduleLabels) {
  if (!labelsOn) {
    return false;
  }
  const text = String(tooltipText || "").trim();
  if (!text) {
    return false;
  }
  const labels = moduleLabels instanceof Set ? moduleLabels : new Set(moduleLabels || []);
  return [...labels].some((label) => String(label || "").trim() === text);
}

function tabScopeLabel(locale) {
  return String(locale || "").toLowerCase().startsWith("zh")
    ? "标签跟随菜单"
    : "Tabs follow menu";
}

function requestURL(input) {
  try {
    const raw = typeof input === "string" ? input : input instanceof URL ? input.href : input?.url;
    if (!raw) {
      return null;
    }
    return new URL(raw, window.location.href);
  } catch {
    return null;
  }
}

function setHidden(element, hidden) {
  if (hidden) {
    if (element.getAttribute(HIDDEN_ATTRIBUTE) !== "true") {
      element.setAttribute(HIDDEN_ATTRIBUTE, "true");
    }
    return;
  }
  if (element.hasAttribute(HIDDEN_ATTRIBUTE)) {
    element.removeAttribute(HIDDEN_ATTRIBUTE);
  }
}

function detectShellStorageKey() {
  try {
    const key = Object.keys(localStorage).find(
      (name) => name.startsWith("lumi:") && name.endsWith(":shell:preferences")
    );
    if (key) {
      return key.slice(0, -":preferences".length);
    }
  } catch {
    // Storage may be unavailable in privacy modes.
  }
  return "";
}

export function resolveShellStorageKey(context) {
  const panel = context?.panel?.panel ?? context?.panel;
  return (
    panel?.shellStorageKey ||
    context?.config?.panels?.shellStorageKey ||
    detectShellStorageKey() ||
    "lumi:aula:shell"
  );
}

function ensureStyles() {
  if (!document.getElementById(STYLE_ID)) {
    const style = document.createElement("style");
    style.id = STYLE_ID;
    style.textContent = `[${HIDDEN_ATTRIBUTE}="true"]{display:none !important;}`;
    document.head.appendChild(style);
  }
  if (document.getElementById(UI_STYLE_ID)) {
    return;
  }
  const style = document.createElement("style");
  style.id = UI_STYLE_ID;
  style.textContent = `
.tabs-scope-switch { position: relative; display: inline-flex; align-items: center; width: 32px; height: 18.4px; flex-shrink: 0; padding: 0; border: 1px solid transparent; border-radius: 9999px; background: var(--input); transition: background-color .15s ease; }
.tabs-scope-switch[aria-checked="true"] { background: var(--brand); }
.tabs-scope-switch > span { pointer-events: none; display: block; width: 16px; height: 16px; border-radius: 9999px; background: var(--background); transition: transform .15s ease; transform: translateX(0); }
.tabs-scope-switch[aria-checked="true"] > span { transform: translateX(calc(100% - 2px)); }
[data-theme="dark"] .tabs-scope-switch > span { background: var(--foreground); }
[data-theme="dark"] .tabs-scope-switch[aria-checked="true"] > span { background: var(--brand-foreground); }
.tabs-scope-switch:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }
`;
  document.head.appendChild(style);
}

export function startTabScope(context = {}) {
  if (typeof window === "undefined" || typeof document === "undefined") {
    return;
  }
  const basename = context?.config?.basename || "/admin";
  const storageKey = `${resolveShellStorageKey(context)}:tabsScope`;
  let enabled = false;
  try {
    enabled = localStorage.getItem(storageKey) === "true";
  } catch {
    enabled = false;
  }
  let pages = [];
  let homePath = "/";
  let pending = false;
  let toggleSequence = 0;

  const accountMenus = () =>
    [...document.querySelectorAll("details")]
      .filter((details) => details.querySelector(':scope > summary[data-testid="admin-account"]'))
      .map((details) =>
        [...details.children].find(
          (child) => child.tagName === "DIV" && child.getAttribute("role") === "menu"
        )
      )
      .filter(Boolean);

  const findModuleLabelsRow = (menu) => {
    const rows = [...menu.children].filter(
      (child) => child.tagName === "DIV" && !child.hasAttribute(ROW_ATTRIBUTE)
    );
    for (const row of rows) {
      const label = row.querySelector(":scope > label");
      if (
        label &&
        MODULE_LABEL_TEXTS.has((label.textContent || "").trim()) &&
        row.querySelector('button[data-slot="switch"]')
      ) {
        return row;
      }
    }
    return null;
  };

  const createToggleRow = () => {
    toggleSequence += 1;
    const id = `admin-tabs-scope-${toggleSequence}`;
    const row = document.createElement("div");
    row.className = "flex min-h-9 items-center justify-between gap-2 px-2 text-label";
    row.setAttribute(ROW_ATTRIBUTE, "true");
    const label = document.createElement("label");
    label.className = "cursor-pointer";
    label.htmlFor = id;
    const button = document.createElement("button");
    button.type = "button";
    button.id = id;
    button.className = "tabs-scope-switch";
    button.setAttribute("role", "switch");
    const thumb = document.createElement("span");
    thumb.setAttribute("aria-hidden", "true");
    button.appendChild(thumb);
    button.addEventListener("click", () => {
      setEnabled(!enabled);
    });
    row.append(label, button);
    return row;
  };

  const syncToggleRows = () => {
    const text = tabScopeLabel(document.documentElement.lang);
    for (const menu of accountMenus()) {
      let row = [...menu.children].find((child) => child.hasAttribute?.(ROW_ATTRIBUTE));
      if (!row) {
        row = createToggleRow();
        const anchor = findModuleLabelsRow(menu);
        if (anchor) {
          anchor.after(row);
        } else {
          const dividers = [...menu.children].filter(
            (child) => child.tagName === "DIV" && (child.className || "").includes("h-px")
          );
          const divider = dividers.at(-1);
          if (divider) {
            divider.before(row);
          } else {
            menu.append(row);
          }
        }
      }
      const label = row.querySelector("label");
      if (label && label.textContent !== text) {
        label.textContent = text;
      }
      const button = row.querySelector('[role="switch"]');
      if (button) {
        button.setAttribute("aria-checked", enabled ? "true" : "false");
        button.setAttribute("aria-label", text);
      }
    }
  };

  const apply = () => {
    const strip = document.querySelector(TAB_STRIP_SELECTOR);
    if (!strip) {
      return;
    }
    const tabElements = [...strip.querySelectorAll(TAB_ITEM_SELECTOR)];
    if (tabElements.length === 0) {
      return;
    }
    const tabs = tabElements.map((element) => {
      const link = element.querySelector("a[href]");
      let path = "";
      if (link) {
        path = requestURL(link.getAttribute("href"))?.pathname || "";
      }
      return { element, path };
    });
    const visibility =
      enabled && pages.length
        ? scopeTabVisibility(tabs, window.location.pathname, pages, basename, homePath)
        : tabs.map(() => true);
    tabs.forEach((tab, index) => setHidden(tab.element, !visibility[index]));

    const overflow = document.querySelector(TAB_OVERFLOW_SELECTOR);
    if (overflow) {
      const buttons = [...overflow.querySelectorAll('button[role="menuitem"]')];
      if (buttons.length === tabs.length) {
        buttons.forEach((button, index) => setHidden(button, !visibility[index]));
      }
    }
  };

  const syncModuleTooltips = () => {
    const rail = document.querySelector("[data-labels]");
    const labelsOn = Boolean(rail);
    const moduleLabels = new Set(
      rail
        ? [...rail.querySelectorAll('a[data-testid^="module-"]')].map((link) =>
            (link.getAttribute("aria-label") || "").trim()
          )
        : []
    );
    for (const tooltip of document.querySelectorAll('[data-slot="tooltip"], [role="tooltip"]')) {
      const text = (tooltip.textContent || "").trim();
      let redundant = isRedundantModuleTooltip(labelsOn, text, moduleLabels);
      if (!redundant && labelsOn && tooltip.id && typeof CSS !== "undefined" && CSS.escape) {
        const trigger = document.querySelector(
          `[aria-describedby~="${CSS.escape(tooltip.id)}"]`
        );
        redundant = Boolean(trigger?.querySelector('a[data-testid^="module-"]'));
      }
      setHidden(tooltip, redundant);
    }
  };

  const syncUI = () => {
    syncModuleTooltips();
    syncToggleRows();
    apply();
  };

  const scheduleSync = () => {
    if (pending) {
      return;
    }
    pending = true;
    const run = () => {
      pending = false;
      syncUI();
    };
    if (typeof window.requestAnimationFrame === "function") {
      window.requestAnimationFrame(run);
    } else {
      window.setTimeout(run, 16);
    }
  };

  const scheduleApply = scheduleSync;

  const setEnabled = (next) => {
    enabled = Boolean(next);
    try {
      if (enabled) {
        localStorage.setItem(storageKey, "true");
      } else {
        localStorage.removeItem(storageKey);
      }
    } catch {
      // Keep the in-memory state when storage is unavailable.
    }
    syncToggleRows();
    apply();
  };

  const watchManifest = () => {
    const originalFetch = window.fetch;
    if (typeof originalFetch !== "function" || originalFetch.__tabsScopeWatched) {
      return;
    }
    const wrapped = function (input, init) {
      const request = originalFetch.apply(this, arguments);
      const url = requestURL(input);
      if (url && url.origin === window.location.origin && MANIFEST_PATH.test(url.pathname)) {
        Promise.resolve(request)
          .then((response) => {
            if (!response?.ok) {
              return;
            }
            response
              .clone()
              .json()
              .then((manifest) => {
                pages = collectModulePages(manifest?.menu, basename);
                homePath = manifest?.app?.home || "/";
                scheduleApply();
              })
              .catch(() => {});
          })
          .catch(() => {});
      }
      return request;
    };
    wrapped.__tabsScopeWatched = true;
    window.fetch = wrapped;
  };

  ensureStyles();
  watchManifest();

  const observer = new MutationObserver((records) => {
    const relevant = records.some(
      (record) => !(record.type === "attributes" && record.attributeName === HIDDEN_ATTRIBUTE)
    );
    if (relevant) {
      scheduleSync();
    }
  });
  observer.observe(document.documentElement, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ["data-current", "data-active", "aria-current", "lang", "data-labels", "data-state"],
  });
  window.addEventListener("popstate", scheduleApply);
  document.addEventListener("pointerover", scheduleSync, true);
  document.addEventListener("focusin", scheduleSync, true);
  window.addEventListener("storage", (event) => {
    if (event.key !== storageKey) {
      return;
    }
    enabled = event.newValue === "true";
    syncUI();
  });
  syncUI();
}
