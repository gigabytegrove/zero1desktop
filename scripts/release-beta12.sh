#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
fail(){ echo "ERROR: $*" >&2; exit 1; }
[[ $(id -u) == 0 && $(hostname -s) == dockeradm && $(uname -m) == x86_64 ]] || fail 'Run as root on dockeradm.'
cd "$(dirname "${BASH_SOURCE[0]}")/.."
OLD_REPO=gigabytegrove/zero1local-desktop
NEW_REPO=gigabytegrove/zero1desktop
REPO_ID=1455812218
REPO="$OLD_REPO"
VERSION=0.1.0-beta.12
TAG=v$VERSION
SHA=$(git rev-parse HEAD)
SHORT=${SHA:0:12}
BASE=2618217604eda420bc272b0b32c4ca41b46b4edc
[[ $(git branch --show-current) == development/canonical-zero1desktop-beta12 ]] || fail 'Wrong source branch.'
git diff --exit-code HEAD --
git merge-base --is-ancestor "$BASE" "$SHA"
WORK=$(mktemp -d /root/zero1desktop-beta12.XXXXXXXX)
OUT="$WORK/dist"
mkdir -p "$OUT"
exec > >(tee "$WORK/build.log") 2>&1
trap 'echo "FAILED at line $LINENO; log: $WORK/build.log" >&2' ERR
exec 9>/root/zero1desktop-release.lock
flock -n 9 || fail 'Another Desktop release build is active.'
export GOTOOLCHAIN=auto GOFLAGS=-mod=readonly GIT_TERMINAL_PROMPT=0
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=credential.helper GIT_CONFIG_VALUE_0='' GIT_CONFIG_KEY_1=credential.helper GIT_CONFIG_VALUE_1='!gh auth git-credential'
gh auth status --hostname github.com
[[ $(gh api "repos/$OLD_REPO" --jq .id) == "$REPO_ID" ]] || fail "Repository identity mismatch."
[[ $(gh api "repos/$OLD_REPO" --jq .permissions.admin) == true ]] || fail "Repository administrator access required for rename."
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
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -X main.currentVersion=$VERSION" -o "$WORK/Zero1Desktop.exe" .
LINUX=$(file "$WORK/zero1local-desktop")
WINDOWS=$(file "$WORK/Zero1Desktop.exe")
[[ "$LINUX" == *"ELF 64-bit"* && "$LINUX" == *"x86-64"* ]]
[[ "$WINDOWS" == *"PE32+"* && "$WINDOWS" == *"x86-64"* ]]
go version -m "$WORK/zero1local-desktop"
go version -m "$WORK/Zero1Desktop.exe"
cd "$ROOT"
git diff --exit-code HEAD --
mkdir "$WORK/prior"
OLD=Zero1Desktop-2618217604ed-linux-amd64.deb
gh release download v0.1.0-beta.11 --repo "$REPO" --pattern "$OLD" --dir "$WORK/prior"
printf '%s  %s\n' 3d445335deedb2d06b8bf83cd58dba7aa17d519fc0635ed0ddc8bfc67e759a3f "$WORK/prior/$OLD" | sha256sum -c -
PKG="$WORK/debian"
dpkg-deb --raw-extract "$WORK/prior/$OLD" "$PKG"
[[ -f "$PKG/usr/bin/zero1local-desktop" && ! -L "$PKG/usr/bin/zero1local-desktop" ]]
install -m 0755 "$WORK/zero1local-desktop" "$PKG/usr/bin/zero1local-desktop"
[[ $(readlink "$PKG/usr/bin/zero1desktop") == zero1local-desktop ]] || fail "Expected existing compatibility link."
DEBVERSION="0.1.0~beta12+git$SHORT"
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

printf 'Zero1Desktop %s\nSource: %s\nExtract the portable archive before launching the executable. Debian installations use the DEB.\n' "$VERSION" "$SHA" > "$WORK/README.txt"
cp "$WORK/zero1local-desktop" "$WORK/zero1desktop"
tar -C "$WORK" -czf "$OUT/Zero1Desktop-$SHORT-linux-amd64.tar.gz" zero1desktop README.txt
tar -C "$WORK" -czf "$OUT/Zero1Desktop-Updater-linux-amd64.tar.gz" zero1desktop
(cd "$WORK"; zip -q "$OUT/Zero1Desktop-$SHORT-windows-amd64.zip" Zero1Desktop.exe README.txt; zip -q "$OUT/Zero1Desktop-Updater-windows-amd64.zip" Zero1Desktop.exe)
[[ $(tar -tzf "$OUT/Zero1Desktop-Updater-linux-amd64.tar.gz") == zero1desktop ]]
[[ $(unzip -Z1 "$OUT/Zero1Desktop-Updater-windows-amd64.zip") == Zero1Desktop.exe ]]
(cd "$OUT"; sha256sum *.deb *.tar.gz *.zip > SHA256SUMS; sha256sum -c SHA256SUMS)
echo "=== Rename existing GitHub repository in place ==="
ACTUAL=$(gh api "repos/$OLD_REPO" --jq .full_name)
if [[ "$ACTUAL" == "$OLD_REPO" ]]; then
    if TARGET_ID=$(gh api "repos/$NEW_REPO" --jq .id 2>/dev/null); then
        [[ "$TARGET_ID" == "$REPO_ID" ]] || fail "Canonical repository name is occupied."
    fi
    gh api --method PATCH "repos/$OLD_REPO" -f name=zero1desktop -f description='Zero1Desktop — native Windows and Linux NAS management' --jq '{id,full_name,html_url}'
elif [[ "$ACTUAL" != "$NEW_REPO" ]]; then
    fail "Unexpected repository name."
fi
[[ $(gh api "repos/$NEW_REPO" --jq .id) == "$REPO_ID" ]] || fail "Repository identity changed."
[[ $(gh api "repos/$NEW_REPO" --jq .full_name) == "$NEW_REPO" ]] || fail "Rename not confirmed."
[[ $(gh api "repos/$NEW_REPO/releases/tags/v0.1.0-beta.11" --jq .id) == 471348212 ]] || fail "Previous release identity changed."
REPO="$NEW_REPO"
git remote set-url origin "https://github.com/$NEW_REPO.git"
gh release create "$TAG" --repo "$REPO" --target "$SHA" --draft --prerelease --title "Zero1Desktop $TAG" --notes-file "$ROOT/docs/releases/$TAG.md" "$OUT/"*
mkdir "$WORK/remote"
gh release download "$TAG" --repo "$REPO" --dir "$WORK/remote"
(cd "$WORK/remote"; cmp SHA256SUMS "$OUT/SHA256SUMS"; sha256sum -c SHA256SUMS)
git push origin "$SHA:refs/heads/main"
gh release edit "$TAG" --repo "$REPO" --draft=false --prerelease --latest=false
gh release view "$TAG" --repo "$REPO" --json tagName,isDraft,isPrerelease,url
printf '\nZERO1DESKTOP_BETA12_PUBLISHED\nSource: %s\nLog: %s\n' "$SHA" "$WORK/build.log"
