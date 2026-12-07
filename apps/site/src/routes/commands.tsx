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
import { CLI_COMMANDS, fetchCommandsCatalog, type CLICommand, type CommandCategory } from "../data/catalog";

export const Route = createFileRoute("/commands")({
  component: CommandsPage,
});

const CATEGORIES: Array<"All" | CommandCategory> = ["All", "Auth", "Inspect", "Wi-Fi", "Devices", "Network", "System"];

const columnHelper = createColumnHelper<CLICommand>();

function CommandsPage() {
  const { data: commands = CLI_COMMANDS } = useQuery({
    queryKey: ["cli-commands"],
    queryFn: fetchCommandsCatalog,
    initialData: CLI_COMMANDS,
  });

  const [category, setCategory] = useState<"All" | CommandCategory>("All");
  const [globalFilter, setGlobalFilter] = useState("");
  const [sorting, setSorting] = useState<SortingState>([]);

  const filteredByCategory = useMemo(() => {
    if (category === "All") return commands;
    return commands.filter((c) => c.category === category);
  }, [commands, category]);

  const columns = useMemo(
    () => [
      columnHelper.accessor("command", {
        header: "Command",
        cell: (info) => <code className="whitespace-nowrap font-mono text-[13px] font-medium text-ink">{info.getValue()}</code>,
      }),
      columnHelper.accessor("category", {
        header: "Group",
        cell: (info) => (
          <span className="inline-flex rounded-full bg-surface-2 px-2.5 py-0.5 text-xs text-ink-muted">
            {info.getValue()}
          </span>
        ),
      }),
      columnHelper.accessor("mode", {
        header: "Type",
        cell: (info) => {
          const isRead = info.getValue() === "read";
          return (
            <span className="inline-flex items-center gap-1.5 font-mono text-xs text-ink-muted">
              <span className={isRead ? "h-1.5 w-1.5 rounded-full bg-success" : "h-1.5 w-1.5 rounded-full bg-primary"} />
              {info.getValue()}
            </span>
          );
        },
      }),
      columnHelper.accessor("summary", {
        header: "Behavior",
        enableSorting: false,
        cell: (info) => <span className="text-sm text-ink-subtle">{info.getValue()}</span>,
      }),
      columnHelper.display({
        id: "flags",
        header: "Flags",
        cell: ({ row }) => (
          <div className="flex flex-wrap gap-1 font-mono text-[11px] text-ink-subtle">
            {row.original.supportsJSON && (
              <span className="rounded border border-hairline bg-surface-2 px-1.5 py-0.5">--json</span>
            )}
            {row.original.supportsDryRun && (
              <span className="rounded border border-hairline bg-surface-2 px-1.5 py-0.5">--dry-run</span>
            )}
          </div>
        ),
      }),
      columnHelper.display({
        id: "example",
        header: "Example",
        cell: ({ row }) => (
          <div className="flex items-center justify-end gap-2">
            <code className="hidden max-w-[260px] truncate font-mono text-xs text-ink-subtle xl:inline">
              {row.original.example}
            </code>
            <CopyButton text={row.original.example} compact />
          </div>
        ),
      }),
    ],
    [],
  );

  const table = useReactTable({
    data: filteredByCategory,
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
          <p className="eyebrow mb-2">CLI REFERENCE · TANSTACK TABLE</p>
          <h1 className="display-md text-ink">Commands</h1>
        </div>

        <div className="relative w-full max-w-sm">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-ink-tertiary" />
          <input
            type="search"
            value={globalFilter}
            onChange={(e) => setGlobalFilter(e.target.value)}
            placeholder="Filter commands, flags, or descriptions..."
            aria-label="Filter commands"
            className="field-input w-full pl-9"
          />
        </div>
      </div>

      <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Command categories">
          {CATEGORIES.map((cat) => {
            const active = category === cat;
            return (
              <button
                key={cat}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => setCategory(cat)}
                className={
                  active
                    ? "rounded-full bg-surface-2 px-3.5 py-1.5 text-sm font-medium text-ink"
                    : "rounded-full px-3.5 py-1.5 text-sm text-ink-subtle transition-colors hover:text-ink"
                }
              >
                {cat}
              </button>
            );
          })}
        </div>
        <span className="font-mono text-xs text-ink-subtle">
          {table.getRowModel().rows.length} / {commands.length} commands
        </span>
      </div>

      <div className="panel-surface overflow-x-auto rounded-xl">
        <table className="w-full min-w-[760px] border-collapse text-left">
          <thead>
            {table.getHeaderGroups().map((hg) => (
              <tr key={hg.id} className="border-b border-hairline bg-surface-2 text-xs font-medium text-ink-subtle">
                {hg.headers.map((header) => {
                  const canSort = header.column.getCanSort();
                  return (
                    <th key={header.id} className="px-4 py-3">
                      {canSort ? (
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
                  );
                })}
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
            {table.getRowModel().rows.length === 0 && (
              <tr>
                <td colSpan={columns.length} className="px-4 py-10 text-center text-sm text-ink-subtle">
                  No commands match your filter.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
