// Package asset downloads page assets (img/script/link) concurrently while
// rewriting their source attributes to local paths. A single Downloader is
// shared across all pages so its global semaphore caps total concurrent
// asset downloads and its dedup map prevents re-fetching the same URL.
package asset

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	"github.com/PuerkitoBio/goquery"

	"webmirror/internal/httpc"
)

// Downloader rewrites and fetches assets referenced from HTML pages.
type Downloader struct {
	client     *httpc.Client
	outDir     string
	sem        chan struct{}
	downloaded sync.Map // remoteURL -> *sync.Once that performs the fetch
}

// New constructs a Downloader writing assets under outDir, capping concurrent
// downloads to at most `concurrency` (clamped to a minimum of 1).
func New(client *httpc.Client, outDir string, concurrency int) *Downloader {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Downloader{
		client: client,
		outDir: outDir,
		sem:    make(chan struct{}, concurrency),
	}
}

// RewriteAndDownload finds all asset-bearing elements in doc, rewrites their
// URLs to local paths, and downloads them. Blocks until every asset for this
// page has been processed.
func (d *Downloader) RewriteAndDownload(ctx context.Context, doc *goquery.Document, baseURL *url.URL) {
	var wg sync.WaitGroup

	d.rewriteAttr(ctx, doc, baseURL, &wg, "img", "src")
	d.rewriteAttr(ctx, doc, baseURL, &wg, "script", "src")
	d.rewriteAttr(ctx, doc, baseURL, &wg, "link", "href")

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		d.rewriteSrcset(ctx, s, baseURL, &wg)
	})

	wg.Wait()
}

// fetch downloads remoteURL to outDir/localPath at most once across the
// program's lifetime. Concurrent callers for the same URL block on the same
// sync.Once and observe the same outcome.
func (d *Downloader) fetch(ctx context.Context, remoteURL, localPath string) error {
	onceI, _ := d.downloaded.LoadOrStore(remoteURL, &sync.Once{})
	var err error
	onceI.(*sync.Once).Do(func() {
		err = d.doFetch(ctx, remoteURL, localPath)
	})
	return err
}

func (d *Downloader) doFetch(ctx context.Context, remoteURL, localPath string) error {
	fullPath := filepath.Join(d.outDir, localPath)
	if _, statErr := os.Stat(fullPath); statErr == nil {
		return nil
	}

	select {
	case d.sem <- struct{}{}:
		defer func() { <-d.sem }()
	case <-ctx.Done():
		return ctx.Err()
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	return d.client.DownloadTo(ctx, remoteURL, fullPath)
}
