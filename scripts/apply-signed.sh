#!/usr/bin/env sh
# Checks the Windows archives that SignPath returned, puts them in place of the unsigned ones
# in dist/, updates their lines in the checksums file, and uploads both to the draft release.
# Called by the release workflow after the signing request:
#   apply-signed.sh <tag> <version> <signed-dir> <dist-dir>
set -eu

tag="$1" version="$2" signed="$3" dist="$4"
sums="$dist/justz-$version-checksums.txt"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

[ -f "$sums" ] || { echo "missing $sums" >&2; exit 1; }

for arch in amd64 arm64; do
    name="justz-$version-windows-$arch.zip"
    [ -f "$signed/$name" ] || { echo "SignPath returned no $name" >&2; exit 1; }

    # The signed archive holds the same files as the one that was built.
    unzip -Z1 "$dist/$name" | sort > "$work/built.txt"
    unzip -Z1 "$signed/$name" | sort > "$work/signed.txt"
    if ! cmp -s "$work/built.txt" "$work/signed.txt"; then
        echo "$name: the signed archive has other files than the built one" >&2
        diff "$work/built.txt" "$work/signed.txt" >&2 || true
        exit 1
    fi

    # justz.exe carries an Authenticode signature issued to SignPath Foundation.
    rm -rf "$work/exe" && mkdir "$work/exe"
    unzip -q "$signed/$name" justz.exe -d "$work/exe"
    python3 -I - "$work/exe/justz.exe" <<'PY'
import struct, sys
path = sys.argv[1]
data = open(path, "rb").read()
pe = struct.unpack_from("<I", data, 0x3C)[0]
if data[pe:pe + 4] != b"PE\0\0":
    sys.exit(f"{path}: not a PE file")
opt = pe + 24
magic = struct.unpack_from("<H", data, opt)[0]
# The data directories start after the standard and Windows-specific fields;
# entry 4 is the certificate table.
dirs = opt + (112 if magic == 0x20B else 96)
offset, size = struct.unpack_from("<II", data, dirs + 4 * 8)
if size == 0:
    sys.exit(f"{path}: not signed")
if b"SignPath Foundation" not in data[offset:offset + size]:
    sys.exit(f"{path}: signed, but not with a SignPath Foundation certificate")
print(f"{path}: signed by SignPath Foundation")
PY

    cp "$signed/$name" "$dist/$name"
    hash="$(sha256sum "$dist/$name" | cut -d' ' -f1)"
    awk -v n="$name" -v h="$hash" '$2 == n { $0 = h "  " n; found = 1 } { print } END { if (!found) exit 1 }' \
        "$sums" > "$work/sums" || { echo "$name is not in $sums" >&2; exit 1; }
    cp "$work/sums" "$sums"
done

gh release upload "$tag" \
    "$dist/justz-$version-windows-amd64.zip" \
    "$dist/justz-$version-windows-arm64.zip" \
    "$sums" \
    --clobber
