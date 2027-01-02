import { tabScopeExtension } from "./tabs-scope.js";
import en from "./locales/en-US.json" with { type: "json" };
import zh from "./locales/zh-CN.json" with { type: "json" };

function ensureFaviconLink() {
  if (document.querySelector('link[rel="icon"]')) {
    return;
  }
  const link = document.createElement("link");
  link.rel = "icon";
  link.href = "/favicon.ico";
  document.head.appendChild(link);
}

export default (runtime, context) => {
  if (typeof document === "undefined") {
    return {};
  }
  ensureFaviconLink();
  return tabScopeExtension(runtime, context, { en: en.tabsScope, zh: zh.tabsScope });
};
