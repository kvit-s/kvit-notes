#!/usr/bin/env bash
# Tries the macOS disk image on this Mac, as a user would get the app from it:
#   - mounts dist/Kvit_Notes-<version>-macos-universal.dmg read-only and
#     copies kvit-notes.app out of it;
#   - checks the app's signature (codesign) and says whether Gatekeeper
#     would accept it on another Mac (spctl; an ad-hoc signed app is refused,
#     which is expected for a build without a Developer ID);
#   - runs the math self-test from inside the app, which must find the
#     library in Contents/Frameworks and the resources in Contents/Resources,
#     natively and, where Rosetta is installed, as x86_64;
#   - opens a scratch vault in the app for a few seconds (--close-after) and
#     checks that the window drew.
#
#   packaging/macos/test-macos.sh
#
# Run packaging/macos/build-macos.sh on a Mac first. Everything runs in a
# scratch folder with HOME pointed into it, so the program never reads or
# writes the user's settings or vaults; the folder is removed afterwards.
set -euo pipefail
source "$(dirname "$0")/../lib.sh"
release_version

[ "$(uname -s)" = Darwin ] || die "test-macos.sh runs on a Mac"
DMG=$DIST/Kvit_Notes-$VERSION-macos-universal.dmg
[ -f "$DMG" ] || die "no dist/$(basename "$DMG"); run packaging/macos/build-macos.sh on a Mac first"

# The scratch folder's real path (TMPDIR is under /var, a link to
# /private/var), because the self-test prints the library's real path.
T=$(cd "$(mktemp -d "${TMPDIR:-/tmp}/kvit-notes-macos-test.XXXXXX")" && pwd -P)
MOUNT=$T/mnt
cleanup() {
    hdiutil detach -quiet "$MOUNT" 2> /dev/null || true
    rm -rf "$T"
}
trap cleanup EXIT

FAILED=0
ok() { echo "  ok    $*"; }
fail() { echo "  FAIL  $*"; FAILED=1; }
info() { echo "  info  $*"; }

echo "== disk image: $(basename "$DMG")"
mkdir -p "$MOUNT"
hdiutil attach -quiet -nobrowse -readonly -mountpoint "$MOUNT" "$DMG"
[ -d "$MOUNT/kvit-notes.app" ] && ok "it holds kvit-notes.app" || fail "it has no kvit-notes.app"
[ -L "$MOUNT/Applications" ] && ok "it holds the link to /Applications" || fail "it has no link to /Applications"
ditto "$MOUNT/kvit-notes.app" "$T/kvit-notes.app"
hdiutil detach -quiet "$MOUNT"
APP=$T/kvit-notes.app
EXE=$APP/Contents/MacOS/kvit-notes

echo "== signature"
if codesign --verify --deep --strict "$APP" 2> "$T/codesign.txt"; then
    ok "codesign --verify --deep --strict accepts the app"
else
    fail "codesign --verify: $(cat "$T/codesign.txt")"
fi
authority=$(codesign --display --verbose=2 "$APP" 2>&1 | sed -n 's/^Authority=//p' | head -1)
info "signed by: ${authority:-ad hoc (no certificate)}"
if spctl --assess --type execute "$APP" 2> "$T/spctl.txt"; then
    info "Gatekeeper accepts the app"
else
    info "Gatekeeper refuses the app on other Macs: $(tr '\n' ' ' < "$T/spctl.txt")"
fi

VAULT=$T/vault
mkdir -p "$VAULT" "$T/home"
printf '# Packaging probe\n\nA note for the packaging test.\n\n$E = mc^2$\n' > "$VAULT/Packaging probe.md"
RUN_ENV=(env -u KVIT_MATH_LIB -u KVIT_MATH_RES HOME="$T/home")

# self_test LABEL [arch -x86_64]: the math self-test from inside the app.
self_test() {
    local label=$1 out
    shift
    out=$(cd "$T" && "${RUN_ENV[@]}" "$@" "$EXE" --math-selftest 2>&1) || true
    if grep -q '^selftest: OK' <<< "$out" && grep -q "^math-lib: $APP/Contents/Frameworks/" <<< "$out"; then
        ok "$label: math self-test passed with the app's own files"
    else
        fail "$label: math self-test:"
    fi
    sed 's/^/          /' <<< "$out"
}

echo "== math self-test"
self_test "$(uname -m)"
if [ "$(uname -m)" = arm64 ] && arch -x86_64 /usr/bin/true 2> /dev/null; then
    self_test x86_64 arch -x86_64
else
    info "x86_64 not tried: Rosetta is not installed on this Mac"
fi

echo "== the app opens a vault"
status=0
(cd "$T" && "${RUN_ENV[@]}" "$EXE" --close-after 6s "$VAULT") > "$T/window.log" 2>&1 || status=$?
if [ "$status" = 0 ] && grep -q 'first frame after' "$T/window.log"; then
    ok "the window drew and the program exited ($(grep 'first frame after' "$T/window.log"))"
else
    fail "exit status $status; output:"
    sed 's/^/          /' "$T/window.log"
fi

if [ "$FAILED" != 0 ]; then
    echo "Some macOS checks failed."
    exit 1
fi
echo "All macOS checks passed."
