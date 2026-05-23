package inputs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// rawCookie matches the entries produced by common browser cookie-export
// extensions (e.g. "EditThisCookie", "Cookie-Editor"). We only care about
// name and value; the rest (domain, path, expirationDate, sameSite, ...)
// is irrelevant when we flatten everything into a single Cookie header.
type rawCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ReadCookies reads a JSON cookies file and returns its contents as a single
// Cookie header value (semicolon-separated "name=value" pairs).
//
// Expected format is a JSON array of objects, each with at least "name" and
// "value" fields — the export format produced by common browser cookie
// extensions:
//
//	[
//	  {"name": "token",        "value": "eyJhbGciOi...", ...},
//	  {"name": "cf_clearance", "value": "abc123...",      ...}
//	]
//
// Behaviour:
//   - Missing file: NOT an error. Returns "" so the caller runs unauthenticated.
//   - Empty / whitespace-only file: NOT an error. Returns "".
//   - Entries with an empty name are skipped.
//   - Malformed JSON is an error so the user knows to fix it.
func ReadCookies(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return "", nil
	}
	var cookies []rawCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return "", fmt.Errorf("parse %s: %w (expected JSON array of {name,value} objects)", path, err)
	}
	var buf bytes.Buffer
	for _, c := range cookies {
		if c.Name == "" {
			continue
		}
		if buf.Len() > 0 {
			buf.WriteString("; ")
		}
		buf.WriteString(c.Name)
		buf.WriteByte('=')
		buf.WriteString(c.Value)
	}
	return buf.String(), nil
}
