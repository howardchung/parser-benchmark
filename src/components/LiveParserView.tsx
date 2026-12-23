import React, { useMemo, useRef, useState } from 'react';
import { Upload, Play, Loader2, Search, Copy, Check } from 'lucide-react';
import type { BenchmarkReport, LiveParseResult } from '../types/benchmark';

interface LiveParserViewProps {
  report: BenchmarkReport;
}

export const LiveParserView: React.FC<LiveParserViewProps> = ({ report }) => {
  const [engine, setEngine] = useState<'haste' | 'rust' | 'go'>('haste');
  const [format, setFormat] = useState<'blob' | 'ndjson'>('blob');
  const [mode, setMode] = useState<'stream' | 'buffer'>('stream');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<LiveParseResult | null>(null);
  const [typeFilter, setTypeFilter] = useState('');
  const [copiedBlob, setCopiedBlob] = useState(false);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const runSampleParse = async (replayId: string) => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch('/api/parse/sample', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ replayId, engine, mode, format }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || `HTTP ${res.status}`);
      }
      setResult(data as LiveParseResult);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  const handleFileUpload = async (file: File) => {
    if (file.size > 100 * 1024 * 1024) {
      setError('Replay file exceeds the 100 MiB upload limit.');
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const buf = await file.arrayBuffer();
      const qs = new URLSearchParams({ engine, mode, format }).toString();
      const res = await fetch(`/api/parse/upload?${qs}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/octet-stream' },
        body: buf,
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || `HTTP ${res.status}`);
      }
      setResult({ ...(data as LiveParseResult), source: file.name });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  const handleCopyPreview = async () => {
    if (!result?.blobPreview) return;
    try {
      await navigator.clipboard.writeText(result.blobPreview);
      setCopiedBlob(true);
      setTimeout(() => setCopiedBlob(false), 1800);
    } catch {
      // Clipboard unavailable
    }
  };

  const topEventTypes = useMemo(() => {
    if (!result?.stats.type_counts) return [];
    return Object.entries(result.stats.type_counts)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 12);
  }, [result]);

  const filteredEvents = useMemo(() => {
    if (!result) return [];
    const q = typeFilter.trim().toLowerCase();
    if (!q) return result.sampleEvents;
    return result.sampleEvents.filter((ev) => JSON.stringify(ev).toLowerCase().includes(q));
  }, [result, typeFilter]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-4 xl:flex-row xl:items-end xl:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
            Live Rust &amp; Go Replay Parser
          </h1>
          <p className="mt-1 text-sm text-zinc-600">
            Execute <span className="font-mono text-xs text-zinc-800">odota-parser-haste</span>, <span className="font-mono text-xs text-zinc-800">odota-parser-rs</span>, or Go 1.27.5 <span className="font-mono text-xs text-zinc-800">odota-parser</span> live on bundled matches or upload a <span className="font-mono text-xs">.dem</span> / <span className="font-mono text-xs">.dem.bz2</span> / <span className="font-mono text-xs">.dem.zst</span> file.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {/* Engine toggle */}
          <div className="flex items-center gap-1 rounded-lg bg-zinc-200/70 p-1">
            <button
              type="button"
              onClick={() => setEngine('haste')}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                engine === 'haste'
                  ? 'bg-white text-rose-800 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              Rust · haste
            </button>
            <button
              type="button"
              onClick={() => setEngine('rust')}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                engine === 'rust'
                  ? 'bg-white text-orange-800 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              Rust · source2-demo
            </button>
            <button
              type="button"
              onClick={() => setEngine('go')}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                engine === 'go'
                  ? 'bg-white text-emerald-800 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              Go 1.27.5 · manta
            </button>
          </div>

          {/* Output format toggle */}
          <div className="flex items-center gap-1 rounded-lg bg-zinc-200/70 p-1">
            <button
              type="button"
              onClick={() => setFormat('blob')}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                format === 'blob'
                  ? 'bg-white text-zinc-900 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              /blob JSON
            </button>
            <button
              type="button"
              onClick={() => setFormat('ndjson')}
              className={`whitespace-nowrap shrink-0 rounded-md px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                format === 'ndjson'
                  ? 'bg-white text-zinc-900 shadow-xs'
                  : 'text-zinc-600 hover:text-zinc-900'
              }`}
            >
              Raw NDJSON
            </button>
          </div>

          {/* Go reader mode toggle */}
          {engine === 'go' && (
            <div className="flex items-center gap-1 rounded-lg bg-zinc-200/70 p-1">
              <button
                type="button"
                onClick={() => setMode('stream')}
                className={`whitespace-nowrap shrink-0 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                  mode === 'stream'
                    ? 'bg-white text-zinc-900 shadow-xs'
                    : 'text-zinc-600 hover:text-zinc-900'
                }`}
              >
                Stream
              </button>
              <button
                type="button"
                onClick={() => setMode('buffer')}
                className={`whitespace-nowrap shrink-0 rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors cursor-pointer ${
                  mode === 'buffer'
                    ? 'bg-white text-zinc-900 shadow-xs'
                    : 'text-zinc-600 hover:text-zinc-900'
                }`}
              >
                Buffer
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Replay action cards */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {report.replays.map((r) => (
          <div
            key={r.id}
            className="flex flex-col justify-between rounded-lg border border-zinc-200 bg-white p-5"
          >
            <div>
              <div className="text-xs text-zinc-500">
                Bundled Replay · Patch {r.patch} · Build {r.build}
              </div>
              <div className="mt-1 text-base font-semibold text-zinc-900">Match {r.id}</div>
              <div className="mt-1 font-mono text-xs text-zinc-500 tabular-nums">
                {r.size_mb} MiB .dem · {r.duration_min}m · {r.teamfights} teamfights
              </div>
            </div>
            <button
              type="button"
              disabled={loading}
              onClick={() => runSampleParse(r.id)}
              className="mt-4 inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-md bg-zinc-900 px-3.5 py-2 text-xs font-medium text-white hover:bg-zinc-800 disabled:opacity-50 cursor-pointer"
            >
              {loading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Play className="h-3.5 w-3.5" />}
              Parse with {engine === 'haste' ? 'Haste' : engine === 'rust' ? 'source2-demo' : 'Go'} ({format})
            </button>
          </div>
        ))}

        <div className="flex flex-col justify-between rounded-lg border border-dashed border-zinc-300 bg-white p-5">
          <div>
            <div className="text-xs text-zinc-500">Custom Replay · Auto Zstd / Bzip2 Sniffing</div>
            <div className="mt-1 text-base font-semibold text-zinc-900">Upload .dem Replay</div>
            <div className="mt-1 text-xs text-zinc-500">
              Supports raw Source 2 .dem, .dem.bz2, or .dem.zst up to 100 MiB
            </div>
          </div>
          <input
            ref={fileInputRef}
            type="file"
            accept=".dem,.bz2,.zst"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) {
                handleFileUpload(file);
                e.target.value = '';
              }
            }}
          />
          <button
            type="button"
            disabled={loading}
            onClick={() => fileInputRef.current?.click()}
            className="mt-4 inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-md border border-zinc-300 bg-zinc-50 px-3.5 py-2 text-xs font-medium text-zinc-800 hover:bg-zinc-100 disabled:opacity-50 cursor-pointer"
          >
            <Upload className="h-3.5 w-3.5" />
            Choose Replay File
          </button>
        </div>
      </div>

      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">
          {error}
        </div>
      )}

      {!result && !loading && (
        <div className="rounded-lg border border-zinc-200 bg-white px-6 py-12 text-center">
          <div className="text-sm font-medium text-zinc-900">No replay parsed yet in this session</div>
          <p className="mt-1 text-xs text-zinc-500">
            Select a bundled Valve replay above or upload a local .dem file to inspect live Rust or Go parser output.
          </p>
        </div>
      )}

      {loading && (
        <div className="flex items-center justify-center gap-3 rounded-lg border border-zinc-200 bg-white px-6 py-12 text-sm text-zinc-600">
          <Loader2 className="h-4 w-4 animate-spin text-zinc-900" />
          Parsing replay through{' '}
          {engine === 'haste'
            ? 'Rust (blukai/haste)'
            : engine === 'rust'
              ? 'Rust (source2-demo)'
              : `Go 1.27.5 (${mode})`}{' '}
          in {format} mode...
        </div>
      )}

      {result && !loading && (
        <div className="space-y-6">
          {/* Telemetry summary */}
          <div className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-zinc-200 bg-zinc-200 md:grid-cols-5">
            <div className="bg-white p-4">
              <div className="text-xs text-zinc-500">Parse Duration</div>
              <div
                className={`mt-1 font-mono text-xl font-semibold tabular-nums ${
                  result.engine === 'haste'
                    ? 'text-rose-700'
                    : result.engine === 'rust'
                      ? 'text-orange-700'
                      : 'text-emerald-700'
                }`}
              >
                {result.stats.duration_ms.toFixed(1)} ms
              </div>
              <div className="mt-0.5 text-xs text-zinc-500 tabular-nums">
                Wall incl. spawn: {result.wallMs} ms
              </div>
            </div>
            <div className="bg-white p-4">
              <div className="text-xs text-zinc-500">Throughput</div>
              <div className="mt-1 font-mono text-xl font-semibold text-zinc-900 tabular-nums">
                {((result.sizeBytes / (1024 * 1024)) / Math.max(result.stats.duration_ms / 1000, 0.001)).toFixed(2)} MB/s
              </div>
              <div className="mt-0.5 text-xs text-zinc-500 tabular-nums">
                {result.engine === 'haste'
                  ? 'Rust · blukai/haste'
                  : result.engine === 'rust'
                    ? 'Rust · source2-demo'
                    : `Go 1.27.5 (${result.mode})`}
              </div>
            </div>
            <div className="bg-white p-4">
              <div className="text-xs text-zinc-500">
                {result.format === 'blob' ? '/blob JSON Size' : 'Total NDJSON Events'}
              </div>
              <div className="mt-1 font-mono text-xl font-semibold text-zinc-900 tabular-nums">
                {result.format === 'blob'
                  ? `${(result.blobBytes / 1024).toFixed(1)} KiB`
                  : result.stats.entries.toLocaleString()}
              </div>
              <div className="mt-0.5 text-xs text-zinc-500 tabular-nums">
                {result.format === 'blob'
                  ? `${result.blobBytes.toLocaleString()} B (${result.stats.entries.toLocaleString()} events)`
                  : `Epilogue: ${result.stats.epilogue_seen ? 'Verified' : 'Missing'}`}
              </div>
            </div>
            <div className="bg-white p-4">
              <div className="text-xs text-zinc-500">Game Build / Tick</div>
              <div className="mt-1 font-mono text-xl font-semibold text-zinc-900 tabular-nums">
                {result.stats.game_build}
              </div>
              <div className="mt-0.5 font-mono text-xs text-zinc-500 tabular-nums">
                Tick {result.stats.final_tick.toLocaleString()}
              </div>
            </div>
            <div className="bg-white p-4">
              <div className="text-xs text-zinc-500">Game Start Offset</div>
              <div className="mt-1 font-mono text-xl font-semibold text-zinc-900 tabular-nums">
                {result.stats.game_start_time}s
              </div>
              <div className="mt-0.5 text-xs text-zinc-500 truncate">{result.source}</div>
            </div>
          </div>

          {/* /blob structured view */}
          {result.format === 'blob' && result.blobSummary && (
            <div className="space-y-6">
              {/* Match summary strip */}
              <div className="grid grid-cols-2 gap-4 sm:grid-cols-6">
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Schema Version</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    v{result.blobSummary.version}
                  </div>
                </div>
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Curve Minutes</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    {result.blobSummary.durationMin}m
                  </div>
                </div>
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Teamfights</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    {result.blobSummary.teamfightsCount}
                  </div>
                </div>
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Objectives</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    {result.blobSummary.objectivesCount}
                  </div>
                </div>
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Chat Lines</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    {result.blobSummary.chatCount}
                  </div>
                </div>
                <div className="rounded-lg border border-zinc-200 bg-white p-4">
                  <div className="text-xs text-zinc-500">Final Gold Adv</div>
                  <div className="mt-1 font-mono text-lg font-semibold text-zinc-900 tabular-nums">
                    {result.blobSummary.radiantGoldAdv.length > 0
                      ? result.blobSummary.radiantGoldAdv[
                          result.blobSummary.radiantGoldAdv.length - 1
                        ].toLocaleString()
                      : '0'}
                  </div>
                </div>
              </div>

              {/* 10-player blob table */}
              <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
                <div className="border-b border-zinc-200 px-5 py-3.5">
                  <h2 className="text-sm font-semibold text-zinc-900">
                    10-Player Aggregated /blob Ledger
                  </h2>
                  <p className="text-xs text-zinc-500">
                    Final values extracted from <span className="font-mono">players[0..9]</span> inside the returned /blob payload
                  </p>
                </div>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs">
                    <thead className="border-b border-zinc-200 bg-zinc-50 text-zinc-500">
                      <tr>
                        <th className="px-4 py-2.5 font-medium">Slot</th>
                        <th className="px-4 py-2.5 font-medium">Team</th>
                        <th className="px-4 py-2.5 text-right font-medium">Net Worth</th>
                        <th className="px-4 py-2.5 text-right font-medium">Earned Gold</th>
                        <th className="px-4 py-2.5 text-right font-medium">XP</th>
                        <th className="px-4 py-2.5 text-right font-medium">LH / DN</th>
                        <th className="px-4 py-2.5 text-right font-medium">K / D / A</th>
                        <th className="px-4 py-2.5 text-right font-medium">Obs / Sen</th>
                        <th className="px-4 py-2.5 text-right font-medium">Purchases</th>
                        <th className="px-4 py-2.5 text-right font-medium">Actions</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100 font-mono tabular-nums">
                      {result.blobSummary.players.map((p) => (
                        <tr key={p.slot} className="hover:bg-zinc-50">
                          <td className="px-4 py-2.5 text-zinc-700">#{p.slot}</td>
                          <td className="px-4 py-2.5 font-sans">
                            <span
                              className={
                                p.team === 'Radiant'
                                  ? 'font-medium text-emerald-700'
                                  : 'font-medium text-red-700'
                              }
                            >
                              {p.team}
                            </span>
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-900 font-medium">
                            {p.networthFinal.toLocaleString()}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">
                            {p.goldFinal.toLocaleString()}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">
                            {p.xpFinal.toLocaleString()}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">
                            {p.lhFinal} / {p.dnFinal}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-900">
                            {p.kills} / {p.deaths} / {p.assists}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">
                            {p.obsPlaced} / {p.senPlaced}
                          </td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">{p.purchases}</td>
                          <td className="px-4 py-2.5 text-right text-zinc-700">
                            {p.actionsTotal.toLocaleString()}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>

              {/* /blob JSON snippet */}
              {result.blobPreview && (
                <div className="flex flex-col overflow-hidden rounded-lg border border-zinc-200 bg-white">
                  <div className="flex items-center justify-between border-b border-zinc-200 px-5 py-3">
                    <div>
                      <h2 className="text-sm font-semibold text-zinc-900">/blob JSON Payload Structure</h2>
                      <p className="text-xs text-zinc-500">
                        Top-level curves, teamfight sample, objectives, and player schema keys
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={handleCopyPreview}
                      className="inline-flex items-center gap-1.5 whitespace-nowrap rounded-md border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 cursor-pointer"
                    >
                      {copiedBlob ? (
                        <Check className="h-3.5 w-3.5 text-emerald-600" />
                      ) : (
                        <Copy className="h-3.5 w-3.5" />
                      )}
                      {copiedBlob ? 'Copied' : 'Copy JSON'}
                    </button>
                  </div>
                  <pre className="max-h-[420px] overflow-auto bg-zinc-950 p-4 font-mono text-xs leading-relaxed text-zinc-200">
                    {result.blobPreview}
                  </pre>
                </div>
              )}
            </div>
          )}

          {/* NDJSON view */}
          {result.format === 'ndjson' && (
            <div className="grid grid-cols-1 gap-6 xl:grid-cols-12">
              <div className="rounded-lg border border-zinc-200 bg-white p-5 xl:col-span-5">
                <h2 className="text-sm font-semibold text-zinc-900">Top Emitted Event Types</h2>
                <div className="mt-4 space-y-2.5">
                  {topEventTypes.map(([typ, count]) => {
                    const pct = (count / topEventTypes[0][1]) * 100;
                    return (
                      <div key={typ}>
                        <div className="flex items-center justify-between text-xs font-mono tabular-nums">
                          <span className="truncate text-zinc-700">{typ}</span>
                          <span className="ml-2 text-zinc-900 font-medium">
                            {count.toLocaleString()}
                          </span>
                        </div>
                        <div className="mt-1 h-2 w-full overflow-hidden rounded-xs bg-zinc-100">
                          <div
                            className={`h-full rounded-xs ${
                              result.engine === 'haste'
                                ? 'bg-rose-600'
                                : result.engine === 'rust'
                                  ? 'bg-orange-600'
                                  : 'bg-emerald-600'
                            }`}
                            style={{ width: `${Math.max(pct, 2)}%` }}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>

              <div className="flex flex-col overflow-hidden rounded-lg border border-zinc-200 bg-white xl:col-span-7">
                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 px-5 py-3">
                  <div>
                    <h2 className="text-sm font-semibold text-zinc-900">NDJSON Output Preview</h2>
                    <p className="text-xs text-zinc-500">
                      Showing {filteredEvents.length} sampled lines from live output
                    </p>
                  </div>
                  <div className="relative w-56">
                    <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-400" />
                    <input
                      type="text"
                      value={typeFilter}
                      onChange={(e) => setTypeFilter(e.target.value)}
                      placeholder="Search JSON..."
                      className="w-full rounded-md border border-zinc-200 bg-zinc-50 py-1 pl-8 pr-2.5 text-xs text-zinc-900 focus:border-zinc-400 focus:bg-white focus:outline-none"
                    />
                  </div>
                </div>
                <div className="max-h-[420px] flex-1 overflow-y-auto bg-zinc-950 p-4 font-mono text-xs text-zinc-200 space-y-1.5">
                  {filteredEvents.map((ev, i) => (
                    <div
                      key={i}
                      className="truncate border-b border-zinc-800/60 pb-1.5 hover:whitespace-normal hover:break-all"
                    >
                      {JSON.stringify(ev)}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
};
