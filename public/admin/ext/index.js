import { startTabScope } from "./tabs-scope.js";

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
  startTabScope(context);
  return {};
};
