import { useForm } from "@tanstack/react-form";
import { createFileRoute } from "@tanstack/react-router";
import { Terminal } from "lucide-react";
import { CopyButton } from "../components/CopyButton";

export const Route = createFileRoute("/builder")({
  component: BuilderPage,
});

type ActionKind = "wifi-set" | "nat-add" | "dhcp-bind" | "devices-limit";

interface BuilderValues {
  host: string;
  action: ActionKind;
  dryRun: boolean;
  yes: boolean;
  // wifi set
  band: "2g" | "5g" | "all";
  ssid: string;
  channel: string;
  bandwidth: string;
  txpwr: "" | "min" | "mid" | "max";
  // nat add
  natName: string;
  proto: "tcp" | "udp" | "both";
  lanIP: string;
  sport: string;
  dport: string;
  // dhcp bind
  mac: string;
  deviceName: string;
  // devices limit
  target: string;
  upKB: string;
  downKB: string;
}

const IPV4_RE = /^(?:(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)\.){3}(?:25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)$/;
const MAC_RE = /^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$/;

function shellQuote(v: string): string {
  if (/^[A-Za-z0-9_.:/-]+$/.test(v)) return v;
  return `'${v.replace(/'/g, `'\\''`)}'`;
}

function buildCommand(v: BuilderValues): string {
  const parts: string[] = ["miwifi"];
  const host = v.host.trim();
  if (host && host !== "http://192.168.31.1") {
    parts.push("--host", shellQuote(host));
  }

  switch (v.action) {
    case "wifi-set": {
      parts.push("wifi", "set", "--band", v.band);
      if (v.ssid.trim()) parts.push("--ssid", shellQuote(v.ssid.trim()));
      if (v.channel.trim()) parts.push("--channel", v.channel.trim());
      if (v.bandwidth.trim()) parts.push("--bandwidth", v.bandwidth.trim());
      if (v.txpwr) parts.push("--txpwr", v.txpwr);
      break;
    }
    case "nat-add": {
      parts.push(
        "nat",
        "add",
        "--name",
        shellQuote(v.natName.trim() || "service"),
        "--proto",
        v.proto,
        "--ip",
        v.lanIP.trim() || "192.168.31.10",
        "--sport",
        v.sport.trim() || "2222",
        "--dport",
        v.dport.trim() || "22",
      );
      break;
    }
    case "dhcp-bind": {
      parts.push(
        "dhcp",
        "bind",
        "--mac",
        (v.mac.trim() || "AA:BB:CC:DD:EE:01").toUpperCase(),
        "--ip",
        v.lanIP.trim() || "192.168.31.50",
      );
      if (v.deviceName.trim()) parts.push("--name", shellQuote(v.deviceName.trim()));
      break;
    }
    case "devices-limit": {
      parts.push(
        "devices",
        "limit",
        shellQuote(v.target.trim() || "workstation"),
        "--up",
        v.upKB.trim() || "500",
        "--down",
        v.downKB.trim() || "2000",
      );
      break;
    }
  }

  if (v.dryRun) {
    parts.push("--dry-run");
  } else if (v.yes) {
    parts.push("--yes");
  }
  return parts.join(" ");
}

const ACTIONS: Array<{ id: ActionKind; label: string }> = [
  { id: "wifi-set", label: "wifi set" },
  { id: "nat-add", label: "nat add" },
  { id: "dhcp-bind", label: "dhcp bind" },
  { id: "devices-limit", label: "devices limit" },
];

function BuilderPage() {
  const form = useForm({
    defaultValues: {
      host: "http://192.168.31.1",
      action: "wifi-set",
      dryRun: true,
      yes: false,
      band: "5g",
      ssid: "",
      channel: "36",
      bandwidth: "80",
      txpwr: "max",
      natName: "ssh",
      proto: "tcp",
      lanIP: "192.168.31.50",
      sport: "2222",
      dport: "22",
      mac: "AA:BB:CC:DD:EE:01",
      deviceName: "nas",
      target: "workstation",
      upKB: "500",
      downKB: "2000",
    } as BuilderValues,
  });

  return (
    <div className="mx-auto max-w-[1280px] px-6 py-14">
      <div className="mb-8">
        <p className="eyebrow mb-2">INTERACTIVE COMPOSER · TANSTACK FORM</p>
        <h1 className="display-md text-ink">Command Builder</h1>
      </div>

      <form.Subscribe selector={(s) => s.values}>
        {(values) => {
          const generated = buildCommand(values);
          return (
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
              <div className="panel-surface rounded-2xl p-6 lg:col-span-7">
                <div className="mb-6 flex flex-wrap gap-1.5" role="tablist" aria-label="Action type">
                  {ACTIONS.map((a) => {
                    const active = values.action === a.id;
                    return (
                      <button
                        key={a.id}
                        type="button"
                        role="tab"
                        aria-selected={active}
                        onClick={() => form.setFieldValue("action", a.id)}
                        className={
                          active
                            ? "rounded-full bg-surface-2 px-3.5 py-1.5 font-mono text-xs font-medium text-ink"
                            : "rounded-full px-3.5 py-1.5 font-mono text-xs text-ink-subtle transition-colors hover:text-ink"
                        }
                      >
                        {a.label}
                      </button>
                    );
                  })}
                </div>

                <div className="space-y-4">
                  <form.Field name="host">
                    {(field) => (
                      <label className="block">
                        <span className="mb-1.5 block text-xs font-medium text-ink-muted">Router Host</span>
                        <input
                          type="text"
                          value={field.state.value}
                          onChange={(e) => field.handleChange(e.target.value)}
                          className="field-input w-full font-mono"
                          placeholder="http://192.168.31.1"
                        />
                      </label>
                    )}
                  </form.Field>

                  {values.action === "wifi-set" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <form.Field name="band">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Band</span>
                            <select
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value as BuilderValues["band"])}
                              className="field-input w-full"
                            >
                              <option value="2g">2.4G (2g)</option>
                              <option value="5g">5G (5g)</option>
                              <option value="all">Both (all)</option>
                            </select>
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="txpwr">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Transmit Power</span>
                            <select
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value as BuilderValues["txpwr"])}
                              className="field-input w-full"
                            >
                              <option value="">Keep current</option>
                              <option value="min">min</option>
                              <option value="mid">mid</option>
                              <option value="max">max</option>
                            </select>
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="ssid">
                        {(field) => (
                          <label className="block sm:col-span-2">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">SSID (optional)</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              placeholder="Leave blank to preserve current SSID"
                              className="field-input w-full"
                            />
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="channel">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Channel (0 = auto)</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="bandwidth">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Bandwidth (MHz)</span>
                            <select
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            >
                              <option value="">Keep current</option>
                              <option value="0">0 (auto)</option>
                              <option value="20">20</option>
                              <option value="40">40</option>
                              <option value="80">80</option>
                              <option value="160">160</option>
                            </select>
                          </label>
                        )}
                      </form.Field>
                    </div>
                  )}

                  {values.action === "nat-add" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <form.Field name="natName">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Rule Name</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full"
                            />
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="proto">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Protocol</span>
                            <select
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value as BuilderValues["proto"])}
                              className="field-input w-full"
                            >
                              <option value="tcp">TCP</option>
                              <option value="udp">UDP</option>
                              <option value="both">TCP + UDP</option>
                            </select>
                          </label>
                        )}
                      </form.Field>

                      <form.Field
                        name="lanIP"
                        validators={{
                          onChange: ({ value }) => (IPV4_RE.test(value.trim()) ? undefined : "Enter a valid IPv4 address"),
                        }}
                      >
                        {(field) => (
                          <label className="block sm:col-span-2">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Target LAN IPv4</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                            {field.state.meta.errors[0] && (
                              <span className="mt-1 block text-xs text-primary-hover">{field.state.meta.errors[0]}</span>
                            )}
                          </label>
                        )}
                      </form.Field>

                      <form.Field
                        name="sport"
                        validators={{
                          onChange: ({ value }) => {
                            const n = Number(value);
                            return Number.isInteger(n) && n >= 1 && n <= 65535 ? undefined : "Port must be 1–65535";
                          },
                        }}
                      >
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">External Port (--sport)</span>
                            <input
                              type="number"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                            {field.state.meta.errors[0] && (
                              <span className="mt-1 block text-xs text-primary-hover">{field.state.meta.errors[0]}</span>
                            )}
                          </label>
                        )}
                      </form.Field>

                      <form.Field
                        name="dport"
                        validators={{
                          onChange: ({ value }) => {
                            const n = Number(value);
                            return Number.isInteger(n) && n >= 1 && n <= 65535 ? undefined : "Port must be 1–65535";
                          },
                        }}
                      >
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Internal Port (--dport)</span>
                            <input
                              type="number"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                            {field.state.meta.errors[0] && (
                              <span className="mt-1 block text-xs text-primary-hover">{field.state.meta.errors[0]}</span>
                            )}
                          </label>
                        )}
                      </form.Field>
                    </div>
                  )}

                  {values.action === "dhcp-bind" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <form.Field
                        name="mac"
                        validators={{
                          onChange: ({ value }) => (MAC_RE.test(value.trim()) ? undefined : "Format: AA:BB:CC:DD:EE:FF"),
                        }}
                      >
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Client MAC</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                            {field.state.meta.errors[0] && (
                              <span className="mt-1 block text-xs text-primary-hover">{field.state.meta.errors[0]}</span>
                            )}
                          </label>
                        )}
                      </form.Field>

                      <form.Field
                        name="lanIP"
                        validators={{
                          onChange: ({ value }) => (IPV4_RE.test(value.trim()) ? undefined : "Enter a valid IPv4 address"),
                        }}
                      >
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Reserved IPv4</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                            {field.state.meta.errors[0] && (
                              <span className="mt-1 block text-xs text-primary-hover">{field.state.meta.errors[0]}</span>
                            )}
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="deviceName">
                        {(field) => (
                          <label className="block sm:col-span-2">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Device Name</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full"
                            />
                          </label>
                        )}
                      </form.Field>
                    </div>
                  )}

                  {values.action === "devices-limit" && (
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <form.Field name="target">
                        {(field) => (
                          <label className="block sm:col-span-2">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Target (Name, IP, or MAC)</span>
                            <input
                              type="text"
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="upKB">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Max Upload (KB/s)</span>
                            <input
                              type="number"
                              min={0}
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                          </label>
                        )}
                      </form.Field>

                      <form.Field name="downKB">
                        {(field) => (
                          <label className="block">
                            <span className="mb-1.5 block text-xs font-medium text-ink-muted">Max Download (KB/s)</span>
                            <input
                              type="number"
                              min={0}
                              value={field.state.value}
                              onChange={(e) => field.handleChange(e.target.value)}
                              className="field-input w-full font-mono"
                            />
                          </label>
                        )}
                      </form.Field>
                    </div>
                  )}

                  <div className="flex flex-wrap items-center gap-6 border-t border-hairline pt-4">
                    <form.Field name="dryRun">
                      {(field) => (
                        <label className="inline-flex cursor-pointer items-center gap-2 text-sm text-ink-muted">
                          <input
                            type="checkbox"
                            checked={field.state.value}
                            onChange={(e) => field.handleChange(e.target.checked)}
                            className="h-4 w-4 accent-primary"
                          />
                          <span>Preview only (--dry-run)</span>
                        </label>
                      )}
                    </form.Field>

                    {!values.dryRun && (
                      <form.Field name="yes">
                        {(field) => (
                          <label className="inline-flex cursor-pointer items-center gap-2 text-sm text-ink-muted">
                            <input
                              type="checkbox"
                              checked={field.state.value}
                              onChange={(e) => field.handleChange(e.target.checked)}
                              className="h-4 w-4 accent-primary"
                            />
                            <span>Skip prompt (--yes)</span>
                          </label>
                        )}
                      </form.Field>
                    )}
                  </div>
                </div>
              </div>

              <div className="lg:col-span-5">
                <div className="panel-surface sticky top-20 overflow-hidden rounded-2xl">
                  <div className="flex items-center justify-between border-b border-hairline bg-surface-2 px-4 py-3">
                    <div className="flex items-center gap-2">
                      <Terminal className="h-4 w-4 text-primary" />
                      <span className="font-mono text-xs text-ink-muted">Generated Command</span>
                    </div>
                    <CopyButton text={generated} compact />
                  </div>
                  <pre className="whitespace-pre-wrap break-words bg-canvas/50 p-5 font-mono text-[13px] leading-relaxed text-ink">
                    <code>
                      <span className="mr-2 text-primary">$</span>
                      {generated}
                    </code>
                  </pre>
                  <div className="border-t border-hairline px-4 py-3 text-xs text-ink-subtle">
                    {values.dryRun
                      ? "Dry-run prints the exact merged payload without touching router state."
                      : "Applying Wi-Fi or firewall changes may briefly interrupt active connections."}
                  </div>
                </div>
              </div>
            </div>
          );
        }}
      </form.Subscribe>
    </div>
  );
}
