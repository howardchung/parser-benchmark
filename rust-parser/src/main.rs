mod blob;
mod decompress;
mod entry;
mod parser;
mod visitors;
mod wards;

use std::env;
use std::fs::File;
use std::io::{self, Write};
use std::sync::Arc;
use std::sync::atomic::{AtomicI64, AtomicUsize, Ordering};
use std::time::{Duration, Instant};

use anyhow::{Result, bail};
use tiny_http::{Header, Method, Response, Server, StatusCode};

use crate::parser::{ParseOptions, parse_reader};

fn percent_decode(s: &str) -> String {
    let bytes = s.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut i = 0;
    while i < bytes.len() {
        if bytes[i] == b'%' && i + 2 < bytes.len() {
            if let (Some(hi), Some(lo)) = (hex_val(bytes[i + 1]), hex_val(bytes[i + 2])) {
                out.push((hi << 4) | lo);
                i += 3;
                continue;
            }
        } else if bytes[i] == b'+' {
            out.push(b' ');
            i += 1;
            continue;
        }
        out.push(bytes[i]);
        i += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

fn hex_val(b: u8) -> Option<u8> {
    match b {
        b'0'..=b'9' => Some(b - b'0'),
        b'a'..=b'f' => Some(b - b'a' + 10),
        b'A'..=b'F' => Some(b - b'A' + 10),
        _ => None,
    }
}

fn query_param(url: &str, name: &str) -> Option<String> {
    let (_, query) = url.split_once('?')?;
    for pair in query.split('&') {
        let (k, v) = pair.split_once('=').unwrap_or((pair, ""));
        if k == name {
            return Some(percent_decode(v));
        }
    }
    None
}

fn print_usage() {
    eprintln!("Usage: odota-parser-rs -file <replay.dem> [-out <file|discard>] [-mode buffer|stream] [-blob] [-stats]");
    eprintln!("   or: odota-parser-rs -serve [-port 5602] [-mode buffer|stream]");
}

fn main() -> Result<()> {
    let args: Vec<String> = env::args().collect();
    let mut file_path: Option<String> = None;
    let mut out_path: Option<String> = None;
    let mut mode = String::from("buffer");
    let mut blob_mode = false;
    let mut stats_out = false;
    let mut serve = false;
    let mut port: u16 = 5602;

    let mut i = 1;
    while i < args.len() {
        match args[i].as_str() {
            "-file" | "--file" => {
                i += 1;
                file_path = args.get(i).cloned();
            }
            "-out" | "--out" => {
                i += 1;
                out_path = args.get(i).cloned();
            }
            "-mode" | "--mode" => {
                i += 1;
                if let Some(m) = args.get(i) {
                    mode = m.clone();
                }
            }
            "-blob" | "--blob" => {
                blob_mode = true;
            }
            "-stats" | "--stats" => {
                stats_out = true;
            }
            "-serve" | "--serve" => {
                serve = true;
            }
            "-port" | "--port" => {
                i += 1;
                if let Some(p) = args.get(i) {
                    port = p.parse()?;
                }
            }
            "-h" | "--help" => {
                print_usage();
                return Ok(());
            }
            other => {
                bail!("unknown flag: {other}");
            }
        }
        i += 1;
    }

    let use_buffer = mode != "stream";

    if serve {
        return run_server(port, use_buffer);
    }

    let Some(path) = file_path else {
        print_usage();
        std::process::exit(2);
    };

    let f = File::open(&path)?;
    let (bytes, stats) = parse_reader(
        f,
        ParseOptions {
            use_buffer,
            max_pings: 10000,
            collect_stats: stats_out,
            blob: blob_mode,
        },
    )?;

    match out_path.as_deref() {
        Some("discard") => {}
        Some(p) => {
            let mut out = File::create(p)?;
            out.write_all(&bytes)?;
            out.sync_all()?;
        }
        None => {
            let mut stdout = io::stdout().lock();
            stdout.write_all(&bytes)?;
            stdout.flush()?;
        }
    }

    if stats_out {
        eprintln!("{}", serde_json::to_string(&stats)?);
    }
    Ok(())
}

fn http_get_replay(url: &str) -> Result<Box<dyn io::Read + Send>> {
    let rest = url
        .strip_prefix("http://")
        .ok_or_else(|| anyhow::anyhow!("only http:// replay_url is supported directly"))?;
    let (host_port, path) = match rest.find('/') {
        Some(idx) => (&rest[..idx], &rest[idx..]),
        None => (rest, "/"),
    };
    let connect_addr = if host_port.contains(':') {
        host_port.to_string()
    } else {
        format!("{host_port}:80")
    };
    let mut stream = std::net::TcpStream::connect(&connect_addr)?;
    stream.set_read_timeout(Some(Duration::from_secs(120)))?;
    stream.set_write_timeout(Some(Duration::from_secs(30)))?;

    let req = format!(
        "GET {path} HTTP/1.1\r\nHost: {host_port}\r\nConnection: close\r\nUser-Agent: odota-parser-rs/0.1\r\n\r\n"
    );
    stream.write_all(req.as_bytes())?;
    stream.flush()?;

    let mut reader = io::BufReader::with_capacity(256 * 1024, stream);
    let mut status_line = String::new();
    io::BufRead::read_line(&mut reader, &mut status_line)?;
    let status_code: u16 = status_line
        .split_whitespace()
        .nth(1)
        .and_then(|s| s.parse().ok())
        .unwrap_or(0);
    if status_code != 200 {
        bail!("upstream HTTP status {status_code} ({})", status_line.trim());
    }

    let mut content_length: Option<u64> = None;
    loop {
        let mut line = String::new();
        let n = io::BufRead::read_line(&mut reader, &mut line)?;
        if n == 0 || line == "\r\n" || line == "\n" {
            break;
        }
        if let Some((k, v)) = line.split_once(':') {
            if k.eq_ignore_ascii_case("content-length") {
                content_length = v.trim().parse().ok();
            }
        }
    }

    if let Some(len) = content_length {
        Ok(Box::new(io::Read::take(reader, len)))
    } else {
        Ok(Box::new(reader))
    }
}

fn run_server(port: u16, use_buffer: bool) -> Result<()> {
    let addr = format!("127.0.0.1:{port}");
    let server = Arc::new(
        Server::http(&addr).map_err(|e| anyhow::anyhow!("bind {addr}: {e}"))?,
    );
    let max_workers = std::thread::available_parallelism()
        .map(|n| n.get())
        .unwrap_or(2)
        .max(2);
    let total_parses = Arc::new(AtomicI64::new(0));
    let active_parses = Arc::new(AtomicUsize::new(0));
    let start_time = Instant::now();

    eprintln!(
        "odota-parser-rs listening on http://{addr} (mode={}, workers={max_workers}, engine=source2-demo)",
        if use_buffer { "buffer" } else { "stream" }
    );

    let mut handles = Vec::with_capacity(max_workers);
    for _ in 0..max_workers {
        let srv = Arc::clone(&server);
        let total = Arc::clone(&total_parses);
        let active = Arc::clone(&active_parses);
        let started = start_time;

        handles.push(std::thread::spawn(move || {
            for mut req in srv.incoming_requests() {
                let url = req.url().to_string();
                let path = url.split('?').next().unwrap_or("/");
                let method = req.method().clone();

                match (method, path) {
                    (Method::Get, "/healthz") => {
                        let _ = req.respond(Response::from_string("ok\n"));
                    }
                    (Method::Get, "/stats") => {
                        let body = serde_json::json!({
                            "engine": "source2-demo",
                            "uptime_seconds": started.elapsed().as_secs(),
                            "max_parses": max_workers,
                            "active_parses": active.load(Ordering::Relaxed),
                            "total_parses": total.load(Ordering::Relaxed),
                        })
                        .to_string();
                        let header = Header::from_bytes("Content-Type", "application/json").unwrap();
                        let _ = req.respond(Response::from_string(body).with_header(header));
                    }
                    (Method::Get, "/blob") => {
                        let Some(replay_url) = query_param(&url, "replay_url") else {
                            let _ = req.respond(
                                Response::from_string("missing replay_url")
                                    .with_status_code(StatusCode(400)),
                            );
                            continue;
                        };
                        if !replay_url.starts_with("http://") {
                            let _ = req.respond(
                                Response::from_string("invalid replay_url (expected http://)")
                                    .with_status_code(StatusCode(400)),
                            );
                            continue;
                        }
                        active.fetch_add(1, Ordering::Relaxed);
                        let parsed = match http_get_replay(&replay_url) {
                            Ok(reader) => parse_reader(
                                reader,
                                ParseOptions {
                                    use_buffer,
                                    max_pings: 10000,
                                    collect_stats: false,
                                    blob: true,
                                },
                            ),
                            Err(e) => Err(anyhow::anyhow!("fetch replay_url failed: {e}")),
                        };
                        active.fetch_sub(1, Ordering::Relaxed);

                        match parsed {
                            Ok((bytes, _)) => {
                                total.fetch_add(1, Ordering::Relaxed);
                                let header =
                                    Header::from_bytes("Content-Type", "application/json").unwrap();
                                let _ = req.respond(Response::from_data(bytes).with_header(header));
                            }
                            Err(e) => {
                                eprintln!("blob parse error: {e:#}");
                                let _ = req.respond(
                                    Response::from_string(format!("parse error: {e}"))
                                        .with_status_code(StatusCode(500)),
                                );
                            }
                        }
                    }
                    (Method::Post, "/blob") => {
                        let mut body = Vec::with_capacity(32 * 1024 * 1024);
                        if let Err(e) = req.as_reader().read_to_end(&mut body) {
                            let _ = req.respond(
                                Response::from_string(format!("read error: {e}"))
                                    .with_status_code(StatusCode(400)),
                            );
                            continue;
                        }
                        active.fetch_add(1, Ordering::Relaxed);
                        let parsed = parse_reader(
                            io::Cursor::new(body),
                            ParseOptions {
                                use_buffer,
                                max_pings: 10000,
                                collect_stats: false,
                                blob: true,
                            },
                        );
                        active.fetch_sub(1, Ordering::Relaxed);

                        match parsed {
                            Ok((bytes, _)) => {
                                total.fetch_add(1, Ordering::Relaxed);
                                let header =
                                    Header::from_bytes("Content-Type", "application/json").unwrap();
                                let _ = req.respond(Response::from_data(bytes).with_header(header));
                            }
                            Err(e) => {
                                eprintln!("blob parse error: {e:#}");
                                let _ = req.respond(
                                    Response::from_string(format!("parse error: {e}"))
                                        .with_status_code(StatusCode(500)),
                                );
                            }
                        }
                    }
                    (Method::Post, "/") => {
                        let mut body = Vec::with_capacity(32 * 1024 * 1024);
                        if let Err(e) = req.as_reader().read_to_end(&mut body) {
                            let _ = req.respond(
                                Response::from_string(format!("read error: {e}"))
                                    .with_status_code(StatusCode(400)),
                            );
                            continue;
                        }
                        active.fetch_add(1, Ordering::Relaxed);
                        let parsed = parse_reader(
                            io::Cursor::new(body),
                            ParseOptions {
                                use_buffer,
                                max_pings: 10000,
                                collect_stats: false,
                                blob: false,
                            },
                        );
                        active.fetch_sub(1, Ordering::Relaxed);

                        match parsed {
                            Ok((bytes, _)) => {
                                total.fetch_add(1, Ordering::Relaxed);
                                let header = Header::from_bytes(
                                    "Content-Type",
                                    "application/x-ndjson",
                                )
                                .unwrap();
                                let _ = req.respond(Response::from_data(bytes).with_header(header));
                            }
                            Err(e) => {
                                eprintln!("parse error: {e:#}");
                                let _ = req.respond(
                                    Response::from_string(format!("parse error: {e}"))
                                        .with_status_code(StatusCode(500)),
                                );
                            }
                        }
                    }
                    _ => {
                        let _ = req.respond(
                            Response::from_string("not found").with_status_code(StatusCode(404)),
                        );
                    }
                }
            }
        }));
    }

    for h in handles {
        let _ = h.join();
    }
    Ok(())
}
