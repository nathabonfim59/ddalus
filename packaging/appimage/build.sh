#!/usr/bin/env bash
# Assemble dist/ddalus-$VERSION-x86_64.AppImage from build/ (run `make build`
# first, or use `make appimage`).
#
# An AppImage is the AppImage type-2 runtime with a squashfs image of the
# app directory appended. The runtime is the only third-party binary used:
# it is pinned to release 20251108 by SHA-256. That hash was checked against
# the release's GPG signature (key 570C77ACEA40C0F1B758902CBF96CCA56490F695,
# published as signing-pubkey.asc in github.com/AppImage/type2-runtime).
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
version="${VERSION:-0.1.0}"
runtime_tag=20251108
runtime_url="https://github.com/AppImage/type2-runtime/releases/download/${runtime_tag}/runtime-x86_64"
runtime_sha256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d

command -v mksquashfs >/dev/null || { echo "mksquashfs not found: install squashfs-tools" >&2; exit 1; }
for f in build/ddalus build/ddalus-helper; do
	[ -x "$root/$f" ] || { echo "$f missing: run make build" >&2; exit 1; }
done

runtime="$root/build/appimage-runtime-${runtime_tag}"
if [ ! -f "$runtime" ]; then
	echo "downloading AppImage runtime ${runtime_tag}"
	curl -sSfL -o "$runtime.part" "$runtime_url"
	mv "$runtime.part" "$runtime"
fi
if ! echo "${runtime_sha256}  ${runtime}" | sha256sum -c --quiet -; then
	echo "AppImage runtime checksum mismatch; deleting it" >&2
	rm -f "$runtime"
	exit 1
fi

appdir="$root/build/AppDir"
rm -rf "$appdir"
install -Dm755 "$root/build/ddalus"        "$appdir/usr/bin/ddalus"
install -Dm755 "$root/build/ddalus-helper" "$appdir/usr/lib/ddalus/ddalus-helper"
install -Dm755 "$root/packaging/appimage/AppRun" "$appdir/AppRun"
install -Dm644 "$root/packaging/io.github.nathabonfim59.ddalus.desktop" "$appdir/io.github.nathabonfim59.ddalus.desktop"
install -Dm644 "$root/packaging/icons/io.github.nathabonfim59.ddalus.svg" "$appdir/io.github.nathabonfim59.ddalus.svg"
install -Dm644 "$root/packaging/icons/io.github.nathabonfim59.ddalus.svg" \
	"$appdir/usr/share/icons/hicolor/scalable/apps/io.github.nathabonfim59.ddalus.svg"
install -Dm644 "$root/LICENSE" "$appdir/usr/share/licenses/ddalus/LICENSE"
ln -s io.github.nathabonfim59.ddalus.svg "$appdir/.DirIcon"

squash="$root/build/ddalus.squashfs"
rm -f "$squash"
mksquashfs "$appdir" "$squash" -root-owned -noappend -comp zstd -quiet >/dev/null

mkdir -p "$root/dist"
out="$root/dist/ddalus-${version}-x86_64.AppImage"
cat "$runtime" "$squash" > "$out.part"
chmod 755 "$out.part"
mv "$out.part" "$out"
echo "created $out"
