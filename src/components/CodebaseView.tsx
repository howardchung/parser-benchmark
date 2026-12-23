import React, { useEffect, useMemo, useState } from 'react';
import { Copy, Check, FileCode2 } from 'lucide-react';
import type { SourceFileInfo } from '../types/benchmark';

const ARCH_MAPPINGS = [
  {
    component: 'Replay Stream & Decompression',
    clarity: 'SimpleRunner(InputStreamSource) + Zstd/Bzip2 FilterInputStream',
    manta: 'manta.NewStreamParser + klauspost/zstd & compress/bzip2 sniffer',
    rust: 'source2_demo::Parser::from_slice + ruzstd / bzip2 magic sniffer',
    haste: 'Forward-only DemStream over BufRead + zstd / bzip2 magic sniffer',
  },
  {
    component: 'Entity Property Lookup',
    clarity: 'ClassFieldPaths cache + e.getPropertyForFieldPath(fp)',
    manta: 'Precomputed indexed property arrays + Manta fpCache getters',
    rust: 'O(1) cached singleton entity indices + zero-alloc get_prop<T>',
    haste: 'Pre-hashed u64 fxhash keys + dynamic CDemoSendTables prefix map',
  },
  {
    component: 'Combat Log & String Tables',
    clarity: '@OnCombatLogEntry with built-in string table resolution',
    manta: 'OnCMsgDOTACombatLogEntry + LookupStringByIndex("CombatLogNames")',
    rust: 'Observer #[on_message] CMsgDOTACombatLogEntry + CombatLogNames lookup',
    haste: 'Deferred combat-log queue flushed at on_tick_end after string tables',
  },
  {
    component: 'Ward Lifecycle Tracking',
    clarity: 'Wards.java processor (@OnWardPlaced / Killed / Expired)',
    manta: 'WardTracker in wards.go tracking m_lifeState + tick-end death queue',
    rust: 'WardTracker in wards.rs matching exact Clarity placement/death order',
    haste: 'WardTracker in wards.rs + damage_source_name killer resolution',
  },
  {
    component: '/blob Aggregation',
    clarity: 'CreateParsedDataBlob.java (teamfights, curves, 10-player ledgers)',
    manta: 'pkg/parser/blob.go full port of CreateParsedDataBlob + JSON marshaler',
    rust: 'src/blob.rs full port + serde_json matching exact Java byte length',
    haste: 'src/blob.rs full port (31/31 exact headline parity across all 3 matches)',
  },
  {
    component: 'HTTP /blob Service',
    clarity: 'Embedded Jetty (GET /blob?replay_url=..., POST /)',
    manta: 'net/http server (GET /blob, POST /blob, POST /, /healthz)',
    rust: 'Multi-threaded tiny_http + zero-dep TcpStream fetcher (2.95 MB bin)',
    haste: 'Multi-threaded tiny_http + streaming TcpStream fetcher (2.62 MB bin)',
  },
];

export const CodebaseView: React.FC = () => {
  const [files, setFiles] = useState<SourceFileInfo[]>([]);
  const [selectedPath, setSelectedPath] = useState<string>('rust-haste-parser/src/parser.rs');
  const [content, setContent] = useState<string>('');
  const [loading, setLoading] = useState<boolean>(true);
  const [copied, setCopied] = useState<boolean>(false);

  useEffect(() => {
    fetch('/api/source/list')
      .then((r) => r.json())
      .then((d) => {
        if (Array.isArray(d.files)) {
          setFiles(d.files);
        }
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    setLoading(true);
    fetch(`/api/source/file?path=${encodeURIComponent(selectedPath)}`)
      .then((r) => r.json())
      .then((d) => {
        setContent(typeof d.content === 'string' ? d.content : '');
      })
      .catch(() => setContent('// Failed to load file'))
      .finally(() => setLoading(false));
  }, [selectedPath]);

  const grouped = useMemo(() => {
    return {
      haste: files.filter((f) => f.repo === 'haste'),
      rust: files.filter((f) => f.repo === 'rust'),
      go: files.filter((f) => f.repo === 'go'),
    };
  }, [files]);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(content);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // Clipboard unavailable
    }
  };

  const lines = content.split('\n');

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          Rust (blukai/haste &amp; source2-demo) &amp; Go 1.27.5 Implementations
        </h1>
        <p className="mt-1 text-sm text-zinc-600">
          Three native ports of <span className="font-mono text-xs text-zinc-800">odota/parser</span> +{' '}
          <span className="font-mono text-xs text-zinc-800">/blob</span> aggregator in{' '}
          <span className="font-mono text-xs text-zinc-800">/rust-haste-parser</span> (<span className="font-mono text-xs">blukai/haste</span>),{' '}
          <span className="font-mono text-xs text-zinc-800">/rust-parser</span> (<span className="font-mono text-xs">source2-demo 0.6.2</span>), and{' '}
          <span className="font-mono text-xs text-zinc-800">/go-parser</span> (<span className="font-mono text-xs">dotabuff/manta</span>).
        </p>
      </div>

      {/* 4-way Architecture mapping table */}
      <section className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
        <div className="border-b border-zinc-200 px-5 py-3.5">
          <h2 className="text-sm font-semibold text-zinc-900">
            4-Way Architecture Port Map: Clarity (Java) → Manta (Go 1.27.5) → source2-demo (Rust) → haste (Rust)
          </h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead>
              <tr className="border-b border-zinc-200 bg-zinc-50 text-zinc-500">
                <th className="px-5 py-2.5 font-medium w-40">Subsystem</th>
                <th className="px-4 py-2.5 font-medium text-rose-800">Rust (blukai/haste)</th>
                <th className="px-4 py-2.5 font-medium text-orange-800">Rust (source2-demo)</th>
                <th className="px-4 py-2.5 font-medium text-emerald-800">Go 1.27.5 (manta)</th>
                <th className="px-5 py-2.5 font-medium">Java (clarity)</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100">
              {ARCH_MAPPINGS.map((row) => (
                <tr key={row.component} className="hover:bg-zinc-50">
                  <td className="px-5 py-3 font-medium text-zinc-900">{row.component}</td>
                  <td className="px-4 py-3 font-mono text-rose-800">{row.haste}</td>
                  <td className="px-4 py-3 font-mono text-orange-800">{row.rust}</td>
                  <td className="px-4 py-3 font-mono text-emerald-800">{row.manta}</td>
                  <td className="px-5 py-3 font-mono text-zinc-600">{row.clarity}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      {/* Triple-repo source browser */}
      <section className="grid grid-cols-1 overflow-hidden rounded-lg border border-zinc-200 bg-white lg:grid-cols-12">
        <aside className="border-b border-zinc-200 bg-zinc-50/70 p-3 lg:col-span-3 lg:border-b-0 lg:border-r space-y-4">
          <div>
            <div className="px-2 pb-1.5 text-xs font-semibold text-rose-800">
              rust-haste-parser/ (blukai/haste)
            </div>
            <nav className="space-y-0.5">
              {grouped.haste.map((f) => {
                const active = f.path === selectedPath;
                return (
                  <button
                    key={f.path}
                    type="button"
                    onClick={() => setSelectedPath(f.path)}
                    className={`flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left font-mono text-xs transition-colors cursor-pointer ${
                      active
                        ? 'bg-zinc-900 text-white'
                        : 'text-zinc-700 hover:bg-zinc-200/70 hover:text-zinc-900'
                    }`}
                  >
                    <span className="flex items-center gap-2 truncate">
                      <FileCode2 className="h-3.5 w-3.5 shrink-0 opacity-70" />
                      <span className="truncate">{f.relPath}</span>
                    </span>
                    <span className={`ml-2 shrink-0 tabular-nums ${active ? 'text-zinc-300' : 'text-zinc-400'}`}>
                      {f.lines}L
                    </span>
                  </button>
                );
              })}
            </nav>
          </div>

          <div className="border-t border-zinc-200 pt-3">
            <div className="px-2 pb-1.5 text-xs font-semibold text-orange-800">
              rust-parser/ (source2-demo)
            </div>
            <nav className="space-y-0.5">
              {grouped.rust.map((f) => {
                const active = f.path === selectedPath;
                return (
                  <button
                    key={f.path}
                    type="button"
                    onClick={() => setSelectedPath(f.path)}
                    className={`flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left font-mono text-xs transition-colors cursor-pointer ${
                      active
                        ? 'bg-zinc-900 text-white'
                        : 'text-zinc-700 hover:bg-zinc-200/70 hover:text-zinc-900'
                    }`}
                  >
                    <span className="flex items-center gap-2 truncate">
                      <FileCode2 className="h-3.5 w-3.5 shrink-0 opacity-70" />
                      <span className="truncate">{f.relPath}</span>
                    </span>
                    <span className={`ml-2 shrink-0 tabular-nums ${active ? 'text-zinc-300' : 'text-zinc-400'}`}>
                      {f.lines}L
                    </span>
                  </button>
                );
              })}
            </nav>
          </div>

          <div className="border-t border-zinc-200 pt-3">
            <div className="px-2 pb-1.5 text-xs font-semibold text-emerald-800">
              go-parser/ (Go 1.27.5 · manta)
            </div>
            <nav className="space-y-0.5">
              {grouped.go.map((f) => {
                const active = f.path === selectedPath;
                return (
                  <button
                    key={f.path}
                    type="button"
                    onClick={() => setSelectedPath(f.path)}
                    className={`flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left font-mono text-xs transition-colors cursor-pointer ${
                      active
                        ? 'bg-zinc-900 text-white'
                        : 'text-zinc-700 hover:bg-zinc-200/70 hover:text-zinc-900'
                    }`}
                  >
                    <span className="flex items-center gap-2 truncate">
                      <FileCode2 className="h-3.5 w-3.5 shrink-0 opacity-70" />
                      <span className="truncate">{f.relPath}</span>
                    </span>
                    <span className={`ml-2 shrink-0 tabular-nums ${active ? 'text-zinc-300' : 'text-zinc-400'}`}>
                      {f.lines}L
                    </span>
                  </button>
                );
              })}
            </nav>
          </div>
        </aside>

        <div className="flex flex-col lg:col-span-9">
          <div className="flex items-center justify-between border-b border-zinc-200 px-4 py-2.5">
            <div className="font-mono text-xs font-medium text-zinc-800">
              {selectedPath} · {lines.length} lines
            </div>
            <button
              type="button"
              onClick={handleCopy}
              className="inline-flex items-center gap-1.5 whitespace-nowrap rounded-md border border-zinc-200 bg-white px-2.5 py-1 text-xs font-medium text-zinc-700 hover:bg-zinc-50 cursor-pointer"
            >
              {copied ? <Check className="h-3.5 w-3.5 text-emerald-600" /> : <Copy className="h-3.5 w-3.5" />}
              {copied ? 'Copied' : 'Copy file'}
            </button>
          </div>
          <div className="max-h-[580px] overflow-auto bg-zinc-950 p-4 font-mono text-xs leading-relaxed text-zinc-200">
            {loading ? (
              <div className="py-12 text-center text-zinc-400">Loading source file...</div>
            ) : (
              <table className="w-full border-collapse">
                <tbody>
                  {lines.map((line, i) => (
                    <tr key={i} className="hover:bg-zinc-900/70">
                      <td className="select-none pr-4 text-right text-zinc-600 tabular-nums align-top w-10">
                        {i + 1}
                      </td>
                      <td className="whitespace-pre text-zinc-200">{line || ' '}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
      </section>
    </div>
  );
};
