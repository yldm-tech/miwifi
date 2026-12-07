import { createRouter } from "@tanstack/react-router";
import { routeTree } from "./routeTree.gen";

function normalizeBasepath(raw: string | undefined): string {
  const trimmed = (raw ?? "/").trim();
  if (!trimmed || trimmed === "/") return "/";
  return `/${trimmed.replace(/^\/+|\/+$/g, "")}`;
}

export function getRouter() {
  return createRouter({
    routeTree,
    basepath: normalizeBasepath(import.meta.env.BASE_URL),
    trailingSlash: "always",
    scrollRestoration: true,
    defaultPreload: "intent",
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof getRouter>;
  }
}
