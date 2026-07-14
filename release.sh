#!/usr/bin/env bash
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "Usage: $0 <version> [release-notes-file]"
  echo "Example: $0 0.2.0"
  echo "         $0 0.2.0 RELEASE_NOTES.md"
  exit 1
fi

VERSION="$1"
RELEASE_NOTES="${2:-}"
AUR_DIR="$(cd "$(dirname "$0")/aur" && pwd)"
AUR_TMP=$(mktemp -d)

cleanup() { rm -rf "$AUR_TMP"; }
trap cleanup EXIT

# ── Update PKGBUILD ──
echo "==> Updating PKGBUILD to v$VERSION"
sed -i "s/^pkgver=.*/pkgver=$VERSION/" "$AUR_DIR/PKGBUILD"
sed -i "s/^pkgrel=.*/pkgrel=1/" "$AUR_DIR/PKGBUILD"

# ── Download source and compute checksum ──
echo "==> Downloading source and computing checksum"
TARBALL="$AUR_TMP/poketui-$VERSION.tar.gz"
curl -sL "https://github.com/DylanZM/Poke-Tui/archive/v$VERSION.tar.gz" -o "$TARBALL"
CHECKSUM=$(b2sum "$TARBALL" | cut -d' ' -f1)
sed -i "s/^b2sums=.*/b2sums=('$CHECKSUM')/" "$AUR_DIR/PKGBUILD"

# ── Update .SRCINFO ──
echo "==> Regenerating .SRCINFO"
makepkg --printsrcinfo > "$AUR_DIR/.SRCINFO" 2>/dev/null

# ── Commit and push to AUR ──
echo "==> Pushing to AUR"
git -C "$AUR_TMP" clone ssh://aur@aur.archlinux.org/poketui.git
cp "$AUR_DIR/PKGBUILD" "$AUR_TMP/poketui/"
cp "$AUR_DIR/.SRCINFO" "$AUR_TMP/poketui/"
git -C "$AUR_TMP/poketui" add PKGBUILD .SRCINFO
git -C "$AUR_TMP/poketui" commit -m "Update to v$VERSION"
git -C "$AUR_TMP/poketui" push origin master

# ── Tag and push to GitHub ──
echo "==> Tagging v$VERSION on GitHub"
git -C "$(dirname "$0")" add aur/PKGBUILD aur/.SRCINFO
git -C "$(dirname "$0")" commit -m "chore: bump version to v$VERSION" || true
git -C "$(dirname "$0")" tag -a "v$VERSION" -m "v$VERSION"
git -C "$(dirname "$0")" push origin main --tags

# ── Create GitHub release ──
if command -v gh &>/dev/null; then
  echo "==> Creating GitHub release"
  if [ -n "$RELEASE_NOTES" ]; then
    gh release create "v$VERSION" --title "v$VERSION" --notes-file "$RELEASE_NOTES"
  else
    gh release create "v$VERSION" --title "v$VERSION" --generate-notes
  fi
else
  echo "==> gh CLI not found. Create the release manually at:"
  echo "    https://github.com/DylanZM/Poke-Tui/releases/new?tag=v$VERSION"
fi

echo ""
echo "Done! v$VERSION released on AUR and GitHub."
