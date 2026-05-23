package asset

import (
	"context"
	"log"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

// rewriteAttr finds all `selector[attr]` elements, rewrites their attr to a
// local path under "assets/", and kicks off a background fetch for each.
func (d *Downloader) rewriteAttr(ctx context.Context, doc *goquery.Document, baseURL *url.URL, wg *sync.WaitGroup, selector, attr string) {
	doc.Find(selector).Each(func(_ int, s *goquery.Selection) {
		link, ok := s.Attr(attr)
		if !ok || link == "" {
			return
		}
		parsed, err := url.Parse(link)
		if err != nil {
			return
		}
		full := baseURL.ResolveReference(parsed)
		local := localAssetPath(full)
		s.SetAttr(attr, local)

		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := d.fetch(ctx, full.String(), local); err != nil {
				log.Printf("asset: %s: %v", full, err)
			}
		}()
	})
}

// rewriteSrcset rewrites the comma-separated <img srcset="..."> attribute,
// kicking off a fetch for every candidate URL and replacing each with its
// local path while preserving the descriptor (e.g. "2x", "640w").
func (d *Downloader) rewriteSrcset(ctx context.Context, s *goquery.Selection, baseURL *url.URL, wg *sync.WaitGroup) {
	srcset, ok := s.Attr("srcset")
	if !ok {
		return
	}
	var rewritten []string
	for _, entry := range strings.Split(srcset, ",") {
		parts := strings.Fields(strings.TrimSpace(entry))
		if len(parts) == 0 {
			continue
		}
		parsed, err := url.Parse(parts[0])
		if err != nil {
			continue
		}
		full := baseURL.ResolveReference(parsed)
		local := localAssetPath(full)

		wg.Add(1)
		go func(remote, dst string) {
			defer wg.Done()
			if err := d.fetch(ctx, remote, dst); err != nil {
				log.Printf("asset: %s: %v", remote, err)
			}
		}(full.String(), local)

		if len(parts) > 1 {
			rewritten = append(rewritten, local+" "+parts[1])
		} else {
			rewritten = append(rewritten, local)
		}
	}
	s.SetAttr("srcset", strings.Join(rewritten, ", "))
}

// localAssetPath maps a remote URL to a relative path under "assets/". Next.js
// image optimizer URLs (/_next/image?url=...) are unwrapped to their inner
// origin URL so optimized variants and originals share the same on-disk path.
func localAssetPath(u *url.URL) string {
	if strings.HasPrefix(u.Path, "/_next/image") {
		if encoded := u.Query().Get("url"); encoded != "" {
			if decoded, err := url.QueryUnescape(encoded); err == nil {
				if parsed, err := url.Parse(decoded); err == nil {
					return filepath.Join("assets", strings.TrimPrefix(parsed.Path, "/"))
				}
			}
		}
	}
	return filepath.Join("assets", strings.TrimPrefix(u.Path, "/"))
}
