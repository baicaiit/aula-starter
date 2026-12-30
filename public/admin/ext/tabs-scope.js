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
      pages.push({ path: normalizeTabPath(item.path, basename), module });
    }
  };
  walk(menu, undefined);
  return pages;
}

export function moduleForPath(pages, path, basename = "") {
  const target = normalizeTabPath(path, basename);
  let best = null;
  for (const page of pages) {
    if (page.path === target) {
      return page.module;
    }
    if (page.path !== "/" && target.startsWith(`${page.path}/`) &&
        (!best || page.path.length > best.path.length)) {
      best = page;
    }
  }
  return best?.module ?? null;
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

// Lumi renders both lists in shell.tabs.items order. CSS also applies to the
// overflow menu when it mounts later, without observing the entire document.
export function tabScopeStyles(visibility) {
  return visibility.flatMap((visible, index) => visible ? [] : [
    `[data-testid="admin-tabs"] > .lumi-shell-tab:nth-child(${index + 1}),` +
    `[data-testid="admin-tabs-overflow-menu"] > button[role="menuitem"]:nth-child(${index + 1})` +
    `{display:none!important}`,
  ]).join("\n");
}

function hideDuplicateTooltips(rail) {
  if (!rail) return;
  // Only suppress a portal linked to a labelled module, not another control
  // that happens to have the same text.
  const observer = new MutationObserver((records) => {
    for (const { target } of records) {
      const link = target.querySelector("a.lumi-shell-module");
      const id = target.getAttribute("aria-describedby");
      if (!link || !id) continue;
      const tooltip = document.getElementById(id);
      if (isRedundantModuleTooltip(rail.hasAttribute("data-labels"), tooltip?.textContent, [link.ariaLabel])) {
        const popup = tooltip.closest('[data-slot="tooltip"]');
        if (popup) popup.style.display = "none";
      }
    }
  });
  observer.observe(rail, { subtree: true, attributeFilter: ["aria-describedby"] });
  return () => observer.disconnect();
}

export function tabScopeExtension({ React, admin, ui }, context, labels) {
  const panel = context.panel.panel;
  const storageKey = `${panel.shellStorageKey || "lumi:aula:shell"}:tabsScope`;
  const h = React.createElement;

  function TabScope() {
    const shell = admin.useShellChrome();
    // Newer shells handle the preference, tab commands and tooltips natively.
    return "canFollowMenu" in shell.tabs ? null : h(LegacyTabScope, { shell });
  }

  function LegacyTabScope({ shell }) {
    const id = React.useId();
    const row = React.useRef(null);
    const [enabled, setEnabled] = React.useState(() => {
      try {
        return localStorage.getItem(storageKey) === "true";
      } catch {
        return false;
      }
    });
    function toggle(next) {
      setEnabled(next);
      try {
        if (next) localStorage.setItem(storageKey, "true");
        else localStorage.removeItem(storageKey);
      } catch {
        // The switch still works when persistent storage is disabled.
      }
    }
    React.useEffect(() => {
      function sync(event) {
        if (event.key === storageKey || event.key === null) setEnabled(event.newValue === "true");
      }
      window.addEventListener("storage", sync);
      return () => window.removeEventListener("storage", sync);
    }, []);

    // The shell has a header slot but no account-menu slot. Keep the switch
    // React-owned and restore it to the slot before unmounting.
    React.useLayoutEffect(() => {
      const node = row.current;
      const host = node.parentElement;
      const root = host.closest("[data-lumi-shell]");
      const menu = root?.querySelector('[data-testid="admin-account"] + [role="menu"]');
      const anchor = menu?.querySelector(':scope > div > button[data-slot="switch"]') ||
        menu?.querySelector(".lumi-shell-width");
      if (!anchor) return;
      anchor.parentElement.after(node);
      return () => host.append(node);
    }, [shell.app.layout]);
    React.useEffect(() => {
      if (shell.display.moduleLabels) {
        return hideDuplicateTooltips(document.querySelector(".lumi-shell-dual-rail[data-labels]"));
      }
    }, [shell.app.layout, shell.display.moduleLabels]);

    const pages = React.useMemo(() => collectModulePages(shell.menu), [shell.menu]);
    const tabs = shell.tabs.items;
    const home = tabs.find((tab) => !tab.closable && !tab.locked);
    const styles = enabled && shell.tabs.enabled
      ? tabScopeStyles(scopeTabVisibility(tabs, shell.active.pathname, pages, "", home?.path))
      : "";
    const label = String(shell.locale.value).startsWith("zh") ? labels.zh : labels.en;
    return h("div", { hidden: true },
      h("style", null, styles),
      h("div", { ref: row, className: "flex min-h-9 items-center justify-between gap-2 px-2 text-label" },
        h("label", { htmlFor: id, className: "cursor-pointer" }, label),
        h(ui.LumiSwitch, { id, value: enabled, onChange: toggle, ariaLabel: label }),
      ),
    );
  }
  return { headerEnd: h(TabScope) };
}
