#!/bin/sh
# Installs the VergeCloud CLI. Settings:
#   VERSION      release to install, such as 1.0.0 (default: latest stable)
#   INSTALL_DIR  target directory (default: /usr/local/bin if writable, else ~/.local/bin)
set -eu

repo=https://github.com/vergecloud/vergecloud-cli

fail() {
	echo "install: $*" >&2
	exit 1
}

fetch() {
	curl --proto '=https' --tlsv1.2 -fsSL "$@"
}

sha256() {
	if command -v sha256sum >/dev/null; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		command sha256 -q "$1" # "command" skips this function.
	fi
}

# Called on the last line, so a partly downloaded script does nothing.
main() {
	os=$(uname -s)
	case $os in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	FreeBSD) os=freebsd ;;
	MINGW* | MSYS* | CYGWIN*)
		exec powershell.exe -NoProfile -Command \
			"irm https://raw.githubusercontent.com/vergecloud/vergecloud-cli/main/install.ps1 | iex"
		;;
	*) fail "unsupported system: $os. See $repo/releases" ;;
	esac

	arch=$(uname -m)
	case $arch in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	armv6* | armv7* | armv8l) arch=arm ;;
	i386 | i686) arch=386 ;;
	*) fail "unsupported processor: $arch. See $repo/releases" ;;
	esac

	version=${VERSION:-}
	if [ -z "$version" ]; then
		# /releases/latest redirects to /releases/tag/vX.Y.Z.
		version=$(fetch -o /dev/null -w '%{url_effective}' "$repo/releases/latest") ||
			fail "cannot find the latest release"
		version=${version##*/}
	fi
	version=${version#v}

	dir=${INSTALL_DIR:-}
	if [ -z "$dir" ]; then
		dir=/usr/local/bin
		[ -w "$dir" ] || dir=$HOME/.local/bin
	fi

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	trap 'exit 1' HUP INT TERM

	file=vergecloud_${version}_${os}_${arch}.tar.gz
	echo "Downloading VergeCloud CLI $version ($os/$arch)"
	fetch -o "$tmp/$file" "$repo/releases/download/v$version/$file" || fail "download failed: $file"
	fetch -o "$tmp/sums" "$repo/releases/download/v$version/vergecloud_${version}_SHA256SUMS" ||
		fail "checksum download failed"

	want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/sums")
	[ -n "$want" ] || fail "no checksum for $file"
	[ "$(sha256 "$tmp/$file")" = "$want" ] || fail "checksum mismatch for $file"

	tar -xzf "$tmp/$file" -C "$tmp" vergecloud
	mkdir -p "$dir"
	# Copy then rename: replacing a running binary in place fails or corrupts it.
	cp "$tmp/vergecloud" "$dir/.vergecloud.new"
	chmod 755 "$dir/.vergecloud.new"
	mv -f "$dir/.vergecloud.new" "$dir/vergecloud"

	echo "Installed $dir/vergecloud"
	case :$PATH: in
	*:"$dir":*) echo "Run: vergecloud login" ;;
	*) echo "Add $dir to your PATH, then run: vergecloud login" ;;
	esac
}

main
