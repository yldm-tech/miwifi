import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  getFilteredRowModel,
  getSortedRowModel,
  useReactTable,
  type SortingState,
} from "@tanstack/react-table";
import { ArrowUpDown, Search } from "lucide-react";
import { useMemo, useState } from "react";
import { CopyButton } from "../components/CopyButton";
import { fetchLuCIEndpoints, LUCI_ENDPOINTS, type LuCIEndpoint } from "../data/catalog";

export const Route = createFileRoute("/api")({
  component: APIPage,
});

const columnHelper = createColumnHelper<LuCIEndpoint>();

function APIPage() {
  const { data: endpoints = LUCI_ENDPOINTS } = useQuery({
    queryKey: ["luci-endpoints"],
    queryFn: fetchLuCIEndpoints,
    initialData: LUCI_ENDPOINTS,
  });

  const [methodFilter, setMethodFilter] = useState<"ALL" | "GET" | "POST">("ALL");
  const [globalFilter, setGlobalFilter] = useState("");
  const [sorting, setSorting] = useState<SortingState>([]);

  const filtered = useMemo(() => {
    if (methodFilter === "ALL") return endpoints;
    return endpoints.filter((e) => e.method === methodFilter);
  }, [endpoints, methodFilter]);

  const columns = useMemo(
    () => [
      columnHelper.accessor("method", {
        header: "方法",
        cell: (info) => (
          <span
            className={
              info.getValue() === "GET"
                ? "inline-flex rounded border border-hairline bg-surface-2 px-2 py-0.5 font-mono text-xs text-success"
                : "inline-flex rounded border border-hairline bg-surface-2 px-2 py-0.5 font-mono text-xs text-primary-hover"
            }
          >
            {info.getValue()}
          </span>
        ),
      }),
      columnHelper.accessor("path", {
        header: "LuCI 接口路径",
        cell: (info) => <code className="whitespace-nowrap font-mono text-[13px] text-ink">{info.getValue()}</code>,
      }),
      columnHelper.accessor("auth", {
        header: "鉴权",
        cell: (info) => (
          <span className="whitespace-nowrap rounded-full bg-surface-2 px-2.5 py-0.5 text-[11px] text-ink-muted">
            {info.getValue() === "public" ? "公开" : "stok"}
          </span>
        ),
      }),
      columnHelper.accessor("sdkMethod", {
        header: "Go SDK 方法",
        cell: (info) => <code className="font-mono text-xs text-ink-muted">{info.getValue()}</code>,
      }),
      columnHelper.accessor("purpose", {
        header: "用途",
        enableSorting: false,
        cell: (info) => <span className="text-sm text-ink-subtle">{info.getValue()}</span>,
      }),
      columnHelper.display({
        id: "call",
        header: "",
        cell: ({ row }) => {
          const clean = row.original.path.replace(/^\/api\//, "");
          const cmd =
            row.original.method === "POST" ? `miwifi api --method POST ${clean}` : `miwifi api ${clean}`;
          return <CopyButton text={cmd} label="CLI" compact />;
        },
      }),
    ],
    [],
  );

  const table = useReactTable({
    data: filtered,
    columns,
    state: { globalFilter, sorting },
    onGlobalFilterChange: setGlobalFilter,
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getSortedRowModel: getSortedRowModel(),
  });

  return (
    <div className="mx-auto max-w-[1280px] px-6 py-14">
      <div className="mb-8 flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <p className="eyebrow mb-2">MIWIFI LUCI 协议 · TANSTACK QUERY &amp; TABLE</p>
          <h1 className="display-md text-ink">LuCI API 映射</h1>
        </div>

        <div className="relative w-full max-w-sm">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-tertiary" />
          <input
            type="search"
            value={globalFilter}
            onChange={(e) => setGlobalFilter(e.target.value)}
            placeholder="搜索接口路径、SDK 方法或用途..."
            aria-label="搜索接口"
            className="field-input w-full pl-9"
          />
        </div>
      </div>

      <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div className="flex gap-1.5" role="tablist" aria-label="HTTP 方法筛选">
          {(["ALL", "GET", "POST"] as const).map((m) => (
            <button
              key={m}
              type="button"
              role="tab"
              aria-selected={methodFilter === m}
              onClick={() => setMethodFilter(m)}
              className={
                methodFilter === m
                  ? "rounded-full bg-surface-2 px-3.5 py-1.5 text-xs font-medium text-ink"
                  : "rounded-full px-3.5 py-1.5 text-xs text-ink-subtle transition-colors hover:text-ink"
              }
            >
              {m === "ALL" ? "全部" : m}
            </button>
          ))}
        </div>
        <span className="font-mono text-xs text-ink-subtle">
          基础路径：/cgi-bin/luci/;stok=&lt;token&gt;/api/...
        </span>
      </div>

      <div className="panel-surface overflow-x-auto rounded-xl">
        <table className="w-full min-w-[820px] border-collapse text-left">
          <thead>
            {table.getHeaderGroups().map((hg) => (
              <tr key={hg.id} className="border-b border-hairline bg-surface-2 text-xs font-medium text-ink-subtle">
                {hg.headers.map((header) => (
                  <th key={header.id} className="whitespace-nowrap px-4 py-3">
                    {header.column.getCanSort() ? (
                      <button
                        type="button"
                        onClick={header.column.getToggleSortingHandler()}
                        className="inline-flex items-center gap-1 hover:text-ink"
                      >
                        {flexRender(header.column.columnDef.header, header.getContext())}
                        <ArrowUpDown className="h-3 w-3 text-ink-tertiary" />
                      </button>
                    ) : (
                      flexRender(header.column.columnDef.header, header.getContext())
                    )}
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody className="divide-y divide-hairline/80">
            {table.getRowModel().rows.map((row) => (
              <tr key={row.id} className="transition-colors hover:bg-surface-2/60">
                {row.getVisibleCells().map((cell) => (
                  <td key={cell.id} className="px-4 py-3.5 align-middle">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
