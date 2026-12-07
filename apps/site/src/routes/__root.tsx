import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRootRoute, HeadContent, Link, Outlet, Scripts, useRouterState } from "@tanstack/react-router";
import { Menu, X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { BrandMark } from "../components/BrandMark";
import { NetworkBackground } from "../components/NetworkBackground";
import "../styles.css";

const BASE = import.meta.env.BASE_URL;
const SITE_URL = "https://yldm-tech.github.io/miwifi/";

const NAV_ITEMS = [
  { to: "/", label: "概览" },
  { to: "/commands/", label: "命令速查" },
  { to: "/builder/", label: "命令生成器" },
  { to: "/api/", label: "LuCI API" },
] as const;

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: "miwifi — 小米路由器命令行工具与 Go SDK" },
      {
        name: "description",
        content: "零依赖 Go 编写的小米路由器命令行管理工具与可复用 LuCI JSON API 客户端库。",
      },
      { name: "theme-color", content: "#010102" },
      { property: "og:type", content: "website" },
      { property: "og:title", content: "miwifi — 小米路由器命令行工具与 Go SDK" },
      { property: "og:description", content: "零依赖 Go 编写的小米路由器命令行管理工具与可复用 LuCI JSON API 客户端库。" },
      { property: "og:image", content: `${SITE_URL}og.png` },
      { name: "twitter:card", content: "summary_large_image" },
      { name: "twitter:image", content: `${SITE_URL}og.png` },
    ],
    links: [
      { rel: "icon", type: "image/svg+xml", href: `${BASE}favicon.svg` },
      { rel: "apple-touch-icon", sizes: "180x180", href: `${BASE}apple-touch-icon.png` },
      { rel: "preconnect", href: "https://fonts.googleapis.com" },
      { rel: "preconnect", href: "https://fonts.gstatic.com", crossOrigin: "anonymous" },
      {
        rel: "stylesheet",
        href: "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600&family=JetBrains+Mono:wght@400;500&display=swap",
      },
    ],
  }),
  shellComponent: RootDocument,
  component: RootLayout,
});

function RootDocument({ children }: { children: ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            staleTime: 60_000,
            refetchOnWindowFocus: false,
          },
        },
      }),
  );

  return (
    <html lang="zh-CN" className="dark">
      <head>
        <HeadContent />
      </head>
      <body className="min-h-screen bg-canvas text-ink antialiased">
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
        <Scripts />
      </body>
    </html>
  );
}

function RootLayout() {
  const [menuOpen, setMenuOpen] = useState(false);
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  return (
    <div className="relative isolate flex min-h-screen flex-col">
      <NetworkBackground />
      <header className="sticky top-0 z-40 h-14 border-b border-hairline bg-canvas/75 backdrop-blur-md">
        <div className="mx-auto flex h-full max-w-[1280px] items-center justify-between px-6">
          <Link to="/" className="group flex items-center gap-2.5 text-ink">
            <BrandMark className="h-7 w-7 transition-transform duration-150 group-hover:scale-105" />
            <span className="text-[15px] font-semibold tracking-tight">miwifi</span>
          </Link>

          <nav className="hidden items-center gap-1 md:flex" aria-label="主导航">
            {NAV_ITEMS.map((item) => (
              <Link
                key={item.to}
                to={item.to}
                activeOptions={{ exact: item.to === "/" }}
                activeProps={{ className: "rounded-lg bg-surface-2 px-3 py-1.5 text-sm font-medium text-ink" }}
                inactiveProps={{
                  className: "rounded-lg px-3 py-1.5 text-sm text-ink-subtle transition-colors hover:text-ink",
                }}
              >
                {item.label}
              </Link>
            ))}
          </nav>

          <div className="hidden items-center gap-2 md:flex">
            <a
              href="https://github.com/yldm-tech/miwifi"
              target="_blank"
              rel="noreferrer"
              className="btn-secondary inline-flex items-center"
            >
              GitHub
            </a>
            <Link to="/builder/" className="btn-primary inline-flex items-center">
              打开生成器
            </Link>
          </div>

          <button
            type="button"
            className="inline-flex h-10 w-10 items-center justify-center rounded-lg border border-hairline bg-surface-1 text-ink md:hidden"
            onClick={() => setMenuOpen((v) => !v)}
            aria-label="切换导航菜单"
            aria-expanded={menuOpen}
          >
            {menuOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
          </button>
        </div>

        {menuOpen && (
          <div className="border-b border-hairline bg-surface-1 px-6 py-4 md:hidden">
            <nav className="flex flex-col gap-1" aria-label="移动端导航">
              {NAV_ITEMS.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  onClick={() => setMenuOpen(false)}
                  className="rounded-lg px-3 py-2.5 text-sm font-medium text-ink-muted hover:bg-surface-2 hover:text-ink"
                >
                  {item.label}
                </Link>
              ))}
              <a
                href="https://github.com/yldm-tech/miwifi"
                target="_blank"
                rel="noreferrer"
                className="mt-2 btn-secondary text-center"
              >
                GitHub
              </a>
            </nav>
          </div>
        )}
      </header>

      <main className="relative z-10 flex-1">
        <div key={pathname} className="animate-page-enter">
          <Outlet />
        </div>
      </main>

      <footer className="relative z-10 border-t border-hairline bg-canvas/80 backdrop-blur-sm">
        <div className="mx-auto flex max-w-[1280px] flex-col gap-6 px-6 py-12 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2.5 text-xs text-ink-subtle">
            <BrandMark className="h-5 w-5" />
            <span className="font-medium text-ink-muted">miwifi</span>
            <span>·</span>
            <span>小米路由器 Go Monorepo</span>
          </div>
          <div className="flex flex-wrap items-center gap-5 text-xs text-ink-subtle">
            <Link to="/commands/" className="hover:text-ink">
              命令速查
            </Link>
            <Link to="/builder/" className="hover:text-ink">
              命令生成器
            </Link>
            <Link to="/api/" className="hover:text-ink">
              LuCI API
            </Link>
            <a
              href="https://github.com/yldm-tech/miwifi"
              target="_blank"
              rel="noreferrer"
              className="hover:text-ink"
            >
              github.com/yldm-tech/miwifi
            </a>
          </div>
        </div>
      </footer>
    </div>
  );
}
