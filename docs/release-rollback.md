# Releasing and rolling back Kvit Notes

This document says when a version of Kvit Notes may go from release
candidate to stable release, and what to do when a published release turns
out to be bad. The downloads are built by the release workflow,
`.github/workflows/release.yml`, on GitHub's Linux, Windows and Mac
machines. `packaging/README.md` describes each download and the commands of
a release (its section "Releasing"); this document adds the conditions for
publishing and the steps for withdrawing a release.

One rule governs both: a bad release is replaced by a newer version and
never changed in place. A download that users may have installed is never
deleted, and a tag that has been pushed is never moved or made again.

Two kinds of issue are named below. A **P0** issue crashes the program or
loses notes; a **P1** issue leaves a main feature not working.

## Release candidates and gates

1. A release candidate, such as `v2.0.0-rc1`, is published on GitHub as a
   prerelease for testers. The release workflow marks the draft release it
   makes as a prerelease whenever the version has a hyphen in it. `-rc2`,
   `-rc3` and so on follow until the gates below pass.
2. A release candidate becomes the stable version (the same three numbers
   without the suffix, such as `v2.0.0`) only when:
   - no P0 or P1 issue is open against the candidate;
   - a person has done the test pass in `docs/qa-checklist.md` with the
     candidate's downloads on Windows, on macOS and on a Linux desktop
     running Wayland, recorded it in a copy of the table at the end of that
     file, and no step failed;
   - the release workflow's run for the candidate's tag passed all four
     of its jobs: `linux`, which also runs `./build.sh --test` (the formatting
     check, `go vet` and every headless test), `windows`, `macos` and
     `release`.
3. The stable tag is published days before any announcement, never on the
   morning of one, so that testers install the same downloads the readers
   of the announcement get.

Every download is built by the release workflow from the tag, so the
workflow run is the record of how it was made. The release has
`SHA256SUMS.txt` with the SHA-256 of every download, and each package holds
the licences of everything in it.

## Publishing a release

`packaging/README.md`, section "Releasing", has the commands. In order:

1. Set `baseVersion` in `cmd/kvit-notes/version.go` to the version's three
   numbers. Add a `<release>` entry for the version to
   `packaging/flatpak/org.kvit.Notes.metainfo.xml`, and give the version's
   heading in `CHANGELOG.md` its date. Commit and push `main`.
2. On GitHub, Actions, Release, "Run workflow" on `main` with the version,
   such as `2.0.0-rc1`. It builds and tries every download and attaches them
   to the run, without making a release.
3. Tag `v<version>` and push the tag. The workflow builds and tries
   everything again and makes a draft release with the six downloads,
   `SHA256SUMS.txt`, `PKGBUILD.aur` and `org.kvit.Notes.yaml`. A draft is
   seen only by the repository's maintainers.
4. Write the release notes in the draft from the version's entry in
   `CHANGELOG.md`, and publish it. Then publish the channels listed under
   step 3 of "Rolling back a bad release".

The workflow never publishes a release, and its `release` job stops with an
error rather than change a release that is already published, so a
published release can only be changed by hand on GitHub.

## Rolling back a bad release

This applies when a P0 or P1 issue is confirmed against the latest
published release, version X.Y.Z below.

1. **Mark the release and delete nothing.** On GitHub, edit the release of
   vX.Y.Z: tick "Set as a pre-release", change its title to
   "Kvit Notes X.Y.Z (superseded; do not install)", and add a note at the
   top of its description naming the issue and, once it exists, the version
   that replaces it. Leave every download attached. GitHub's
   `releases/latest`, which the program's update check reads, skips
   prereleases, so from this moment it answers with the previous stable
   release: older installations stop being offered X.Y.Z, and installations
   of X.Y.Z find an older version and show no notice.
2. **Publish the fix as a new version,** X.Y.(Z+1), as "Publishing a
   release" describes, with the fix committed on `main` first. Never move
   the tag vX.Y.Z and never upload a corrected download into its release.
   If `main` has changes since vX.Y.Z that are not ready to ship, the owner
   decides before tagging whether to ship them with the fix or to build the
   fix on a branch made at the tag of vX.Y.Z; this repository otherwise
   keeps `main` linear and has no branches.
3. **Replace the version in every channel that is live.** The GitHub
   release holds every download (the Windows installer and zip, the macOS
   disk image, the Linux AppImage and tar.gz, and the Flatpak sources), so
   step 1 marks all of them at once. The other live channel is the AUR:
   - AUR package `kvit-notes-bin`: publish the `PKGBUILD.aur` of the fix's
     release as `PKGBUILD` in the AUR package's repository. The release
     workflow's `linux` job wrote it with the new version and the SHA-256
     of the tar.gz the release holds; check that the digest matches the
     tar.gz's line in the release's `SHA256SUMS.txt` before publishing.
     Never publish the template in `packaging/aur/kvit-notes-bin/PKGBUILD`,
     whose digest is a placeholder of zeros, and never set the digest to
     `SKIP`.

   These channels are not live yet, and their steps apply once each one
   exists:
   - Flathub, once the submission is accepted: take the
     `org.kvit.Notes.yaml` of the fix's release, set its `commit:` line to
     the commit the fix's tag names (`git rev-parse '<tag>^{commit}'`), and
     submit it to the app's Flathub repository. The commit, rather
     than the tag, is what fixes the source Flathub builds.
   - winget, once a manifest exists: submit the updated manifest.
   - Homebrew, once a cask exists: update the cask.
4. **The update check follows by itself.** Once a day, at most, the program
   asks `releases/latest` for the newest release, and when it is newer than
   the running version shows "Update available: vX.Y.(Z+1)" in the status
   bar, which opens the release page. Once the fix is published, every
   installation of an older stable version, X.Y.Z included, shows that
   notice the next time it starts after a day has passed since its last
   check. Nothing is downloaded or installed automatically.
5. **Record what happened** in `CHANGELOG.md`, under the fixed version: what
   broke, which gate should have caught it, and what was changed in the
   gates so that it would.

## Version numbers

- Versions follow Semantic Versioning from v1.0.0. `baseVersion` in
  `cmd/kvit-notes/version.go` holds the three numbers; a prerelease suffix
  such as `-rc1` exists only in the tag.
- The packaging scripts (`packaging/lib.sh`) take the full version from the
  tag, from the version given to "Run workflow", or from
  `KVIT_VERSION_FULL`, and stop before building anything unless it is
  SemVer and starts with `baseVersion`. When a pushed tag fails this check,
  correct `baseVersion` in a new commit and push a new tag for it, such as
  the next `-rc`, rather than moving the tag that failed.
- The scripts build the program with
  `go build -ldflags "-X main.version=<version>"`, so a `v2.0.0-rc1` download
  calls itself 2.0.0-rc1, both with `--version` and to the update check,
  which offers 2.0.0 to it once 2.0.0 is the latest release. A build made
  without the packaging scripts calls itself 2.0.0-dev and the commit it was
  built from, such as `2.0.0-dev+5e1c1ff`.
- `CHANGELOG.md` follows Keep a Changelog. A change is described under
  "Unreleased" in the commit that makes it; when a version is tagged, those
  entries move under the version's heading with its date.
- `packaging/flatpak/org.kvit.Notes.metainfo.xml` needs a `<release>` entry
  for a version before it is tagged, because Flathub builds from that file
  as it is. The Linux packages add an entry of their own for a version the
  file lacks, but the Flatpak does not.
