#!/bin/sh
# Runs install.sh against a fake curl: a good download installs, a tampered one does not.
set -eu
cd "$(dirname "$0")"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin" "$tmp/src"
printf '#!/bin/sh\necho fake-cli\n' >"$tmp/src/vergecloud"
chmod +x "$tmp/src/vergecloud"
tar -czf "$tmp/archive" -C "$tmp/src" vergecloud

cat >"$tmp/bin/curl" <<'EOF'
#!/bin/sh
while [ $# -gt 0 ]; do
	case $1 in
	-o) out=$2; shift ;;
	https://*) url=$1 ;;
	esac
	shift
done
case $url in
*/v1.2.3/*.tar.gz) cp "$FAKE/archive" "$out"; echo "${url##*/}" >"$FAKE/name" ;;
*/v1.2.3/*_SHA256SUMS) echo "${SUM:-$(openssl dgst -sha256 -r "$FAKE/archive" | cut -d ' ' -f 1)}  $(cat "$FAKE/name")" >"$out" ;;
*) exit 22 ;;
esac
EOF
chmod +x "$tmp/bin/curl"
mkdir "$tmp/home"
export FAKE="$tmp" PATH="$tmp/bin:$PATH" HOME="$tmp/home" SHELL=/bin/zsh
unset ZDOTDIR XDG_DATA_HOME XDG_CONFIG_HOME

sed s/__VERSION__/1.2.3/ install.sh >"$tmp/install.sh" # as in .goreleaser.yml

INSTALL_DIR="$tmp/good dir" sh "$tmp/install.sh"
INSTALL_DIR="$tmp/good dir" sh "$tmp/install.sh" # An update adds no second line.
[ "$(grep -c 'completion zsh' "$HOME/.zshrc")" = 1 ]
(cd "$tmp" && INSTALL_DIR="it's" sh ./install.sh)
grep -q "'/.*/it'\\\\''s/vergecloud' completion zsh" "$HOME/.zshrc"
SHELL=/bin/bash INSTALL_DIR="$tmp/good dir" sh "$tmp/install.sh"
[ "$(cat "$HOME/.local/share/bash-completion/completions/vergecloud")" = fake-cli ]
[ "$("$tmp/good dir/vergecloud")" = fake-cli ]

if SUM=bad INSTALL_DIR="$tmp/bad" sh "$tmp/install.sh"; then
	echo "FAIL: installed a tampered archive" >&2
	exit 1
fi
[ ! -e "$tmp/bad" ]
echo PASS
