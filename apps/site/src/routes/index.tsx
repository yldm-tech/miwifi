import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight, KeyRound, Layers, ShieldCheck, Terminal, Wifi, Wrench } from "lucide-react";
import { CopyButton } from "../components/CopyButton";
import { Reveal } from "../components/Reveal";
import { TerminalShowcase } from "../components/TerminalShowcase";

export const Route = createFileRoute("/")({
  component: HomePage,
});

const INSTALL_CMD = "git clone https://github.com/yldm-tech/miwifi && cd miwifi && make install";

const SDK_SNIPPET = `package main

import (
	"context"
	"fmt"
	"github.com/yldm-tech/miwifi/packages/miwifi"
)

func main() {
	c := miwifi.NewClient("http://192.168.31.1", "")
	_, _ = c.Login(context.Background(), "admin-password")
	st, _ := c.Status(context.Background())
	fmt.Printf("%s 在线设备: %d/%d\\n", st.Hardware.Platform, st.Count.Online, st.Count.All)
}`;

const FEATURES = [
  {
    icon: Terminal,
    title: "零依赖 Go 单二进制",
    body: "纯标准库实现 HTTP 与 SHA1/SHA256 挑战认证，所有查询命令均支持 --json 便于脚本与自动化编排。",
  },
  {
    icon: KeyRound,
    title: "钥匙串自动续期",
    body: "macOS 钥匙串安全存储管理密码，本地 0600 缓存 stok，遇到 401 时自动重登刷新，告别手动复制 token。",
  },
  {
    icon: ShieldCheck,
    title: "安全预览与增量提交",
    body: "wifi set 先拉取现网配置再合并改动，保留另一频段与未改动参数；全部写入命令均支持 --dry-run 预览。",
  },
  {
    icon: Wifi,
    title: "双频射频与 Mesh 拓扑",
    body: "一站查看与调整 2.4G/5G 信道、频宽、功率、双频合一、Wi-Fi 6（ax）以及 Mesh 子节点信号状态。",
  },
  {
    icon: Wrench,
    title: "按名称与 IP 操作终端",
    body: "封禁外网、恢复访问或设置 QoS 限速时直接传入设备名、IPv4 或 MAC，自动解析目标设备。",
  },
  {
    icon: Layers,
    title: "可复用 Go Monorepo",
    body: "packages/miwifi 将 LuCI 客户端与配置层独立封装，桌面应用、常驻服务和脚本均可以直接引用。",
  },
];

function HomePage() {
  return (
    <div className="mx-auto max-w-[1280px] px-6 pb-24">
      <section className="pb-16 pt-16 sm:pt-24">
        <div className="max-w-4xl">
          <p className="eyebrow animate-hero-rise mb-4" style={{ animationDelay: "0ms" }}>
            小米路由器 · GO 命令行与 SDK
          </p>
          <h1 className="display-xl animate-hero-rise text-ink" style={{ animationDelay: "60ms" }}>
            用命令行管理小米路由器。
          </h1>
          <p
            className="animate-hero-rise mt-6 max-w-2xl text-lg leading-relaxed text-ink-muted"
            style={{ animationDelay: "120ms" }}
          >
            零依赖 Go 命令行工具与可复用 LuCI 客户端库，快速查看 WAN、双频 Wi-Fi、Mesh 拓扑、DHCP 静态绑定与端口转发。
          </p>

          <div className="animate-hero-rise mt-8 flex flex-wrap items-center gap-3" style={{ animationDelay: "180ms" }}>
            <Link to="/commands/" className="btn-primary group inline-flex min-h-10 items-center gap-2">
              <span>浏览命令</span>
              <ArrowRight className="h-4 w-4 transition-transform duration-150 group-hover:translate-x-0.5" />
            </Link>
            <Link to="/builder/" className="btn-secondary inline-flex min-h-10 items-center gap-2">
              <span>命令生成器</span>
            </Link>
            <Link to="/api/" className="btn-secondary inline-flex min-h-10 items-center gap-2">
              <span>LuCI API 映射</span>
            </Link>
          </div>

          <div
            className="animate-hero-rise mt-8 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-hairline bg-surface-1/90 px-4 py-3 backdrop-blur-sm"
            style={{ animationDelay: "240ms" }}
          >
            <code className="overflow-x-auto font-mono text-[13px] text-ink-muted">
              <span className="mr-2 text-primary">$</span>
              {INSTALL_CMD}
            </code>
            <CopyButton text={INSTALL_CMD} compact />
          </div>
        </div>

        <div className="animate-hero-rise mt-12" style={{ animationDelay: "300ms" }}>
          <TerminalShowcase />
        </div>
      </section>

      <section className="border-t border-hairline py-20">
        <Reveal>
          <div className="mb-10 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <p className="eyebrow mb-2">核心能力</p>
              <h2 className="display-md text-ink">专为日常局域网运维打磨。</h2>
            </div>
            <span className="font-mono text-xs text-ink-subtle">21 条 CLI 子命令 · 25 个 LuCI 接口</span>
          </div>
        </Reveal>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          {FEATURES.map((f, idx) => {
            const Icon = f.icon;
            return (
              <Reveal key={f.title} delay={idx * 55}>
                <div className="panel-surface feature-card-interactive group h-full rounded-xl p-6">
                  <div className="mb-4 flex h-9 w-9 items-center justify-center rounded-lg border border-hairline bg-surface-2 text-primary transition-colors duration-200 group-hover:border-primary/40 group-hover:bg-surface-3">
                    <Icon className="h-4 w-4" />
                  </div>
                  <h3 className="text-[18px] font-medium tracking-tight text-ink">{f.title}</h3>
                  <p className="mt-2 text-sm leading-relaxed text-ink-subtle">{f.body}</p>
                </div>
              </Reveal>
            );
          })}
        </div>
      </section>

      <section className="border-t border-hairline py-20">
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-12">
          <Reveal className="lg:col-span-5">
            <p className="eyebrow mb-2">MONOREPO 架构</p>
            <h2 className="display-md text-ink">一套客户端，服务所有端。</h2>
            <p className="mt-4 text-sm leading-relaxed text-ink-subtle">
              多模块 Go Workspace 将核心协议与钥匙串封装独立在 packages/miwifi 中，与命令行及官网解耦，后续扩展桌面或移动客户端可直接复用。
            </p>

            <div className="mt-6 space-y-2.5 font-mono text-xs">
              <div className="panel-surface feature-card-interactive flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">packages/miwifi</span>
                <span className="font-sans text-ink-subtle">LuCI 客户端与钥匙串配置</span>
              </div>
              <div className="panel-surface feature-card-interactive flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">apps/cli</span>
                <span className="font-sans text-ink-subtle">miwifi 命令行程序</span>
              </div>
              <div className="panel-surface feature-card-interactive flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">apps/site</span>
                <span className="font-sans text-ink-subtle">TanStack Start 文档与生成器</span>
              </div>
            </div>
          </Reveal>

          <Reveal delay={100} className="lg:col-span-7">
            <div className="panel-surface terminal-top-sheen overflow-hidden rounded-2xl">
              <div className="flex items-center justify-between border-b border-hairline bg-surface-2 px-4 py-3">
                <span className="font-mono text-xs text-ink-muted">packages/miwifi — Go SDK 示例</span>
                <CopyButton text={SDK_SNIPPET} compact />
              </div>
              <pre className="overflow-x-auto bg-canvas/55 p-5 font-mono text-[13px] leading-[1.6] text-ink-muted">
                <code>{SDK_SNIPPET}</code>
              </pre>
            </div>
          </Reveal>
        </div>
      </section>

      <Reveal>
        <section className="panel-surface terminal-top-sheen rounded-2xl p-8 sm:p-12">
          <div className="flex flex-col items-start justify-between gap-6 sm:flex-row sm:items-center">
            <div>
              <h2 className="text-[26px] font-semibold tracking-tight text-ink">
                先校验参数，再执行路由器变更。
              </h2>
              <p className="mt-2 text-sm text-ink-subtle">
                使用基于 TanStack Form 构建的命令生成器，实时校验 Wi-Fi、DHCP、QoS 与 NAT 参数，默认开启 --dry-run 预览。
              </p>
            </div>
            <Link to="/builder/" className="btn-primary group inline-flex min-h-10 shrink-0 items-center gap-2">
              <span>前往生成器</span>
              <ArrowRight className="h-4 w-4 transition-transform duration-150 group-hover:translate-x-0.5" />
            </Link>
          </div>
        </section>
      </Reveal>
    </div>
  );
}
