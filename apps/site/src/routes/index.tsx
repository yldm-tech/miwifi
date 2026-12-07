import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight, KeyRound, Layers, ShieldCheck, Terminal, Wifi, Wrench } from "lucide-react";
import { CopyButton } from "../components/CopyButton";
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
	fmt.Printf("%s online: %d/%d\\n", st.Hardware.Platform, st.Count.Online, st.Count.All)
}`;

const FEATURES = [
  {
    icon: Terminal,
    title: "Zero-dependency Go binary",
    body: "Standard library HTTP, SHA1/SHA256 challenge auth, and structured --json output across every read command.",
  },
  {
    icon: KeyRound,
    title: "Keychain session renewal",
    body: "Stores admin credentials in macOS Keychain, caches stok with 0600 permissions, and silently re-authenticates on 401.",
  },
  {
    icon: ShieldCheck,
    title: "Safe dry-run mutations",
    body: "wifi set merges patches over the live band baseline so untouched fields stay intact; every write supports --dry-run.",
  },
  {
    icon: Wifi,
    title: "Full radio & Mesh control",
    body: "Inspect 2.4G/5G channels, bandwidth, txpwr, Smart Connect, Wi-Fi 6 (ax), and Mesh leaf node signal metrics.",
  },
  {
    icon: Wrench,
    title: "Name-resolved client ops",
    body: "Block WAN, restore access, or set QoS speed ceilings by MAC, IPv4, or friendly device name without hunting tables.",
  },
  {
    icon: Layers,
    title: "Reusable Go monorepo",
    body: "packages/miwifi isolates the LuCI client from apps/cli so desktop apps, daemons, and scripts import it directly.",
  },
];

function HomePage() {
  return (
    <div className="mx-auto max-w-[1280px] px-6 pb-24">
      {/* Hero */}
      <section className="pb-16 pt-16 sm:pt-24">
        <div className="max-w-3xl">
          <p className="eyebrow mb-4">XIAOMI MIWIFI · GO CLI &amp; SDK</p>
          <h1 className="display-xl text-ink">
            Manage Xiaomi routers from your terminal.
          </h1>
          <p className="mt-6 max-w-2xl text-lg leading-relaxed text-ink-muted">
            Inspect WAN, Wi-Fi, Mesh topology, DHCP leases, and NAT rules with a single zero-dependency Go binary and an importable LuCI client library.
          </p>

          <div className="mt-8 flex flex-wrap items-center gap-3">
            <Link to="/commands/" className="btn-primary inline-flex min-h-10 items-center gap-2">
              <span>Browse Commands</span>
              <ArrowRight className="h-4 w-4" />
            </Link>
            <Link to="/builder/" className="btn-secondary inline-flex min-h-10 items-center gap-2">
              <span>Command Builder</span>
            </Link>
            <Link to="/api/" className="btn-secondary inline-flex min-h-10 items-center gap-2">
              <span>LuCI API Map</span>
            </Link>
          </div>

          <div className="mt-8 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-hairline bg-surface-1 px-4 py-3">
            <code className="overflow-x-auto font-mono text-[13px] text-ink-muted">
              <span className="mr-2 text-primary">$</span>
              {INSTALL_CMD}
            </code>
            <CopyButton text={INSTALL_CMD} compact />
          </div>
        </div>

        <div className="mt-12">
          <TerminalShowcase />
        </div>
      </section>

      {/* Capabilities grid */}
      <section className="border-t border-hairline py-20">
        <div className="mb-10 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <p className="eyebrow mb-2">CAPABILITIES</p>
            <h2 className="display-md text-ink">Built for daily network inspection.</h2>
          </div>
          <span className="font-mono text-xs text-ink-subtle">21 CLI subcommands · 25 LuCI endpoints</span>
        </div>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          {FEATURES.map((f) => {
            const Icon = f.icon;
            return (
              <div key={f.title} className="panel-surface rounded-xl p-6">
                <div className="mb-4 flex h-9 w-9 items-center justify-center rounded-lg border border-hairline bg-surface-2 text-primary">
                  <Icon className="h-4 w-4" />
                </div>
                <h3 className="text-[18px] font-medium tracking-tight text-ink">{f.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-ink-subtle">{f.body}</p>
              </div>
            );
          })}
        </div>
      </section>

      {/* Monorepo & Go SDK */}
      <section className="border-t border-hairline py-20">
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-12">
          <div className="lg:col-span-5">
            <p className="eyebrow mb-2">MONOREPO ARCHITECTURE</p>
            <h2 className="display-md text-ink">One client package, every surface.</h2>
            <p className="mt-4 text-sm leading-relaxed text-ink-subtle">
              Multi-module Go workspace keeps the LuCI transport and Keychain config package clean and zero-dependency while hosting the CLI and TanStack web docs side by side.
            </p>

            <div className="mt-6 space-y-2.5 font-mono text-xs">
              <div className="panel-surface flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">packages/miwifi</span>
                <span className="text-ink-subtle">LuCI client + config/Keychain</span>
              </div>
              <div className="panel-surface flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">apps/cli</span>
                <span className="text-ink-subtle">miwifi binary &amp; subcommands</span>
              </div>
              <div className="panel-surface flex items-center justify-between rounded-lg px-3.5 py-2.5">
                <span className="text-ink">apps/site</span>
                <span className="text-ink-subtle">TanStack Start docs &amp; builder</span>
              </div>
            </div>
          </div>

          <div className="lg:col-span-7">
            <div className="panel-surface overflow-hidden rounded-2xl">
              <div className="flex items-center justify-between border-b border-hairline bg-surface-2 px-4 py-3">
                <span className="font-mono text-xs text-ink-muted">packages/miwifi — Go SDK</span>
                <CopyButton text={SDK_SNIPPET} compact />
              </div>
              <pre className="overflow-x-auto bg-canvas/40 p-5 font-mono text-[13px] leading-[1.6] text-ink-muted">
                <code>{SDK_SNIPPET}</code>
              </pre>
            </div>
          </div>
        </div>
      </section>

      {/* Closing CTA */}
      <section className="panel-surface rounded-2xl p-8 sm:p-12">
        <div className="flex flex-col items-start justify-between gap-6 sm:flex-row sm:items-center">
          <div>
            <h2 className="text-[28px] font-semibold tracking-tight text-ink">
              Compose router commands safely before running them.
            </h2>
            <p className="mt-2 text-sm text-ink-subtle">
              Use the TanStack Form builder to validate Wi-Fi, DHCP, QoS, and NAT flags with --dry-run enabled by default.
            </p>
          </div>
          <Link to="/builder/" className="btn-primary inline-flex min-h-10 shrink-0 items-center gap-2">
            <span>Launch Builder</span>
            <ArrowRight className="h-4 w-4" />
          </Link>
        </div>
      </section>
    </div>
  );
}
