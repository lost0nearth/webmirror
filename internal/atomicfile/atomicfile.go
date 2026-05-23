// Package atomicfile writes file contents atomically: the destination either
// reflects the entire new content or remains unchanged. Used by anything that
// writes long-running download output where a crash mid-write would otherwise
// leave a partial file on disk.
package atomicfile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Write streams src into dst atomically. It writes to a sibling temp file
// (".tmp-*" in the destination's directory, so os.Rename is a same-filesystem
// move) and renames into place on success. On any error the temp file is
// removed and dst is left untouched.
func Write(dst string, src io.Reader) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".tmp-*")
	if err != nil {
		return fmt.Errorf("tempfile: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, src); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("copy: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close: %w", err)
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}
