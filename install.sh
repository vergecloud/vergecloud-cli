#!/bin/sh
# Installs the VergeCloud CLI release this script was published with.
# INSTALL_DIR sets the target directory (default: /usr/local/bin if writable, else ~/.local/bin).
set -eu

repo=https://github.com/vergecloud/vergecloud-cli
version=__VERSION__ # set by GoReleaser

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

# Sets up the Tab key for the user's shell.
completion() {
	case ${SHELL:-} in
	*/bash)
		file=${XDG_DATA_HOME:-$HOME/.local/share}/bash-completion/completions/vergecloud
		mkdir -p "${file%/*}" && "$1" completion bash >"$file"
		;;
	*/fish)
		file=${XDG_CONFIG_HOME:-$HOME/.config}/fish/completions/vergecloud.fish
		mkdir -p "${file%/*}" && "$1" completion fish >"$file"
		;;
	*/zsh) # Has no directory of its own for this, so it needs a line in .zshrc.
		file=${ZDOTDIR:-$HOME}/.zshrc
		bin=$(printf '%s\n' "$1" | sed "s/'/'\\\\''/g") # A quote in the path must not end the string.
		row="[ -x '$bin' ] && { (( \$+functions[compdef] )) || { autoload -Uz compinit && compinit; }; source <('$bin' completion zsh); }"
		grep -Fqxs "$row" "$file" || printf '\n# VergeCloud CLI completion\n%s\n' "$row" >>"$file"
		;;
	*) return 0 ;;
	esac && echo "Tab completion: $file (open a new terminal to use it)"
}

# Called on the last line, so a partly downloaded script does nothing.
main() {
	case $version in
	__*) fail "use the install.sh of a release: $repo/releases" ;;
	esac

	os=$(uname -s)
	case $os in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	FreeBSD) os=freebsd ;;
	MINGW* | MSYS* | CYGWIN*)
		exec powershell.exe -NoProfile -Command \
			"irm $repo/releases/download/v$version/install.ps1 | iex"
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
	dir=$(CDPATH="" cd -- "$dir" && pwd) # .zshrc needs the full path.
	# Copy then rename: replacing a running binary in place fails or corrupts it.
	cp "$tmp/vergecloud" "$dir/.vergecloud.new"
	chmod 755 "$dir/.vergecloud.new"
	mv -f "$dir/.vergecloud.new" "$dir/vergecloud"

	echo "Installed $dir/vergecloud"
	completion "$dir/vergecloud" || echo "Tab completion was not set up. See: vergecloud completion --help"
	case :$PATH: in
	*:"$dir":*) echo "Run: vergecloud login" ;;
	*) echo "Add $dir to your PATH, then run: vergecloud login" ;;
	esac
}

main
