set shell := ["bash", "-euo", "pipefail", "-c"]

version := `git describe --tags --always --dirty 2>/dev/null || echo dev`

# A bare `just` lists the recipes. Private, so it is not a row of its own listing.
_default:
    @just --list --unsorted

[doc('Check formatting (fails on unformatted files)')]
[group('check')]
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    out="$(gofmt -l .)"
    if [[ -n "$out" ]]; then
        echo "gofmt needed:" >&2
        echo "$out" >&2
        exit 1
    fi

[doc('Format all Go files')]
[group('check')]
fmt:
    gofmt -w .

[doc('Lint the Markdown files with rumdl and the rules in .rumdl.toml')]
[group('check')]
md-lint:
    @command -v rumdl >/dev/null || { echo "rumdl not found: install it, see https://github.com/rvben/rumdl#installation" >&2; exit 1; }
    rumdl check .

[doc('Apply the rumdl fixes to the Markdown files (rewrites them)')]
[group('check')]
md-fix:
    @command -v rumdl >/dev/null || { echo "rumdl not found: install it, see https://github.com/rvben/rumdl#installation" >&2; exit 1; }
    rumdl fmt .

[doc('Run go vet')]
[group('check')]
vet:
    go vet ./...

[doc('Run the unit tests')]
[group('check')]
test:
    go test ./...

[doc('Build the justz binary into ./justz')]
[group('build')]
build:
    go build -ldflags "-X main.version={{ version }}" -o justz ./cmd/justz

[doc('Build every release archive locally, without publishing anything')]
[group('build')]
snapshot:
    goreleaser release --snapshot --clean --skip=publish,announce

[doc('Test install.sh against a fake local release')]
[group('check')]
[unix]
test-install:
    sh scripts/test-install.sh

[doc('Test install.sh against a fake local release (skipped on Windows)')]
[group('check')]
[windows]
test-install:
    @echo "install.sh is for macOS, Linux and WSL2; skipping on Windows"

[doc('Test the pre-commit hook script: fails loudly without justz, skips only on request')]
[group('check')]
[unix]
test-hook:
    sh scripts/test-hook.sh

[doc('Test the pre-commit hook script (skipped on Windows)')]
[group('check')]
[windows]
test-hook:
    @echo "the hook script is for macOS, Linux and WSL2; skipping on Windows"

[doc('Run the shim collision checks in a clean container (needs Docker)')]
[group('check')]
[unix]
test-shim-containers:
    sh scripts/test-shim-container.sh

[doc('Test the shell completion in real bash and zsh in a container (needs Docker)')]
[group('check')]
[unix]
test-completion-containers:
    sh scripts/test-completion-container.sh

[doc('Install the published release in clean containers (needs Docker and a release)')]
[group('check')]
verify-install:
    sh scripts/verify-install.sh

[doc('Regenerate site/demo.js from the binary')]
[group('build')]
site-demo: build
    go run scripts/sitedemo.go

[doc('Fail when site/demo.js is stale')]
[group('check')]
[unix]
site-demo-check: build
    go run scripts/sitedemo.go
    git diff --exit-code site/demo.js

[doc('Fail when the terminal of the README banner is no longer real output')]
[group('check')]
[unix]
banner-check: build
    go run scripts/bannercheck.go

[doc('Fail when the README banner is stale (skipped on Windows, where the binary is justz.exe)')]
[group('check')]
[windows]
banner-check:
    @echo "banner-check: skipped on Windows"

[doc('Fail when site/demo.js is stale (skipped on Windows, where the binary is justz.exe)')]
[group('check')]
[windows]
site-demo-check:
    @echo "site-demo-check: skipped on Windows"

[doc('Run ShellCheck on every shell script git tracks')]
[group('check')]
[unix]
sh-lint:
    @command -v shellcheck >/dev/null || { echo "shellcheck not found: install it, see https://github.com/koalaman/shellcheck#installing" >&2; exit 1; }
    git ls-files -z '*.sh' | xargs -0 shellcheck

[doc('Run ShellCheck on every shell script (skipped on Windows)')]
[group('check')]
[windows]
sh-lint:
    @echo "sh-lint: skipped on Windows"

[doc('Fail when a pending release keeps the version of a skill whose files changed (needs the release tags)')]
[group('check')]
[unix]
release-check:
    sh scripts/release-check.sh

[doc('Fail when a pending release keeps the version of a changed skill (skipped on Windows)')]
[group('check')]
[windows]
release-check:
    @echo "release-check: skipped on Windows"

[doc('Compare two just releases on the fixtures and the skill probes: just just-compare 1.59.0 1.60.0')]
[group('check')]
[unix]
just-compare old new:
    sh scripts/just-compare.sh {{ quote(old) }} {{ quote(new) }}

[doc('Compare two just releases (skipped on Windows)')]
[group('check')]
[windows]
just-compare old new:
    @echo "just-compare: skipped on Windows"

[doc('Fail when a pinned tool version cannot be read, or two pins of one tool disagree')]
[group('check')]
[unix]
pins-check:
    python3 scripts/pins.py check

[doc('Fail when two pins of one tool disagree (skipped on Windows)')]
[group('check')]
[windows]
pins-check:
    @echo "pins-check: skipped on Windows"

[doc('Test the release report on fixtures')]
[group('check')]
[unix]
test-release-report:
    bash scripts/test-release-report.sh

[doc('Test the release report on fixtures (skipped on Windows)')]
[group('check')]
[windows]
test-release-report:
    @echo "test-release-report: skipped on Windows"

[doc('Print what the pins that differ between two commits bring: just release-report origin/main HEAD')]
[group('check')]
[unix]
release-report base head:
    #!/usr/bin/env bash
    set -euo pipefail
    work="$(mktemp -d "${TMPDIR:-/tmp}/release-report.XXXXXX")"
    # A break is a result to report, so go on after it.
    python3 scripts/release_report.py compare {{ quote(base) }} {{ quote(head) }} "$work" >&2 || true
    python3 scripts/release_report.py report {{ quote(base) }} {{ quote(head) }} "$work"

[doc('Print what the changed pins bring (skipped on Windows)')]
[group('check')]
[windows]
release-report base head:
    @echo "release-report: skipped on Windows"

[doc('Everything CI runs: format check, Markdown lint, ShellCheck, vet, test, build, install script, hook script, skill versions, tool pins')]
[group('check')]
ci: fmt-check md-lint sh-lint vet test build site-demo-check banner-check test-install test-hook release-check pins-check test-release-report
