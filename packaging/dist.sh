#!/bin/bash
# Makes the downloads for a release in dist/. Run it with `make dist`, on macOS,
# which also provides the tools to make a Mac app.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?usage: packaging/dist.sh VERSION}

work=$(mktemp -d)
out=dist/$version
mkdir -p "$out"

build() { # os arch file
	echo "Building for $1 $2"
	CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w -X main.Version=$version" -o "$3" .
}

# The licences of everything that is inside the program.
notices=$work/THIRD-PARTY-LICENSES.txt
{
	echo "Disc '83 contains the following software and fonts."
	for target in darwin linux; do
		CGO_ENABLED=0 GOOS=$target go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' .
	done | sort -u | while read -r path ver dir; do
		printf '\n\n======== %s %s ========\n\n' "$path" "$ver"
		cat "$dir"/LICENSE*
	done
	printf '\n\n======== Go ========\n\n'
	goroot=$(go env GOROOT)
	cat "$goroot/LICENSE" 2> /dev/null || cat "$goroot/../LICENSE" # Homebrew keeps it one folder up
	for font in internal/ui/fonts/*-OFL.txt; do
		printf '\n\n======== %s ========\n\n' "$(basename "$font" -OFL.txt)"
		cat "$font"
	done
} > "$notices"

# One Mac app for Apple Silicon and Intel.
build darwin arm64 "$work/disc83-arm64"
build darwin amd64 "$work/disc83-amd64"
lipo -create -output "$work/disc83" "$work/disc83-arm64" "$work/disc83-amd64"
packaging/app.sh "$work/disc83" "$version" "$work/Disc83.app" "$notices"
ditto -c -k --keepParent "$work/Disc83.app" "$out/Disc83-$version-macos.zip"

# Linux
for pair in amd64:x86_64 arm64:arm64; do
	name=Disc83-$version-linux-${pair#*:}
	mkdir "$work/$name"
	build linux "${pair%:*}" "$work/$name/disc83"
	cp LICENSE "$notices" "$work/$name/"
	sips -z 256 256 assets/icon.png --out "$work/$name/disc83.png" > /dev/null
	COPYFILE_DISABLE=1 tar --no-xattrs --uid 0 --gid 0 -czf "$out/$name.tar.gz" -C "$work" "$name"
done

(cd "$out" && shasum -a 256 Disc83-"$version"-* > SHA256SUMS.txt)
echo
ls -lh "$out"
