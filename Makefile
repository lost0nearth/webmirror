# =============================================================================
# webmirror — site mirror
#
# Typical client workflow:
#   1. Drop / edit  urls.txt
#   2. `make download`             -> mirrors every URL into ./pages
#      `make download my-folder`   -> mirrors every URL into ./my-folder
#      `make download PAGES_DIR=x` -> same, via explicit variable override
#
# All targets run inside Docker; no Go toolchain required on the host.
# =============================================================================

IMAGE        ?= webmirror
TAG          ?= latest
URLS_FILE    ?= urls.txt
COOKIES_FILE ?= cookies.json
PAGES_DIR    ?= pages
WORKDIR      := /workdir

# Pass extra binary flags through, e.g.
#   make download FLAGS="-page-workers 4 -timeout 60s"
FLAGS       ?=

# Positional folder argument: `make download my-folder` overrides PAGES_DIR.
# Any words after `download` on the command line are treated as the output
# folder name and re-declared as no-op targets so make doesn't try to build
# them. An explicit `PAGES_DIR=...` on the command line still wins because
# command-line variable assignments override Makefile assignments.
ifeq (download,$(firstword $(MAKECMDGOALS)))
  DOWNLOAD_ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
  ifneq ($(DOWNLOAD_ARGS),)
    PAGES_DIR := $(firstword $(DOWNLOAD_ARGS))
    $(eval $(DOWNLOAD_ARGS):;@:)
  endif
endif

# Run as the invoking host user so output files aren't owned by root.
UID         := $(shell id -u)
GID         := $(shell id -g)

.DEFAULT_GOAL := help

.PHONY: help build clean run download image-clean

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Targets:\n"} \
	     /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}' \
	     $(MAKEFILE_LIST)
	@echo ""
	@echo "Variables (override with VAR=value):"
	@echo "  IMAGE=$(IMAGE)  TAG=$(TAG)"
	@echo "  URLS_FILE=$(URLS_FILE)  COOKIES_FILE=$(COOKIES_FILE)  PAGES_DIR=$(PAGES_DIR)"
	@echo "  FLAGS=\"$(FLAGS)\""
	@echo ""
	@echo "Examples:"
	@echo "  make download                  # mirror into ./pages"
	@echo "  make download my-folder        # mirror into ./my-folder (positional)"
	@echo "  make download PAGES_DIR=out    # mirror into ./out (explicit var)"

build: ## Build the docker image
	docker build -t $(IMAGE):$(TAG) .

# Safe rm: refuse to follow a symlink, hardcoded directory name, absolute path
# rooted at CURDIR, and `--` to defeat option-injection via $PAGES_DIR.
clean: ## Remove the local pages/ directory (safe; refuses symlinks)
	@if [ -L "$(CURDIR)/$(PAGES_DIR)" ]; then \
	    echo "ERROR: $(CURDIR)/$(PAGES_DIR) is a symlink; refusing to remove."; \
	    exit 1; \
	fi
	@if [ -e "$(CURDIR)/$(PAGES_DIR)" ]; then \
	    echo "Removing $(CURDIR)/$(PAGES_DIR)/"; \
	    rm -rf -- "$(CURDIR)/$(PAGES_DIR)"; \
	else \
	    echo "$(PAGES_DIR)/ already absent"; \
	fi

run: ## Run the mirror (requires urls.txt; creates pages/ and cookies.json if missing)
	@test -f "$(CURDIR)/$(URLS_FILE)" || { \
	    echo "ERROR: $(URLS_FILE) not found in $(CURDIR)"; exit 1; }
	@mkdir -p "$(CURDIR)/$(PAGES_DIR)"
	@# Ensure cookies.json exists so the bind mount has a source.
	@# Empty file = no auth; that's fine for public pages.
	@touch "$(CURDIR)/$(COOKIES_FILE)"
	docker run --rm \
	    --user $(UID):$(GID) \
	    -v "$(CURDIR)/$(URLS_FILE)":"$(WORKDIR)/urls.txt":ro \
	    -v "$(CURDIR)/$(COOKIES_FILE)":"$(WORKDIR)/cookies.json":ro \
	    -v "$(CURDIR)/$(PAGES_DIR)":"$(WORKDIR)/pages" \
	    $(IMAGE):$(TAG) $(FLAGS)

download: clean build run ## Clean output dir, build image, mirror all URLs (accepts: `make download <folder>`)

image-clean: ## Remove the built docker image
	-docker rmi $(IMAGE):$(TAG)
