// Package config defines the runtime configuration assembled from CLI flags.
package config

import (
	"flag"
	"runtime"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
	"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"

// Config holds runtime configuration assembled from CLI flags.
type Config struct {
	URLsFile     string
	CookiesFile  string
	OutDir       string
	PageWorkers  int
	AssetWorkers int
	Timeout      time.Duration
	MaxRetries   int
	SkipExisting bool
	UserAgent    string
}

// Parse reads CLI flags from os.Args into a Config and returns it.
func Parse() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.URLsFile, "urls", "urls.txt", "Path to file with one URL per line")
	flag.StringVar(&cfg.CookiesFile, "cookies-file", "cookies.json", "Optional JSON cookies file (browser-extension export) for authenticated pages")
	flag.StringVar(&cfg.OutDir, "out", "pages", "Output directory for mirrored pages and assets")
	flag.IntVar(&cfg.PageWorkers, "page-workers", min(8, runtime.NumCPU()*2), "Number of pages downloaded in parallel")
	flag.IntVar(&cfg.AssetWorkers, "asset-workers", 32, "Maximum concurrent asset downloads (global)")
	flag.DurationVar(&cfg.Timeout, "timeout", 30*time.Second, "Per-request HTTP timeout")
	flag.IntVar(&cfg.MaxRetries, "retries", 3, "Max retry attempts on transient failures")
	flag.BoolVar(&cfg.SkipExisting, "skip-existing", true, "Skip pages whose output file already exists")
	flag.StringVar(&cfg.UserAgent, "user-agent", defaultUserAgent, "User-Agent header sent with requests")

	flag.Parse()
	return cfg
}
