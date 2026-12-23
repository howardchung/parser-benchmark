import React, { useMemo, useState } from 'react';
import { Search, CheckCircle2, AlertCircle } from 'lucide-react';
import type { BenchmarkReport, ParityMetricRow } from '../types/benchmark';

interface ParityViewProps {
  report: BenchmarkReport;
  selectedReplayId: string;
  onSelectReplay: (id: string) => void;
}

type Category = 'all' | ParityMetricRow['category'];

const CATEGORIES: { id: Category; label: string }[] = [
  { id: 'all', label: 'All Metrics' },
  { id: 'top', label: 'Match & Adv' },
  { id: 'timeseries', label: 'Time Series' },
  { id: 'logs', label: 'Event Logs' },
  { id: 'counters', label: 'Counters & Ledgers' },
];

function formatVal(val: number | string): string {
  return typeof val === 'number' ? val.toLocaleString() : val;
}

export const ParityView: React.FC<ParityViewProps> = ({
  report,
  selectedReplayId,
  onSelectReplay,
}) => {
  const [category, setCategory] = useState<Category>('all');
  const [query, setQuery] = useState('');

  const parity = report.parity[selectedReplayId] ?? Object.values(report.parity)[0];

  const filteredRows = useMemo(() => {
    const q = query.trim().toLowerCase();
    return parity.rows.filter((row) => {
      if (category !== 'all' && row.category !== category) {
        return false;
      }
      if (
        q &&
        !row.key.toLowerCase().includes(q) &&
        !row.label.toLowerCase().includes(q)
      ) {
        return false;
      }
      return true;
    });
  }, [parity, category, query]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
            4-Way /blob Output Parity Verification
          </h1>
          <p className="mt-1 text-sm text-zinc-600">
            Aggregated <span className="font-mono text-xs text-zinc-800">CreateParsedDataBlob</span> comparison across Rust (<span className="font-mono text-xs">blukai/haste</span>), Rust (<span className="font-mono text-xs">source2-demo</span>), Go 1.27.5 (<span className="font-mono text-xs">manta</span>), and Java (<span className="font-mono text-xs">clarity</span>)
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-1 rounded-lg bg-zinc-200/70 p-1 self-start lg:self-auto">
          {report.replays.map((r) => (
            <button
              key={r.id}
              type="button"
              onClick={() => onSelectReplay(r.id)}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                r.id === selectedReplayId
                  ? 'bg-white text-zinc-900 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              Match {r.id} ({report.parity[r.id].metrics_matched}/{report.parity[r.id].metrics_total} exact)
            </button>
          ))}
        </div>
      </div>

      {/* Summary strip */}
      <div className="grid grid-cols-1 gap-px overflow-hidden rounded-lg border border-zinc-200 bg-zinc-200 sm:grid-cols-3">
        <div className="bg-white p-4">
          <div className="text-xs font-medium text-zinc-500">Headline /blob Metrics</div>
          <div className="mt-1.5 flex items-baseline gap-2">
            <span className="font-mono text-2xl font-semibold text-emerald-700 tabular-nums">
              {parity.metrics_matched} / {parity.metrics_total}
            </span>
            <span className="text-xs text-zinc-500">({parity.metric_parity_pct.toFixed(1)}% 4-way match)</span>
          </div>
        </div>

        <div className="bg-white p-4">
          <div className="text-xs font-medium text-zinc-500">Deep 630-Field Structural Parity</div>
          <div className="mt-1.5 flex flex-wrap items-baseline gap-x-2.5 gap-y-1 font-mono text-xs tabular-nums">
            <span className="text-rose-700 font-semibold">
              Haste {parity.haste_exact_fields}/{parity.total_blob_fields} ({parity.haste_field_parity_pct}%)
            </span>
            <span className="text-zinc-300">·</span>
            <span className="text-orange-700 font-semibold">
              s2d {parity.rust_exact_fields}/{parity.total_blob_fields} ({parity.rust_field_parity_pct}%)
            </span>
            <span className="text-zinc-300">·</span>
            <span className="text-emerald-700 font-semibold">
              Go {parity.go_exact_fields}/{parity.total_blob_fields} ({parity.go_field_parity_pct}%)
            </span>
          </div>
        </div>

        <div className="bg-white p-4">
          <div className="text-xs font-medium text-zinc-500">Serialized /blob Payload Bytes</div>
          <div className="mt-1.5 flex flex-wrap items-baseline gap-x-2 gap-y-1 font-mono text-xs tabular-nums text-zinc-700">
            <span>Haste: <strong className="text-zinc-900">{parity.haste_blob_bytes.toLocaleString()} B</strong></span>
            <span className="text-zinc-300">·</span>
            <span>s2d: <strong className="text-zinc-900">{parity.rust_blob_bytes.toLocaleString()} B</strong></span>
            <span className="text-zinc-300">·</span>
            <span>Java: <strong className="text-zinc-900">{parity.java_blob_bytes.toLocaleString()} B</strong></span>
            <span className="text-zinc-300">·</span>
            <span>Go: <strong className="text-zinc-900">{parity.go_blob_bytes.toLocaleString()} B</strong></span>
          </div>
        </div>
      </div>

      {/* Filter bar */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-1 rounded-lg bg-zinc-200/70 p-1">
          {CATEGORIES.map((c) => (
            <button
              key={c.id}
              type="button"
              onClick={() => setCategory(c.id)}
              className={`whitespace-nowrap shrink-0 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                category === c.id
                  ? 'bg-white text-zinc-900 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              {c.label}
            </button>
          ))}
        </div>

        <div className="relative w-full sm:w-72">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-400" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Filter metric or JSON key..."
            className="w-full rounded-md border border-zinc-200 bg-white py-1.5 pl-8 pr-3 text-xs text-zinc-900 placeholder:text-zinc-400 focus:border-zinc-400 focus:outline-none"
          />
        </div>
      </div>

      {/* 4-way table */}
      <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-zinc-200 bg-zinc-50 text-zinc-500">
              <tr>
                <th className="px-5 py-3 font-medium">Blob Metric</th>
                <th className="px-4 py-3 text-right font-medium text-rose-700">Rust (haste)</th>
                <th className="px-4 py-3 text-right font-medium text-orange-700">Rust (source2-demo)</th>
                <th className="px-4 py-3 text-right font-medium text-emerald-700">Go 1.27.5 (manta)</th>
                <th className="px-4 py-3 text-right font-medium text-amber-700">Java (clarity)</th>
                <th className="px-5 py-3 text-right font-medium">4-Way Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100 font-mono tabular-nums">
              {filteredRows.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-5 py-10 text-center font-sans text-zinc-500">
                    No metrics match &ldquo;{query}&rdquo;.
                  </td>
                </tr>
              ) : (
                filteredRows.map((row) => (
                  <tr key={row.key} className="hover:bg-zinc-50">
                    <td className="px-5 py-3 font-sans">
                      <div className="font-medium text-zinc-900">{row.label}</div>
                      <div className="font-mono text-[11px] text-zinc-400">{row.key}</div>
                    </td>
                    <td className="px-4 py-3 text-right text-zinc-900">{formatVal(row.haste)}</td>
                    <td className="px-4 py-3 text-right text-zinc-900">{formatVal(row.rust)}</td>
                    <td className="px-4 py-3 text-right text-zinc-900">{formatVal(row.go)}</td>
                    <td className="px-4 py-3 text-right text-zinc-600">{formatVal(row.java)}</td>
                    <td className="px-5 py-3 text-right font-sans">
                      {row.exact_match ? (
                        <span className="inline-flex items-center gap-1 text-emerald-700 font-medium">
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          Exact Match
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 text-amber-700 font-medium">
                          <AlertCircle className="h-3.5 w-3.5" />
                          Diff
                        </span>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Deep field diff explanation */}
      <section className="rounded-lg border border-zinc-200 bg-white p-5">
        <h2 className="text-sm font-semibold text-zinc-900">
          Deep 630-Field Comparison Notes (Match {selectedReplayId})
        </h2>
        <p className="mt-1.5 text-sm leading-relaxed text-zinc-600">
          Beyond the 31 headline metrics (100% identical across all four engines), our validator compares every top-level key and all 60+ per-player fields across all 10 slots ({parity.total_blob_fields} fields total). In <span className="font-mono text-xs text-zinc-800">blukai/haste</span>, ward log differences are solely because upstream <span className="font-mono text-xs text-zinc-800">haste</span> discards entity serial bits in <span className="font-mono text-xs text-zinc-800">ehandle</span> (every ward coordinate, timestamp, owner, and killer matches 100%); its slightly smaller byte size ({parity.haste_blob_bytes.toLocaleString()} B) comes from shorter 3-digit entity indices in those ward logs. Remaining <span className="font-mono text-xs text-zinc-800">source2-demo</span> / Go diffs are strictly ±1-second tick-boundary ordering on a handful of log entries.
        </p>
        <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-3 text-xs">
          <div className="rounded-md border border-zinc-200 bg-zinc-50 p-3.5">
            <div className="font-medium text-rose-800">
              Rust (haste) differing groups ({parity.haste_differing_fields.length})
            </div>
            <div className="mt-1.5 font-mono text-zinc-600">
              {parity.haste_differing_fields.length > 0
                ? parity.haste_differing_fields.join(', ')
                : 'None — 100% exact'}
            </div>
          </div>
          <div className="rounded-md border border-zinc-200 bg-zinc-50 p-3.5">
            <div className="font-medium text-orange-800">
              Rust (source2-demo) differing groups ({parity.rust_differing_fields.length})
            </div>
            <div className="mt-1.5 font-mono text-zinc-600">
              {parity.rust_differing_fields.length > 0
                ? parity.rust_differing_fields.join(', ')
                : 'None — 100% exact'}
            </div>
          </div>
          <div className="rounded-md border border-zinc-200 bg-zinc-50 p-3.5">
            <div className="font-medium text-emerald-800">
              Go (manta) differing groups ({parity.go_differing_fields.length})
            </div>
            <div className="mt-1.5 font-mono text-zinc-600">
              {parity.go_differing_fields.length > 0
                ? parity.go_differing_fields.join(', ')
                : 'None — 100% exact'}
            </div>
          </div>
        </div>
      </section>
    </div>
  );
};
