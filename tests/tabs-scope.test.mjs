import assert from "node:assert/strict";
import test from "node:test";
import {
  collectModulePages,
  isRedundantModuleTooltip,
  moduleForPath,
  normalizeTabPath,
  scopeTabVisibility,
  tabScopeStyles,
} from "../public/admin/ext/tabs-scope.js";

const menu = [
  {
    name: "workspace.projects",
    type: "page",
    path: "/workspace/projects",
    module: { name: "workspace", label: "Workspace" },
    group: { name: "workspace", label: "Workspace" },
  },
  {
    name: "workspace.tasks",
    type: "page",
    path: "/workspace/tasks",
    module: { name: "workspace", label: "Workspace" },
  },
  {
    name: "analytics.reports",
    type: "page",
    path: "/analytics/reports",
    module: { name: "analytics", label: "Analytics" },
    group: { name: "analytics.setup", label: "Reports" },
  },
  {
    name: "system.dashboard",
    type: "page",
    path: "/",
    module: { name: "system.dashboard", label: "Overview" },
  },
];

test("normalizeTabPath strips basename, query and trailing slash", () => {
  assert.equal(normalizeTabPath("/admin/workspace/projects?status=active#top", "/admin"), "/workspace/projects");
  assert.equal(normalizeTabPath("/admin", "/admin"), "/");
  assert.equal(normalizeTabPath("https://example.com/admin/analytics/reports/", "/admin"), "/analytics/reports");
  assert.equal(normalizeTabPath("/workspace//projects/", ""), "/workspace/projects");
});

test("collectModulePages reads flat dual navigation and nested navigation", () => {
  const flat = collectModulePages(menu, "/admin");
  assert.equal(moduleForPath(flat, "/admin/workspace/projects", "/admin"), "workspace");
  assert.equal(moduleForPath(flat, "/admin/analytics/reports", "/admin"), "analytics");

  const nested = collectModulePages(
    [
      {
        name: "workspace",
        type: "directory",
        children: [{ name: "workspace.projects", type: "page", path: "/workspace/projects" }],
      },
      {
        name: "analytics",
        type: "directory",
        children: [
          {
            name: "analytics.setup",
            type: "directory",
            children: [{ name: "analytics.reports", type: "page", path: "/analytics/reports" }],
          },
        ],
      },
    ],
    "/admin"
  );
  assert.equal(moduleForPath(nested, "/workspace/projects", "/admin"), "workspace");
  assert.equal(moduleForPath(nested, "/analytics/reports", "/admin"), "analytics");
});

test("moduleForPath resolves detail pages by shared prefix and leaves unknown pages unscoped", () => {
  const pages = collectModulePages(menu, "/admin");
  assert.equal(moduleForPath(pages, "/workspace/projects/create", "/admin"), "workspace");
  assert.equal(moduleForPath(pages, "/analytics/reports/monthly/1", "/admin"), "analytics");
  assert.equal(moduleForPath(pages, "/", "/admin"), "system.dashboard");
  assert.equal(moduleForPath(pages, "/profile", "/admin"), null);
  assert.equal(moduleForPath(pages, "/workspace/unlisted", "/admin"), null);
});

test("the most specific complete page path wins for detail routes", () => {
  const pages = [
    { path: "/projects", module: "workspace" },
    { path: "/projects/reports", module: "analytics" },
  ];
  assert.equal(moduleForPath(pages, "/projects/reports/monthly"), "analytics");
  assert.equal(moduleForPath(pages, "/projects/reports-old"), "workspace");
  assert.equal(moduleForPath(pages, "/projects-old"), null);
});

test("only hidden tabs are targeted in the strip and overflow menu", () => {
  const styles = tabScopeStyles([true, false, true]);
  assert.match(styles, /admin-tabs"\] > \.lumi-shell-tab:nth-child\(2\)/);
  assert.match(styles, /admin-tabs-overflow-menu"\] > button\[role="menuitem"\]:nth-child\(2\)/);
  assert.doesNotMatch(styles, /nth-child\([13]\)/);
  assert.equal(tabScopeStyles([true, true]), "");
});

test("scopeTabVisibility keeps only tabs under the current top-level menu", () => {
  const pages = collectModulePages(menu, "/admin");
  const tabs = [
    { key: "/", path: "/" },
    { key: "/workspace/projects", path: "/workspace/projects" },
    { key: "/analytics/reports", path: "/analytics/reports" },
    { key: "/profile", path: "/profile" },
  ];
  assert.deepEqual(scopeTabVisibility(tabs, "/workspace/projects", pages, "/admin"), [
    true,
    true,
    false,
    true,
  ]);
  assert.deepEqual(scopeTabVisibility(tabs, "/", pages, "/admin"), [true, false, false, true]);
  assert.deepEqual(scopeTabVisibility(tabs, "/unknown", pages, "/admin"), [
    true,
    true,
    true,
    true,
  ]);
  assert.deepEqual(scopeTabVisibility(tabs, "/workspace/projects", pages, "/admin", "/workspace/projects"), [
    false,
    true,
    false,
    true,
  ]);
});

test("module tooltip hides only while module labels show that module name", () => {
  const labels = new Set(["Overview", "Extensions"]);
  assert.equal(isRedundantModuleTooltip(true, "Extensions", labels), true);
  assert.equal(isRedundantModuleTooltip(false, "Extensions", labels), false);
  assert.equal(isRedundantModuleTooltip(true, "Switch theme", labels), false);
  assert.equal(isRedundantModuleTooltip(true, "Extensions", new Set()), false);
});
