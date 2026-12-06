#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
fail(){ echo "ERROR: $*" >&2; exit 1; }
[[ $(id -u) == 0 && $(hostname -s) == dockeradm && $(uname -m) == x86_64 ]] || fail 'Run as root on dockeradm.'
cd "$(dirname "${BASH_SOURCE[0]}")/.."
REPO=gigabytegrove/zero1local-desktop
VERSION=0.1.0-beta.11
TAG=v$VERSION
SHA=$(git rev-parse HEAD)
SHORT=${SHA:0:12}
BASE=6d30bb6439f2a8345e39a391459f6651e875f517
[[ $(git branch --show-current) == development/zero1desktop-brand-beta11 ]] || fail 'Wrong source branch.'
git diff --exit-code HEAD --
git merge-base --is-ancestor "$BASE" "$SHA"
WORK=$(mktemp -d /root/zero1desktop-beta11.XXXXXXXX)
OUT="$WORK/dist"
mkdir -p "$OUT"
exec > >(tee "$WORK/build.log") 2>&1
trap 'echo "FAILED at line $LINENO; log: $WORK/build.log" >&2' ERR
exec 9>/root/zero1desktop-release.lock
flock -n 9 || fail 'Another Desktop release build is active.'
export GOTOOLCHAIN=auto GOFLAGS=-mod=readonly GIT_TERMINAL_PROMPT=0
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=credential.helper GIT_CONFIG_VALUE_0='' GIT_CONFIG_KEY_1=credential.helper GIT_CONFIG_VALUE_1='!gh auth git-credential'
gh auth status --hostname github.com
git fetch origin main
MAIN=$(git rev-parse origin/main)
[[ "$MAIN" == "$BASE" || "$MAIN" == "$SHA" ]] || fail 'Main changed unexpectedly.'
if gh release view "$TAG" --repo "$REPO" >/dev/null 2>&1; then fail 'Release already exists; will not overwrite.'; fi
ROOT=$PWD
node --check internal/companion/ui/app.js
node --check internal/companion/ui/startup.js
node --test tests/*.test.mjs
go mod verify
go test -race -count=1 ./...
go vet ./...
cd desktop
pkg-config --modversion gtk+-3.0
pkg-config --modversion webkit2gtk-4.1
go mod verify
CGO_ENABLED=1 dbus-run-session -- xvfb-run -a go test -tags gtk3 -count=1 ./...
CGO_ENABLED=1 go vet -tags gtk3 ./...
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -tags gtk3 -trimpath -ldflags "-X main.currentVersion=$VERSION" -o "$WORK/zero1local-desktop" .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -X main.currentVersion=$VERSION" -o "$WORK/Zero1Local-Desktop.exe" .
LINUX=$(file "$WORK/zero1local-desktop")
WINDOWS=$(file "$WORK/Zero1Local-Desktop.exe")
[[ "$LINUX" == *"ELF 64-bit"* && "$LINUX" == *"x86-64"* ]]
[[ "$WINDOWS" == *"PE32+"* && "$WINDOWS" == *"x86-64"* ]]
go version -m "$WORK/zero1local-desktop"
go version -m "$WORK/Zero1Local-Desktop.exe"
cd "$ROOT"
git diff --exit-code HEAD --
mkdir "$WORK/prior"
OLD=Zero1Local-Desktop-6d30bb6439f2-linux-amd64.deb
gh release download v0.1.0-beta.10 --repo "$REPO" --pattern "$OLD" --dir "$WORK/prior"
printf '%s  %s\n' 1da9754e15d530ccc81f3a7024d4fb6f17e117b2422852e6c580ed7de50a02ca "$WORK/prior/$OLD" | sha256sum -c -
PKG="$WORK/debian"
dpkg-deb --raw-extract "$WORK/prior/$OLD" "$PKG"
[[ -f "$PKG/usr/bin/zero1local-desktop" && ! -L "$PKG/usr/bin/zero1local-desktop" ]]
install -m 0755 "$WORK/zero1local-desktop" "$PKG/usr/bin/zero1local-desktop"
ln -s zero1local-desktop "$PKG/usr/bin/zero1desktop"
DEBVERSION="0.1.0~beta11+git$SHORT"
python3 - "$PKG" "$DEBVERSION" <<'PY'
import hashlib, pathlib, re, sys
root=pathlib.Path(sys.argv[1])
control=root/"DEBIAN/control"
launchers=list((root/"usr/share/applications").glob("*.desktop"))
assert launchers,"Missing desktop launcher"
for launcher in launchers:
    original=launcher.read_text()
    updated=original.replace("Zero1Local Desktop","Zero1Desktop").replace("Zero1Local-Desktop","Zero1Desktop")
    updated=re.sub(r"^(Name(?:\[[^\]]+\])?)=.*$",r"\1=Zero1Desktop",updated,flags=re.M)
    launcher.write_text(updated)
    assert "Name=Zero1Desktop" in updated
text,n=re.subn(r"^Version:.*$", "Version: "+sys.argv[2],control.read_text().replace("Zero1Local Desktop","Zero1Desktop").replace("Zero1Local-Desktop","Zero1Desktop"),flags=re.M)
assert n==1
files=[p for p in sorted(root.rglob("*")) if p.relative_to(root).parts[0]!="DEBIAN" and p.is_file() and not p.is_symlink()]
size=(sum(p.stat().st_size for p in files)+1023)//1024
text=re.sub(r"^Installed-Size:.*$","",text,flags=re.M).rstrip()+"\nInstalled-Size: "+str(size)+"\n"
control.write_text(text)
(root/"DEBIAN/md5sums").write_text("".join(hashlib.md5(p.read_bytes()).hexdigest()+"  "+p.relative_to(root).as_posix()+"\n" for p in files))
PY
# Preserve single control stanza: remove blank lines left by the old size field.
sed -i '/^$/d' "$PKG/DEBIAN/control"
DEB="$OUT/Zero1Desktop-$SHORT-linux-amd64.deb"
dpkg-deb --root-owner-group --build "$PKG" "$DEB"
[[ $(dpkg-deb -f "$DEB" Package) == zero1local-desktop ]]
[[ $(dpkg-deb -f "$DEB" Architecture) == amd64 ]]
[[ $(dpkg-deb -f "$DEB" Version) == "$DEBVERSION" ]]
dpkg-deb -x "$DEB" "$WORK/verified-deb"
cmp "$WORK/zero1local-desktop" "$WORK/verified-deb/usr/bin/zero1local-desktop"
[[ $(readlink "$WORK/verified-deb/usr/bin/zero1desktop") == zero1local-desktop ]]
# Existing Debian updaters recognize only the historical filename.
cp "$DEB" "$OUT/Zero1Local-Desktop-$SHORT-linux-amd64.deb"
cmp "$DEB" "$OUT/Zero1Local-Desktop-$SHORT-linux-amd64.deb"
printf 'Zero1Desktop %s\nSource: %s\nExtract the portable archive before launching the executable. Debian installations use the DEB.\n' "$VERSION" "$SHA" > "$WORK/README.txt"
tar -C "$WORK" -czf "$OUT/Zero1Desktop-$SHORT-linux-amd64.tar.gz" zero1local-desktop README.txt
tar -C "$WORK" -czf "$OUT/Zero1Local-Desktop-Updater-linux-amd64.tar.gz" zero1local-desktop
(cd "$WORK"; zip -q "$OUT/Zero1Desktop-$SHORT-windows-amd64.zip" Zero1Local-Desktop.exe README.txt; zip -q "$OUT/Zero1Local-Desktop-Updater-windows-amd64.zip" Zero1Local-Desktop.exe)
[[ $(tar -tzf "$OUT/Zero1Local-Desktop-Updater-linux-amd64.tar.gz") == zero1local-desktop ]]
[[ $(unzip -Z1 "$OUT/Zero1Local-Desktop-Updater-windows-amd64.zip") == Zero1Local-Desktop.exe ]]
(cd "$OUT"; sha256sum *.deb *.tar.gz *.zip > SHA256SUMS; sha256sum -c SHA256SUMS)
gh release create "$TAG" --repo "$REPO" --target "$SHA" --draft --prerelease --title "Zero1Desktop $TAG" --notes-file "$ROOT/docs/releases/$TAG.md" "$OUT/"*
mkdir "$WORK/remote"
gh release download "$TAG" --repo "$REPO" --dir "$WORK/remote"
(cd "$WORK/remote"; cmp SHA256SUMS "$OUT/SHA256SUMS"; sha256sum -c SHA256SUMS)
git push origin "$SHA:refs/heads/main"
gh release edit "$TAG" --repo "$REPO" --draft=false --prerelease --latest=false
gh release view "$TAG" --repo "$REPO" --json tagName,isDraft,isPrerelease,url
printf '\nZERO1DESKTOP_BETA11_PUBLISHED\nSource: %s\nLog: %s\n' "$SHA" "$WORK/build.log"
