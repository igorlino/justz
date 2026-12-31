#!/bin/sh
# Render the winget manifests for a release.
#
#   scripts/render-winget.sh <version> <release-date> <checksums-file> <out-dir>
#
# <version> is the plain version (no leading v), <release-date> is the day the
# release was published (YYYY-MM-DD), and <checksums-file> is the
# justz-<version>-checksums.txt asset of the release. The three manifests of
# igorlino.justz go to <out-dir>, which is created. They are the files that
# microsoft/winget-pkgs holds in manifests/i/igorlino/justz/<version>/.
set -eu

[ $# -eq 4 ] || { echo "usage: $0 <version> <release-date> <checksums-file> <out-dir>" >&2; exit 2; }
version="$1"
released="$2"
checksums="$3"
out="$4"
repo="igorlino/justz"
id="igorlino.justz"
schema="1.28.0"

case "$released" in
    [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]) ;;
    *) echo "render-winget: $released is not a date like 2026-12-31" >&2; exit 2 ;;
esac

# winget writes a hash in upper case.
sum() {
    archive="justz-${version}-windows-$1.zip"
    s="$(grep " ${archive}\$" "$checksums" | cut -d ' ' -f 1 | tr 'a-f' 'A-F')"
    [ -n "$s" ] || { echo "render-winget: $archive is not in $checksums" >&2; exit 1; }
    printf '%s' "$s"
}
url() { printf 'https://github.com/%s/releases/download/v%s/justz-%s-windows-%s.zip' "$repo" "$version" "$version" "$1"; }

amd64="$(sum amd64)"
arm64="$(sum arm64)"

mkdir -p "$out"

cat > "$out/$id.installer.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.${schema}.schema.json

PackageIdentifier: ${id}
PackageVersion: ${version}
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
- RelativeFilePath: justz.exe
  PortableCommandAlias: justz
ReleaseDate: ${released}
Dependencies:
  PackageDependencies:
  - PackageIdentifier: Casey.Just
Installers:
- Architecture: x64
  InstallerUrl: $(url amd64)
  InstallerSha256: ${amd64}
- Architecture: arm64
  InstallerUrl: $(url arm64)
  InstallerSha256: ${arm64}
ManifestType: installer
ManifestVersion: ${schema}
EOF

cat > "$out/$id.locale.en-US.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.${schema}.schema.json

PackageIdentifier: ${id}
PackageVersion: ${version}
PackageLocale: en-US
Publisher: Igor Lino
PublisherUrl: https://github.com/igorlino
PublisherSupportUrl: https://github.com/${repo}/issues
PackageName: justz
PackageUrl: https://github.com/${repo}
License: MIT
LicenseUrl: https://github.com/${repo}/blob/main/LICENSE
ShortDescription: Help, checks, shims and completion for just
Description: justz adds a data-driven help system, documentation checks, command shims and shell completion to the just task runner. It renders grouped help from a justfile or its command registry, checks that recipes are documented, registers a shim such as tz that runs a project's justfile from any directory, and completes group and command names in zsh and bash.
Moniker: justz
Tags:
- just
- justfile
- task-runner
- cli
ReleaseNotesUrl: https://github.com/${repo}/releases/tag/v${version}
ManifestType: defaultLocale
ManifestVersion: ${schema}
EOF

cat > "$out/$id.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.${schema}.schema.json

PackageIdentifier: ${id}
PackageVersion: ${version}
DefaultLocale: en-US
ManifestType: version
ManifestVersion: ${schema}
EOF
