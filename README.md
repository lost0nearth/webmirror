# webmirror

Mirror a list of web pages — HTML plus all referenced images, scripts, and
stylesheets — to a local folder for offline reading. Pages are downloaded in
parallel; assets are deduplicated and downloaded with a global concurrency
cap; failed transfers are retried with exponential backoff.

Runs entirely inside Docker. No Go toolchain required on the host.

---

## Prerequisites

- **Docker** (Desktop on macOS/Windows, or Docker Engine on Linux)
- **GNU make** (preinstalled on macOS and most Linux distros)

That's it.

---

## Quick start

```bash
# 1. Put one URL per line in urls.txt
$ cat urls.txt
https://example.com/page-1
https://example.com/page-2

# 2. Mirror everything (into the default ./pages/ folder)
$ make download

# ...or into a custom folder — pass the name as a positional argument:
$ make download my-folder
# Equivalent to: make download PAGES_DIR=my-folder
```

`make download` does three things in order:

1. **`clean`** — safely removes any existing output directory (`./pages/` by
   default, or the folder you named).
2. **`build`** — builds the Docker image (cached on subsequent runs).
3. **`run`** — mounts `urls.txt` (read-only) and a fresh output directory
   (read-write) into the container, then runs the mirror.

When it finishes, the output directory contains:

```
pages/
├── page-1.html
├── page-2.html
└── assets/
    ├── images/...
    ├── _next/static/...
    └── ...
```

Open any `*.html` file in a browser — it loads its assets from `./assets/`
without hitting the network.

---

## `urls.txt` format

- One URL per line.
- Blank lines are ignored.
- Lines beginning with `#` are treated as comments.

```
# Chapter 1
https://example.com/foo

# Chapter 2
https://example.com/bar
```

---

## Authenticated pages (`cookies.json`)

If a target page requires you to be logged in (or sits behind Cloudflare
bot-protection), create a `cookies.json` file at the repo root containing
your browser's cookies. The file is **gitignored**.

**How to populate it:**

1. Install a cookie-export browser extension such as
   [Cookie-Editor](https://cookie-editor.com/) or
   [EditThisCookie](https://www.editthiscookie.com/).
2. Open the target site in your browser and log in normally.
3. Open the extension on that tab → choose **Export → JSON** (Cookie-Editor)
   or click the **Export** icon (EditThisCookie).
4. Paste the result into `cookies.json` at the repo root.

The expected shape is a JSON array of cookie objects — only `name` and
`value` are used; the rest (`domain`, `path`, `expirationDate`, …) is
tolerated and ignored:

```json
[
  {"name": "token",        "value": "eyJhbGc...", "domain": "example.com", "path": "/"},
  {"name": "cf_clearance", "value": "abc123...",  "domain": "example.com", "path": "/"},
  {"name": "csrf-token",   "value": "xyz...",     "domain": "example.com", "path": "/"}
]
```

You can include every cookie the extension exports — sending extras is
harmless. The ones that typically matter:

| Cookie | Purpose |
|---|---|
| `token` | The site's auth JWT (Firebase, Auth0, etc.). **The login.** |
| `cf_clearance` | Cloudflare anti-bot clearance. Needed if the site is on Cloudflare. |
| `csrf-token`, `session`, etc. | Site-specific session state. Include if present. |

**Important: User-Agent pairing.** Cloudflare binds `cf_clearance` to the
User-Agent that issued it. If you got a `cf_clearance` cookie while using
Chrome 147 on macOS, requests must send the same UA. Check your DevTools
request's `user-agent` header and pass it via `FLAGS`:

```bash
make download FLAGS='-user-agent "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36"'
```

If `cookies.json` is missing or empty, the mirror runs in unauthenticated
mode (fine for public pages). On startup the log line `auth: using cookies
from cookies.json (N bytes)` or `auth: none` tells you which mode you're in.

**Cookies expire.** Auth JWTs typically last an hour; `cf_clearance` lasts
hours to days. If pages start coming back empty or with login walls again,
re-export `cookies.json` from your browser.

---

## Configuration

Pass binary flags via the `FLAGS` variable:

```bash
make download FLAGS="-page-workers 4 -timeout 60s -retries 5"
```

| Flag | Default | Meaning |
|---|---|---|
| `-urls`           | `urls.txt`              | Path to the URL list (inside the container: `/workdir/urls.txt`) |
| `-cookies-file`   | `cookies.json`          | Optional JSON cookies file (inside the container: `/workdir/cookies.json`) |
| `-out`            | `pages`                 | Output directory (inside the container: `/workdir/pages`) |
| `-page-workers`   | `min(8, NumCPU * 2)`    | Pages downloaded in parallel |
| `-asset-workers`  | `32`                    | Global cap on concurrent asset downloads |
| `-timeout`        | `30s`                   | Per-phase HTTP timeout (dial / TLS / response headers) |
| `-retries`        | `3`                     | Retry attempts on transient failures (5xx, 429, network errors) |
| `-skip-existing`  | `true`                  | Skip pages whose output file already exists (resumability) |
| `-user-agent`     | Chrome 124 UA           | `User-Agent` header for all requests |

Override Make variables similarly:

```bash
make download IMAGE=my-mirror TAG=v1 URLS_FILE=other-urls.txt PAGES_DIR=out
```

For the common case of just changing the output folder, the positional
shorthand is equivalent:

```bash
make download out
```

---

## Make targets

```bash
make help          # list all targets (default)
make build         # build the docker image
make clean              # safely remove ./pages/ (or $PAGES_DIR)
make run                # run without cleaning (incremental — honors -skip-existing)
make download           # clean + build + run  (the main workflow)
make download FOLDER    # same, but mirror into ./FOLDER instead of ./pages
make image-clean        # remove the built docker image
```

---

## Troubleshooting

**`context deadline exceeded ... while reading body`**
A slow CDN edge took longer than `-timeout` to start sending. Bump it:
```bash
make download FLAGS="-timeout 60s"
```

**`status 429` or repeated retries on the same host**
You're being rate-limited. Lower concurrency:
```bash
make download FLAGS="-page-workers 2 -asset-workers 8"
```

**Output files owned by `root`**
The Makefile already passes `--user $(id -u):$(id -g)` to `docker run`, so
files should be owned by your host user. If you've edited the Makefile and
removed that flag, restore it.

**Saved pages are empty or contain a login/paywall instead of the real content**
The site requires authentication. Populate `cookies.json` (see [Authenticated
pages](#authenticated-pages-cookiesjson)) and re-run. Check the startup log
for `auth: using cookies from cookies.json (N bytes)` to confirm cookies are
loaded.

**Saved pages still empty even with `cookies.json`**
Most likely your `cf_clearance` cookie was issued for a different
User-Agent. Either copy your browser's exact UA into `FLAGS="-user-agent ..."`
or re-export `cookies.json` while your browser uses our default UA.

**Re-run a partial mirror without re-downloading what's already there**
```bash
make run        # skips existing pages, only fetches missing assets
```

---

## Project layout

```
.
├── cmd/
│   └── webmirror/
│       └── main.go              # entry: flags, signal-aware ctx, page worker pool
├── internal/
│   ├── atomicfile/
│   │   └── atomicfile.go        # atomic file writer (temp file + rename)
│   ├── config/
│   │   └── config.go            # Config struct + CLI flag parsing
│   ├── inputs/
│   │   ├── urls.go              # ReadURLs(urls.txt)
│   │   └── cookies.go           # ReadCookies(cookies.json)
│   ├── httpc/
│   │   ├── client.go            # Client + Options + transport setup
│   │   ├── get.go               # (*Client).Get  — in-memory responses
│   │   ├── download.go          # (*Client).DownloadTo — streamed to disk
│   │   └── retry.go             # backoff + jitter, isRetryableStatus
│   ├── asset/
│   │   ├── downloader.go        # Downloader: dedup, semaphore, fetch
│   │   └── rewrite.go           # img/script/link + srcset rewriting
│   └── mirror/
│       ├── mirror.go            # Mirror.Page: fetch → rewrite → save
│       └── filename.go          # URL → on-disk filename mapping
├── Dockerfile                   # multi-stage build → distroless runtime
├── Makefile                     # client-facing workflow
├── urls.txt                     # input: one URL per line
├── cookies.json                 # input (optional, gitignored): auth cookies
└── pages/                       # output (gitignored)
```

**Concurrency model.** N page workers consume URLs from a channel; a single
shared `asset.Downloader` deduplicates assets across all pages via a
`sync.Map` of `sync.Once` and bounds total concurrent asset downloads with
a buffered-channel semaphore. Atomic writes (`internal/atomicfile`) ensure
no partial files survive a crash or `^C`.

**Package dependencies.** `cmd/webmirror` → `config`, `inputs`, `httpc`,
`asset`, `mirror`. `mirror` → `httpc`, `asset`, `atomicfile`. `asset` →
`httpc`. `httpc` → `atomicfile`. No cycles.
