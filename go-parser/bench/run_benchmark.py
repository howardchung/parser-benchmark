#!/usr/bin/env python3
"""
4-Way /blob Benchmark Harness:
  Rust (blukai/haste, streaming DemPacket/Entity, rustc 1.100.1)
  vs Rust (source2-demo 0.6.2, rustc 1.100.1)
  vs Go 1.27.5 (dotabuff/manta — Stream & Buffer)
  vs Java (skadistats/clarity 5.2.0, OpenJDK 25 — Filtered & Full Decode)

Benchmarks the exact odota/parser GET /blob?replay_url=<local-http-url> endpoint
sequentially (one engine process active at a time) against a local loopback
HTTP replay server serving real Valve Dota 2 replays.
"""

import argparse
import json
import os
import platform
import socket
import statistics
import subprocess
import threading
import time
import urllib.request
from http.server import HTTPServer, SimpleHTTPRequestHandler
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
HASTE_BIN = os.environ.get(
    "HASTE_BIN", str(ROOT / "rust-haste-parser" / "bin" / "odota-parser-haste")
)
RUST_BIN = os.environ.get("RUST_BIN", str(ROOT / "rust-parser" / "bin" / "odota-parser-rs"))
GO_BIN = os.environ.get("GO_BIN", str(ROOT / "go-parser" / "bin" / "odota-parser"))
JAVA_BIN = os.environ.get("JAVA_BIN", "/tmp/toolchains/jdk/bin/java")
JAVA_JAR = os.environ.get("JAVA_JAR", "/tmp/ref/odota-parser/target/stats-0.1.0.jar")
RESULTS_OUT = Path(__file__).resolve().parent / "results.json"

REPLAYS = [
    {
        "id": "6492864631",
        "path": "/tmp/replays/6492864631.dem",
        "label": "Match 6492864631 (Patch 7.31, Build 5227)",
        "patch": "7.31",
        "build": 5227,
    },
    {
        "id": "8552595443",
        "path": "/tmp/replays/8552595443.dem",
        "label": "Match 8552595443 (Patch 7.39+, Build 6601)",
        "patch": "7.39+",
        "build": 6601,
    },
    {
        "id": "9058656823",
        "path": "/tmp/replays/9058656823_2141669421.dem.bz2",
        "label": "Match 9058656823 (odota/testfiles, Zstd .dem.bz2, Build 6966)",
        "patch": "7.40+",
        "build": 6966,
    },
]

WARM_ITERATIONS = 3
REPLAY_HTTP_PORT = 5690


class QuietReplayHandler(SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory="/tmp/replays", **kwargs)

    def log_message(self, format, *args):
        pass


def start_replay_http_server():
    httpd = HTTPServer(("127.0.0.1", REPLAY_HTTP_PORT), QuietReplayHandler)
    t = threading.Thread(target=httpd.serve_forever, daemon=True)
    t.start()
    return httpd


def read_vm_hwm_mb(pid: int) -> float:
    try:
        with open(f"/proc/{pid}/status", "r", encoding="utf-8") as f:
            for line in f:
                if line.startswith("VmHWM:"):
                    kb = int(line.split()[1])
                    return round(kb / 1024.0, 2)
    except OSError:
        pass
    return 0.0


def wait_tcp_ready(port: int, proc: subprocess.Popen, timeout_s: float = 20.0) -> float:
    t0 = time.perf_counter()
    while time.perf_counter() - t0 < timeout_s:
        if proc.poll() is not None:
            stderr = proc.stderr.read().decode("utf-8", errors="replace") if proc.stderr else ""
            raise RuntimeError(f"Process exited prematurely ({proc.returncode}): {stderr}")
        try:
            with socket.create_connection(("127.0.0.1", port), timeout=0.25):
                return (time.perf_counter() - t0) * 1000.0
        except OSError:
            time.sleep(0.015)
    raise RuntimeError(f"Server on port {port} did not become ready within {timeout_s}s")


def fetch_blob(port: int, filename: str) -> tuple[float, bytes]:
    replay_url = f"http://127.0.0.1:{REPLAY_HTTP_PORT}/{filename}"
    url = f"http://127.0.0.1:{port}/blob?replay_url={replay_url}"
    t0 = time.perf_counter()
    with urllib.request.urlopen(url, timeout=180) as resp:
        data = resp.read()
        if resp.status != 200:
            raise RuntimeError(f"HTTP {resp.status} from {url}")
    elapsed_ms = (time.perf_counter() - t0) * 1000.0
    return elapsed_ms, data


def benchmark_server(
    name: str,
    cmd: list[str],
    env: dict[str, str],
    port: int,
    capture_blobs: bool = False,
    warm_iters: int = WARM_ITERATIONS,
) -> tuple[dict, dict[str, dict]]:
    print(f"\n--- Benchmarking /blob: {name} ---", flush=True)
    proc = subprocess.Popen(
        cmd,
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    captured: dict[str, dict] = {}
    try:
        startup_ms = wait_tcp_ready(port, proc)
        print(f"  Startup ready: {startup_ms:.1f} ms", flush=True)

        replay_results = {}
        for r in REPLAYS:
            rid = r["id"]
            fname = os.path.basename(r["path"])
            size_bytes = os.path.getsize(r["path"])
            size_mb = size_bytes / (1024.0 * 1024.0)

            cold_ms, blob_bytes = fetch_blob(port, fname)
            if capture_blobs:
                captured[rid] = json.loads(blob_bytes)

            warm_runs = []
            for _ in range(warm_iters):
                w_ms, _ = fetch_blob(port, fname)
                warm_runs.append(round(w_ms, 2))

            mean_ms = statistics.mean(warm_runs) if warm_runs else cold_ms
            median_ms = statistics.median(warm_runs) if warm_runs else cold_ms
            min_ms = min(warm_runs) if warm_runs else cold_ms
            max_ms = max(warm_runs) if warm_runs else cold_ms
            throughput = size_mb / (mean_ms / 1000.0)
            rss_mb = read_vm_hwm_mb(proc.pid)

            replay_results[rid] = {
                "cold_ms": round(cold_ms, 2),
                "warm_runs_ms": warm_runs,
                "warm_mean_ms": round(mean_ms, 2),
                "warm_median_ms": round(median_ms, 2),
                "warm_min_ms": round(min_ms, 2),
                "warm_max_ms": round(max_ms, 2),
                "throughput_mb_s": round(throughput, 2),
                "blob_bytes": len(blob_bytes),
                "peak_rss_mb": rss_mb,
            }
            print(
                f"  [{rid}] cold={cold_ms:.1f}ms | warm_mean={mean_ms:.1f}ms "
                f"(median={median_ms:.1f}ms, min={min_ms:.1f}ms) | "
                f"{throughput:.2f} MB/s | blob={len(blob_bytes):,}B | VmHWM={rss_mb:.1f} MB",
                flush=True,
            )

        peak_rss_mb = read_vm_hwm_mb(proc.pid)
        return (
            {
                "name": name,
                "endpoint": "GET /blob?replay_url=...",
                "startup_ms": round(startup_ms, 2),
                "peak_rss_mb": peak_rss_mb,
                "replays": replay_results,
            },
            captured,
        )
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()


def benchmark_cli_blob(name: str, bin_path: str, extra_args: list[str]) -> dict:
    print(f"\n--- Benchmarking CLI -blob: {name} ---", flush=True)
    out = {}
    for r in REPLAYS:
        rid = r["id"]
        size_mb = os.path.getsize(r["path"]) / (1024.0 * 1024.0)
        runs = []
        for _ in range(3):
            t0 = time.perf_counter()
            subprocess.run(
                [bin_path, "-file", r["path"], "-out", "discard", "-blob", *extra_args],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                check=True,
            )
            runs.append(round((time.perf_counter() - t0) * 1000.0, 2))
        mean_ms = statistics.mean(runs)
        out[rid] = {
            "runs_ms": runs,
            "mean_ms": round(mean_ms, 2),
            "min_ms": round(min(runs), 2),
            "throughput_mb_s": round(size_mb / (mean_ms / 1000.0), 2),
        }
        print(
            f"  [{rid}] CLI mean={mean_ms:.1f}ms ({out[rid]['throughput_mb_s']:.2f} MB/s)",
            flush=True,
        )
    return {"name": name, "replays": out}


def metric_val(blob: dict, metric: str):
    if metric == "version":
        return blob.get("version")
    if metric == "radiant_gold_adv":
        arr = blob.get("radiant_gold_adv", [])
        return len(arr), (arr[-1] if arr else 0)
    if metric == "radiant_xp_adv":
        arr = blob.get("radiant_xp_adv", [])
        return len(arr), (arr[-1] if arr else 0)
    if metric == "teamfights":
        tfs = blob.get("teamfights", [])
        deaths = sum(tf.get("deaths", 0) for tf in tfs)
        dmg = sum(sum(p.get("damage", 0) for p in tf.get("players", [])) for tf in tfs)
        return len(tfs), deaths, dmg
    if metric == "objectives":
        return len(blob.get("objectives", []))
    if metric == "chat":
        return len(blob.get("chat", []))
    if metric == "pauses":
        return len(blob.get("pauses", []))
    if metric == "cosmetics":
        return len(blob.get("cosmetics", {}))
    players = blob.get("players", [])
    if metric == "gold_t_final_sum":
        return sum((p.get("gold_t") or [0])[-1] for p in players)
    if metric == "xp_t_final_sum":
        return sum((p.get("xp_t") or [0])[-1] for p in players)
    if metric == "lh_t_final_sum":
        return sum((p.get("lh_t") or [0])[-1] for p in players)
    if metric == "dn_t_final_sum":
        return sum((p.get("dn_t") or [0])[-1] for p in players)
    if metric == "networth_t_final_sum":
        return sum((p.get("networth_t") or [0])[-1] for p in players)
    if metric == "hero_damage_t_final_sum":
        return sum((p.get("hero_damage_t") or [0])[-1] for p in players)
    if metric == "hero_healing_t_final_sum":
        return sum((p.get("hero_healing_t") or [0])[-1] for p in players)
    if metric == "kills_log":
        return sum(len(p.get("kills_log", [])) for p in players)
    if metric == "deaths_log":
        return sum(len(p.get("deaths_log", [])) for p in players)
    if metric == "assists_log":
        return sum(len(p.get("assists_log", [])) for p in players)
    if metric == "purchase_log":
        return sum(len(p.get("purchase_log", [])) for p in players)
    if metric == "obs_log":
        return sum(len(p.get("obs_log", [])) for p in players)
    if metric == "sen_log":
        return sum(len(p.get("sen_log", [])) for p in players)
    if metric == "runes_log":
        return sum(len(p.get("runes_log", [])) for p in players)
    if metric == "buyback_log":
        return sum(len(p.get("buyback_log", [])) for p in players)
    if metric == "actions_total":
        return sum(sum(p.get("actions", {}).values()) for p in players)
    if metric == "pings_total":
        return sum(sum(p.get("pings", {}).values()) for p in players)
    if metric == "damage_total":
        return sum(sum(p.get("damage", {}).values()) for p in players)
    if metric == "ability_uses_total":
        return sum(sum(p.get("ability_uses", {}).values()) for p in players)
    if metric == "item_uses_total":
        return sum(sum(p.get("item_uses", {}).values()) for p in players)
    if metric == "gold_reasons_total":
        return sum(sum(p.get("gold_reasons", {}).values()) for p in players)
    if metric == "xp_reasons_total":
        return sum(sum(p.get("xp_reasons", {}).values()) for p in players)
    if metric == "neutral_item_history":
        return sum(len(p.get("neutral_item_history", [])) for p in players)
    return None


PARITY_METRICS = [
    ("version", "Blob Schema Version", "top"),
    ("radiant_gold_adv", "Radiant Gold Advantage Curve (len, final)", "top"),
    ("radiant_xp_adv", "Radiant XP Advantage Curve (len, final)", "top"),
    ("teamfights", "Teamfights (count, deaths, hero dmg)", "top"),
    ("objectives", "Objectives (towers, Rosh, FB, Aegis)", "top"),
    ("chat", "Chat & Chatwheel Messages", "top"),
    ("pauses", "Game Pause Segments", "top"),
    ("cosmetics", "Equipped Hero Cosmetics", "top"),
    ("gold_t_final_sum", "Total Earned Gold (10-player sum)", "timeseries"),
    ("xp_t_final_sum", "Total Earned XP (10-player sum)", "timeseries"),
    ("lh_t_final_sum", "Last Hits (10-player sum)", "timeseries"),
    ("dn_t_final_sum", "Denies (10-player sum)", "timeseries"),
    ("networth_t_final_sum", "Net Worth (10-player sum)", "timeseries"),
    ("hero_damage_t_final_sum", "Hero Damage (10-player sum)", "timeseries"),
    ("hero_healing_t_final_sum", "Hero Healing (10-player sum)", "timeseries"),
    ("kills_log", "Hero Kills Log Entries", "logs"),
    ("deaths_log", "Hero Deaths Log Entries", "logs"),
    ("assists_log", "Hero Assists Log Entries", "logs"),
    ("purchase_log", "Item Purchase Log Entries", "logs"),
    ("obs_log", "Observer Ward Placements", "logs"),
    ("sen_log", "Sentry Ward Placements", "logs"),
    ("runes_log", "Rune Pickup Log Entries", "logs"),
    ("buyback_log", "Buyback Log Entries", "logs"),
    ("neutral_item_history", "Neutral Item History Entries", "logs"),
    ("actions_total", "Player Unit Orders (actions)", "counters"),
    ("pings_total", "Map Pings", "counters"),
    ("damage_total", "Combat Log Damage Dealt", "counters"),
    ("ability_uses_total", "Ability Uses", "counters"),
    ("item_uses_total", "Item Uses", "counters"),
    ("gold_reasons_total", "Gold Ledger Sum", "counters"),
    ("xp_reasons_total", "XP Ledger Sum", "counters"),
]


def deep_field_parity(ref_blob: dict, other_blob: dict) -> tuple[int, int, list[str]]:
    """Compare all top-level fields and all per-player fields (exact value match)."""
    total_fields = 0
    exact_matches = 0
    differing = []

    for k in sorted(set(ref_blob.keys()) | set(other_blob.keys())):
        if k == "players":
            continue
        total_fields += 1
        if ref_blob.get(k) == other_blob.get(k):
            exact_matches += 1
        else:
            differing.append(k)

    for i in range(10):
        rp = ref_blob["players"][i]
        op = other_blob["players"][i]
        for pk in sorted(set(rp.keys()) | set(op.keys())):
            total_fields += 1
            if rp.get(pk) == op.get(pk):
                exact_matches += 1
            else:
                if f"players[].{pk}" not in differing:
                    differing.append(f"players[].{pk}")

    return exact_matches, total_fields, differing


def compute_4way_parity(
    java_blobs: dict, go_blobs: dict, rust_blobs: dict, haste_blobs: dict
) -> dict:
    parity = {}
    for r in REPLAYS:
        rid = r["id"]
        jb = java_blobs[rid]
        gb = go_blobs[rid]
        rb = rust_blobs[rid]
        hb = haste_blobs[rid]

        rows = []
        all_4_match = 0
        for key, label, category in PARITY_METRICS:
            jv = metric_val(jb, key)
            gv = metric_val(gb, key)
            rv = metric_val(rb, key)
            hv = metric_val(hb, key)
            exact = jv == gv == rv == hv
            if exact:
                all_4_match += 1
            rows.append(
                {
                    "key": key,
                    "label": label,
                    "category": category,
                    "java": str(jv) if isinstance(jv, tuple) else jv,
                    "go": str(gv) if isinstance(gv, tuple) else gv,
                    "rust": str(rv) if isinstance(rv, tuple) else rv,
                    "haste": str(hv) if isinstance(hv, tuple) else hv,
                    "exact_match": exact,
                }
            )

        haste_exact, total_fields, haste_diffs = deep_field_parity(jb, hb)
        rust_exact, _, rust_diffs = deep_field_parity(jb, rb)
        go_exact, _, go_diffs = deep_field_parity(jb, gb)

        parity[rid] = {
            "metrics_matched": all_4_match,
            "metrics_total": len(PARITY_METRICS),
            "metric_parity_pct": round(100.0 * all_4_match / len(PARITY_METRICS), 2),
            "haste_exact_fields": haste_exact,
            "rust_exact_fields": rust_exact,
            "go_exact_fields": go_exact,
            "total_blob_fields": total_fields,
            "haste_field_parity_pct": round(100.0 * haste_exact / total_fields, 2),
            "rust_field_parity_pct": round(100.0 * rust_exact / total_fields, 2),
            "go_field_parity_pct": round(100.0 * go_exact / total_fields, 2),
            "haste_differing_fields": haste_diffs,
            "rust_differing_fields": rust_diffs,
            "go_differing_fields": go_diffs,
            "java_blob_bytes": len(json.dumps(jb, separators=(",", ":"))),
            "go_blob_bytes": len(json.dumps(gb, separators=(",", ":"))),
            "rust_blob_bytes": len(json.dumps(rb, separators=(",", ":"))),
            "haste_blob_bytes": len(json.dumps(hb, separators=(",", ":"))),
            "rows": rows,
        }
        print(
            f"  [{rid}] 4-way metric parity: {all_4_match}/{len(PARITY_METRICS)} (100%={all_4_match==len(PARITY_METRICS)}) | "
            f"deep fields: Haste={haste_exact}/{total_fields} ({parity[rid]['haste_field_parity_pct']}%), "
            f"Rust={rust_exact}/{total_fields} ({parity[rid]['rust_field_parity_pct']}%), "
            f"Go={go_exact}/{total_fields} ({parity[rid]['go_field_parity_pct']}%)",
            flush=True,
        )
    return parity


def get_cpu_model() -> str:
    try:
        with open("/proc/cpuinfo", "r", encoding="utf-8") as f:
            for line in f:
                if line.startswith("model name"):
                    return line.split(":", 1)[1].strip()
    except OSError:
        pass
    return platform.processor() or "x86_64"


def get_go_version() -> str:
    try:
        out = subprocess.check_output(
            ["/tmp/toolchains/go/bin/go", "version"], text=True
        ).strip()
        return out.replace("go version ", "")
    except Exception:
        return "go1.27.5 linux/amd64"


def get_rust_version() -> str:
    try:
        env = os.environ.copy()
        env["RUSTUP_HOME"] = "/tmp/toolchains/rustup"
        env["CARGO_HOME"] = "/tmp/toolchains/cargo"
        return subprocess.check_output(
            ["/tmp/toolchains/cargo/bin/rustc", "--version"], env=env, text=True
        ).strip()
    except Exception:
        return "rustc 1.100.1"


CACHE_DIR = Path("/tmp/bench_cache")


def save_cache(name: str, data: dict):
    CACHE_DIR.mkdir(parents=True, exist_ok=True)
    with open(CACHE_DIR / f"{name}.json", "w", encoding="utf-8") as f:
        json.dump(data, f)


def load_cache(name: str) -> dict:
    with open(CACHE_DIR / f"{name}.json", "r", encoding="utf-8") as f:
        return json.load(f)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument(
        "--stage",
        choices=["all", "rusts", "go", "java"],
        default="all",
        help="Run a single checkpointed stage (rusts, go, java) or all stages",
    )
    args = ap.parse_args()

    httpd = start_replay_http_server()
    base_env = os.environ.copy()

    try:
        if args.stage in ("all", "rusts"):
            haste_res, haste_blobs = benchmark_server(
                name="Rust (blukai/haste)",
                cmd=[HASTE_BIN, "-serve", "-port", "5609"],
                env=base_env,
                port=5609,
                capture_blobs=True,
            )
            rust_res, rust_blobs = benchmark_server(
                name="Rust (source2-demo 0.6.2)",
                cmd=[RUST_BIN, "-serve", "-port", "5610"],
                env=base_env,
                port=5610,
                capture_blobs=True,
            )
            haste_cli = benchmark_cli_blob("Rust CLI · haste (-blob)", HASTE_BIN, [])
            rust_cli = benchmark_cli_blob("Rust CLI · source2-demo (-blob)", RUST_BIN, [])
            save_cache("rusts", {
                "haste_res": haste_res,
                "haste_blobs": haste_blobs,
                "haste_cli": haste_cli,
                "rust_res": rust_res,
                "rust_blobs": rust_blobs,
                "rust_cli": rust_cli,
            })
            if args.stage == "rusts":
                print("\nStage 'rusts' complete and cached.", flush=True)
                return

        if args.stage in ("all", "go"):
            go_env = base_env.copy()
            go_env["GOMEMLIMIT"] = "1400MiB"
            go_stream_res, go_blobs = benchmark_server(
                name="Go 1.27.5 (dotabuff/manta) — Stream",
                cmd=[GO_BIN, "-serve", "-port", "5611", "-mode", "stream"],
                env=go_env,
                port=5611,
                capture_blobs=True,
            )
            go_buffer_res, _ = benchmark_server(
                name="Go 1.27.5 (dotabuff/manta) — Buffer",
                cmd=[GO_BIN, "-serve", "-port", "5612", "-mode", "buffer"],
                env=go_env,
                port=5612,
                capture_blobs=False,
            )
            go_cli = benchmark_cli_blob("Go CLI (-blob)", GO_BIN, ["-mode", "stream"])
            save_cache("go", {
                "go_stream_res": go_stream_res,
                "go_buffer_res": go_buffer_res,
                "go_blobs": go_blobs,
                "go_cli": go_cli,
            })
            if args.stage == "go":
                print("\nStage 'go' complete and cached.", flush=True)
                return

        if args.stage in ("all", "java"):
            java_env = base_env.copy()
            java_env["PORT"] = "5613"
            java_filtered_res, java_blobs = benchmark_server(
                name="Java (skadistats/clarity 5.2.0) — Filtered",
                cmd=[JAVA_BIN, "-Xmx1400m", "-jar", JAVA_JAR],
                env=java_env,
                port=5613,
                capture_blobs=True,
            )
            java_full_env = base_env.copy()
            java_full_env["PORT"] = "5614"
            java_unfiltered_res, _ = benchmark_server(
                name="Java (skadistats/clarity 5.2.0) — Full Decode",
                cmd=[
                    JAVA_BIN,
                    "-Xmx1400m",
                    "-Dopendota.entityFilter=false",
                    "-jar",
                    JAVA_JAR,
                ],
                env=java_full_env,
                port=5614,
                capture_blobs=False,
            )
            save_cache("java", {
                "java_filtered_res": java_filtered_res,
                "java_unfiltered_res": java_unfiltered_res,
                "java_blobs": java_blobs,
            })

        # Assemble final 4-way results from cached stages
        rc = load_cache("rusts")
        gc = load_cache("go")
        jc = load_cache("java")

        print("\n--- Computing 4-Way /blob Parity ---", flush=True)
        parity = compute_4way_parity(
            jc["java_blobs"], gc["go_blobs"], rc["rust_blobs"], rc["haste_blobs"]
        )

        replay_meta = []
        for r in REPLAYS:
            sz = os.path.getsize(r["path"])
            jb = jc["java_blobs"][r["id"]]
            replay_meta.append(
                {
                    "id": r["id"],
                    "label": r["label"],
                    "patch": r["patch"],
                    "build": r["build"],
                    "size_bytes": sz,
                    "size_mb": round(sz / (1024.0 * 1024.0), 2),
                    "blob_bytes": parity[r["id"]]["java_blob_bytes"],
                    "duration_min": len(jb.get("radiant_gold_adv", [])),
                    "teamfights": len(jb.get("teamfights", [])),
                }
            )

        results = {
            "generated_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "target_endpoint": "GET /blob?replay_url=http://127.0.0.1:5690/<match_id>.dem",
            "environment": {
                "cpu": get_cpu_model(),
                "cores": os.cpu_count() or 1,
                "os": f"{platform.system()} {platform.release()} ({platform.machine()})",
                "rust_version": get_rust_version(),
                "haste_library": "blukai/haste (rev 9247535f, streaming)",
                "rust_library": "Rupas1k/source2-demo v0.6.2 (mimalloc)",
                "go_version": get_go_version(),
                "go_library": "dotabuff/manta (v1.4.7+2026-10-23)",
                "java_version": "OpenJDK 25.0.5.1 LTS (Temurin)",
                "java_library": "odota/parser + skadistats/clarity 5.2.0",
                "warm_iterations": WARM_ITERATIONS,
                "binary_sizes_mb": {
                    "rust_haste": round(os.path.getsize(HASTE_BIN) / (1024 * 1024), 2),
                    "rust": round(os.path.getsize(RUST_BIN) / (1024 * 1024), 2),
                    "go": round(os.path.getsize(GO_BIN) / (1024 * 1024), 2),
                    "java_jar": round(os.path.getsize(JAVA_JAR) / (1024 * 1024), 2),
                },
            },
            "replays": replay_meta,
            "engines": {
                "rust_haste": rc["haste_res"],
                "rust_source2_demo": rc["rust_res"],
                "go_stream": gc["go_stream_res"],
                "go_buffer": gc["go_buffer_res"],
                "java_filtered": jc["java_filtered_res"],
                "java_unfiltered": jc["java_unfiltered_res"],
            },
            "cli": {
                "rust_haste": rc["haste_cli"],
                "rust": rc["rust_cli"],
                "go": gc["go_cli"],
            },
            "parity": parity,
        }

        with open(RESULTS_OUT, "w", encoding="utf-8") as f:
            json.dump(results, f, indent=2)
        print(f"\nSaved 4-way /blob benchmark results to {RESULTS_OUT}", flush=True)
    finally:
        httpd.shutdown()


if __name__ == "__main__":
    main()
