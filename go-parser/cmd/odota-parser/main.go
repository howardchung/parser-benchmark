package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/odota/parser-go/pkg/parser"
)

func main() {
	filePath := flag.String("file", "", "Path to a .dem / .dem.bz2 / .dem.zst replay file (CLI mode)")
	outPath := flag.String("out", "", "Output path for NDJSON or blob JSON (default stdout; use 'discard' to benchmark without I/O)")
	mode := flag.String("mode", "stream", "Manta reader mode: 'stream' (NewStreamParser) or 'buffer' (NewParser)")
	blobMode := flag.Bool("blob", false, "Aggregate entries via CreateParsedDataBlob and emit single JSON object")
	statsOut := flag.Bool("stats", false, "Print JSON parse statistics to stderr")
	serve := flag.Bool("serve", false, "Run as HTTP parse server (compatible with odota/parser POST / and GET|POST /blob)")
	port := flag.Int("port", 5601, "HTTP listen port when -serve is enabled")
	flag.Parse()

	useBuffer := *mode != "stream"

	if *serve {
		runServer(*port, useBuffer)
		return
	}

	if *filePath == "" {
		fmt.Fprintf(os.Stderr, "Usage: odota-parser -file <replay.dem> [-out <file|discard>] [-mode buffer|stream] [-blob] [-stats]\n")
		fmt.Fprintf(os.Stderr, "   or: odota-parser -serve [-port 5601] [-mode buffer|stream]\n")
		os.Exit(2)
	}

	var out io.Writer = os.Stdout
	var outFile *os.File
	if *outPath == "discard" {
		out = io.Discard
	} else if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			log.Fatalf("create output file: %v", err)
		}
		defer f.Close()
		outFile = f
		out = f
	}

	f, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("open replay: %v", err)
	}
	defer f.Close()

	stats, err := parser.ParseReader(f, out, parser.Options{
		UseBuffer:    useBuffer,
		CollectStats: *statsOut,
		Blob:         *blobMode,
	})
	if err != nil {
		log.Fatalf("parse failed: %v", err)
	}
	if outFile != nil {
		_ = outFile.Sync()
	}

	if *statsOut {
		b, _ := json.Marshal(stats)
		fmt.Fprintln(os.Stderr, string(b))
	}
}

func runServer(port int, useBuffer bool) {
	maxParses := runtime.GOMAXPROCS(0)
	if maxParses < 1 {
		maxParses = 1
	}
	maxInflight := maxParses * 3

	inflightSem := make(chan struct{}, maxInflight)
	parseSem := make(chan struct{}, maxParses)

	httpClient := &http.Client{
		Timeout: 120 * time.Second,
	}

	var totalParses atomic.Int64
	var rejected atomic.Int64
	startTime := time.Now()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"engine":          "dotabuff/manta",
			"go_version":      runtime.Version(),
			"uptime_seconds":  int(time.Since(startTime).Seconds()),
			"max_inflight":    maxInflight,
			"max_parses":      maxParses,
			"active_inflight": len(inflightSem),
			"active_parses":   len(parseSem),
			"total_parses":    totalParses.Load(),
			"rejected":        rejected.Load(),
			"heap_alloc_mb":   float64(ms.HeapAlloc) / (1024 * 1024),
			"sys_mb":          float64(ms.Sys) / (1024 * 1024),
		})
	})

	mux.HandleFunc("/blob", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "GET /blob?replay_url=<url> or POST raw replay bytes to /blob", http.StatusMethodNotAllowed)
			return
		}
		select {
		case inflightSem <- struct{}{}:
			defer func() { <-inflightSem }()
		default:
			rejected.Add(1)
			http.Error(w, "parser saturated", http.StatusServiceUnavailable)
			return
		}

		parseSem <- struct{}{}
		defer func() { <-parseSem }()

		var src io.Reader
		var closer io.Closer
		if r.Method == http.MethodGet {
			replayURL := r.URL.Query().Get("replay_url")
			if replayURL == "" {
				http.Error(w, "missing replay_url query parameter", http.StatusBadRequest)
				return
			}
			parsedURL, err := url.Parse(replayURL)
			if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
				http.Error(w, "invalid replay_url", http.StatusBadRequest)
				return
			}
			resp, err := httpClient.Get(parsedURL.String())
			if err != nil {
				log.Printf("fetch replay_url error: %v", err)
				http.Error(w, fmt.Sprintf("fetch replay_url failed: %v", err), http.StatusBadGateway)
				return
			}
			if resp.StatusCode != http.StatusOK {
				_ = resp.Body.Close()
				http.Error(w, fmt.Sprintf("upstream returned status %d", resp.StatusCode), http.StatusBadGateway)
				return
			}
			src = resp.Body
			closer = resp.Body
		} else {
			src = r.Body
		}
		if closer != nil {
			defer closer.Close()
		}

		var outBuf bytes.Buffer
		outBuf.Grow(1024 * 1024)
		_, err := parser.ParseReader(src, &outBuf, parser.Options{
			UseBuffer: useBuffer,
			Blob:      true,
		})
		_, _ = io.Copy(io.Discard, src)
		if err != nil {
			log.Printf("blob parse error: %v", err)
			http.Error(w, fmt.Sprintf("parse error: %v", err), http.StatusInternalServerError)
			return
		}
		totalParses.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", outBuf.Len()))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(outBuf.Bytes())
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "POST raw .dem replay bytes to /", http.StatusMethodNotAllowed)
			return
		}
		select {
		case inflightSem <- struct{}{}:
			defer func() { <-inflightSem }()
		default:
			rejected.Add(1)
			http.Error(w, "parser saturated", http.StatusServiceUnavailable)
			return
		}

		parseSem <- struct{}{}
		defer func() { <-parseSem }()

		var outBuf bytes.Buffer
		outBuf.Grow(4 * 1024 * 1024)
		_, err := parser.ParseReader(r.Body, &outBuf, parser.Options{
			UseBuffer: useBuffer,
		})
		_, _ = io.Copy(io.Discard, r.Body)
		if err != nil {
			log.Printf("parse error: %v", err)
			http.Error(w, fmt.Sprintf("parse error: %v", err), http.StatusInternalServerError)
			return
		}
		totalParses.Add(1)
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", outBuf.Len()))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(outBuf.Bytes())
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	log.Printf("odota-parser-go listening on http://%s (mode=%v, maxParses=%d, go=%s)", addr, map[bool]string{true: "buffer", false: "stream"}[useBuffer], maxParses, runtime.Version())
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
