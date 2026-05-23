package mirror

import (
	"net/url"
	"path"
	"strings"
)

// pageFilename derives the on-disk filename for a page URL using its last
// path segment, falling back to "index" for empty paths.
func pageFilename(u *url.URL) string {
	slug := strings.TrimSuffix(path.Base(u.Path), "/")
	if slug == "" || slug == "." || slug == "/" {
		slug = "index"
	}
	return slug + ".html"
}
