// Package mirror downloads a single web page, rewrites its asset references
// to point at locally-cached copies, and writes the resulting HTML to disk.
package mirror

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"webmirror/internal/asset"
	"webmirror/internal/atomicfile"
	"webmirror/internal/httpc"
)

// Mirror downloads a page, rewrites its asset references, and writes the
// resulting HTML to disk.
type Mirror struct {
	client       *httpc.Client
	assets       *asset.Downloader
	outDir       string
	skipExisting bool
}

// New constructs a Mirror that writes pages under outDir. When skipExisting
// is true, Page is a no-op for URLs whose output file already exists.
func New(client *httpc.Client, assets *asset.Downloader, outDir string, skipExisting bool) *Mirror {
	return &Mirror{
		client:       client,
		assets:       assets,
		outDir:       outDir,
		skipExisting: skipExisting,
	}
}

// Page mirrors a single page identified by pageURL.
func (m *Mirror) Page(ctx context.Context, pageURL string) error {
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}

	outPath := filepath.Join(m.outDir, pageFilename(baseURL))
	if m.skipExisting {
		if _, err := os.Stat(outPath); err == nil {
			return nil
		}
	}

	resp, err := m.client.Get(ctx, pageURL)
	if err != nil {
		return fmt.Errorf("fetch page: %w", err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return fmt.Errorf("parse html: %w", err)
	}

	m.assets.RewriteAndDownload(ctx, doc, baseURL)

	if err := ctx.Err(); err != nil {
		return err
	}

	html, err := doc.Html()
	if err != nil {
		return fmt.Errorf("render html: %w", err)
	}

	if err := atomicfile.Write(outPath, strings.NewReader(html)); err != nil {
		return fmt.Errorf("write page: %w", err)
	}
	return nil
}
