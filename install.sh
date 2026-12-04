#!/bin/sh
set -eu

if ! command -v curl >/dev/null 2>&1; then
	printf '%s\n' "arrk installation requires curl." >&2
	exit 1
fi
if ! command -v tar >/dev/null 2>&1; then
	printf '%s\n' "arrk installation requires tar." >&2
	exit 1
fi

os=$(uname -s | tr '[:upper:]' '[:lower:]')
machine=$(uname -m | tr '[:upper:]' '[:lower:]')
case "$os" in
	darwin|linux) ;;
	*) printf 'Unsupported operating system: %s\n' "$os" >&2; exit 1 ;;
esac
case "$machine" in
	x86_64|amd64) arch=amd64 ;;
	aarch64|arm64) arch=arm64 ;;
	*) printf 'Unsupported processor architecture: %s\n' "$machine" >&2; exit 1 ;;
esac

asset="arrk_${os}_${arch}.tar.gz"
release_base="https://github.com/aarontully/arrk/releases"
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

if [ -n "${ARRK_VERSION:-}" ]; then
	base_url="$release_base/download/$ARRK_VERSION"
	if ! curl -fsSL "$base_url/$asset" -o "$tmp_dir/$asset"; then
		printf 'Could not download arrk version %s for %s/%s.\n' "$ARRK_VERSION" "$os" "$arch" >&2
		exit 1
	fi
else
	base_url="$release_base/latest/download"
	if ! curl -fsSL "$base_url/$asset" -o "$tmp_dir/$asset" 2>/dev/null; then
		releases=$(curl -fsSL -H 'Accept: application/vnd.github+json' \
			'https://api.github.com/repos/aarontully/arrk/releases?per_page=1') || {
			printf '%s\n' 'Could not find a published arrk release.' >&2
			exit 1
		}
		release_version=$(printf '%s\n' "$releases" | sed -n 's/^[[:space:]]*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
		if [ -z "$release_version" ]; then
			printf '%s\n' 'Could not find a published arrk release.' >&2
			exit 1
		fi
		base_url="$release_base/download/$release_version"
		printf 'No stable release is available; using %s.\n' "$release_version" >&2
		curl -fsSL "$base_url/$asset" -o "$tmp_dir/$asset"
	fi
fi
curl -fsSL "$base_url/checksums.txt" -o "$tmp_dir/checksums.txt"

expected=$(awk -v file="$asset" '$2 == file { print $1; found=1 } END { if (!found) exit 1 }' "$tmp_dir/checksums.txt") || {
	printf 'No checksum found for %s in the release.\n' "$asset" >&2
	exit 1
}
if command -v sha256sum >/dev/null 2>&1; then
	actual=$(sha256sum "$tmp_dir/$asset" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then
	actual=$(shasum -a 256 "$tmp_dir/$asset" | awk '{print $1}')
else
	printf '%s\n' "arrk installation requires sha256sum or shasum to verify the download." >&2
	exit 1
fi
if [ "$expected" != "$actual" ]; then
	printf '%s\n' "The downloaded arrk archive failed its SHA-256 check." >&2
	exit 1
fi

tar -xzf "$tmp_dir/$asset" -C "$tmp_dir" arrk
install_dir=${INSTALL_DIR:-"$HOME/.local/bin"}
mkdir -p "$install_dir"
cp "$tmp_dir/arrk" "$install_dir/arrk"
chmod 755 "$install_dir/arrk"

printf 'Installed arrk to %s/arrk\n' "$install_dir"
case ":${PATH}:" in
	*":${install_dir}:"*) ;;
	*) printf 'Add %s to your PATH to run arrk from any directory.\n' "$install_dir" ;;
esac
