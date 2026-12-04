#!/bin/sh
# Builds an AppImage from a Linux binary built by GoReleaser.
#
#   packaging/appimage.sh fetch
#       downloads appimagetool and the AppImage runtimes into build/appimage/
#   packaging/appimage.sh BINARY GOARCH VERSION OUTDIR
#       packs BINARY (GOARCH amd64 or arm64) into OUTDIR
set -eu

here=$(cd "$(dirname "$0")" && pwd)
tools=build/appimage
host=$(uname -m)
# Extracted once, so builds running side by side share it without FUSE.
tool=$tools/appimagetool/AppRun
url=https://github.com/AppImage

if [ "$1" = fetch ]; then
	mkdir -p "$tools"
	curl -fsSL -o "$tools/appimagetool.AppImage" \
		"$url/appimagetool/releases/download/continuous/appimagetool-$host.AppImage"
	chmod +x "$tools/appimagetool.AppImage"
	(cd "$tools" && rm -rf squashfs-root appimagetool &&
		./appimagetool.AppImage --appimage-extract >/dev/null && mv squashfs-root appimagetool)
	for arch in x86_64 aarch64; do
		curl -fsSL -o "$tools/runtime-$arch" "$url/type2-runtime/releases/download/continuous/runtime-$arch"
	done
	exit
fi

bin=$1 version=$3 out=$4
case $2 in
amd64) arch=x86_64 ;;
arm64) arch=aarch64 ;;
*)
	echo "appimage.sh: no AppImage for $2" >&2
	exit 1
	;;
esac
runtime=$tools/runtime-$arch
mkdir -p "$out"

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
app=$dir/chomp-it.AppDir
mkdir -p "$app/usr/bin" "$app/usr/share/man/man6"
cp "$bin" "$app/usr/bin/chomp-it"
cp "$here/chomp-it.desktop" "$here/chomp-it.svg" "$app/"
cp "$here/chomp-it.svg" "$app/.DirIcon"
cp "$here/../docs/chomp-it.6" "$app/usr/share/man/man6/"
cat >"$app/AppRun" <<'RUN'
#!/bin/sh
exec "$(dirname "$(readlink -f "$0")")/usr/bin/chomp-it" "$@"
RUN
chmod +x "$app/AppRun"

ARCH=$arch VERSION=$version \
	"$tool" --no-appstream --runtime-file "$runtime" "$app" \
	"$out/chomp-it_${version}_linux_$arch.AppImage"
