// Command webmirror mirrors a list of web pages to disk: each URL in the
// input file is fetched, its asset references rewritten to local paths, and
// the resulting HTML + assets written under the output directory.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"webmirror/internal/asset"
	"webmirror/internal/config"
	"webmirror/internal/httpc"
	"webmirror/internal/inputs"
	"webmirror/internal/mirror"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)

	cfg := config.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	urls, err := inputs.ReadURLs(cfg.URLsFile)
	if err != nil {
		log.Fatalf("read urls: %v", err)
	}
	if len(urls) == 0 {
		log.Fatalf("no urls in %s", cfg.URLsFile)
	}

	if err := os.MkdirAll(filepath.Join(cfg.OutDir, "assets"), 0o755); err != nil {
		log.Fatalf("create output dir: %v", err)
	}

	cookie, err := inputs.ReadCookies(cfg.CookiesFile)
	if err != nil {
		log.Fatalf("read cookies: %v", err)
	}
	if cookie != "" {
		log.Printf("auth: using cookies from %s (%d bytes)", cfg.CookiesFile, len(cookie))
	} else {
		log.Printf("auth: none (no %s or empty)", cfg.CookiesFile)
	}

	client := httpc.New(httpc.Options{
		PhaseTimeout: cfg.Timeout,
		MaxRetries:   cfg.MaxRetries,
		UserAgent:    cfg.UserAgent,
		Cookie:       cookie,
	})
	assets := asset.New(client, cfg.OutDir, cfg.AssetWorkers)
	mr := mirror.New(client, assets, cfg.OutDir, cfg.SkipExisting)

	log.Printf("mirroring %d urls with %d page workers, %d asset workers",
		len(urls), cfg.PageWorkers, cfg.AssetWorkers)

	start := time.Now()
	var ok, failed int64

	jobs := make(chan string)
	var wg sync.WaitGroup
	for i := 0; i < cfg.PageWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for u := range jobs {
				if ctx.Err() != nil {
					return
				}
				log.Printf("[w%d] %s", id, u)
				if err := mr.Page(ctx, u); err != nil {
					atomic.AddInt64(&failed, 1)
					log.Printf("[w%d] %s: %v", id, u, err)
					continue
				}
				atomic.AddInt64(&ok, 1)
			}
		}(i)
	}

dispatch:
	for _, u := range urls {
		select {
		case <-ctx.Done():
			break dispatch
		case jobs <- u:
		}
	}
	close(jobs)
	wg.Wait()

	log.Printf("done: %d ok, %d failed in %s", ok, failed, time.Since(start).Round(time.Millisecond))
	if failed > 0 {
		os.Exit(1)
	}
}
