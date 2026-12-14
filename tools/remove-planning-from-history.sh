#!/usr/bin/env bash
# Removes planning/ from every commit of every branch of this repository.
#
# planning/ is local working material that must never be in the history of
# this public repository (see .gitignore and CLAUDE.md). When files under it
# have reached a commit, run this by hand in the project folder: it rewrites
# every branch so that no commit has planning/, checks the result, and prints
# the push and the clean-up for you to run. It never pushes and never deletes
# the old commits.
#
# Kvit Works keeps records that name this repository's commits by hash, and a
# copy of the repository for each track, which it fetches back into the
# project folder at a Push, at an archive and when the copy is deleted. A copy
# made before the rewrite would bring the old commits back. Kvit Works' report
# docs/reports/kvit-notes-history-rewrite.md (in kvit-works) gives the
# reasons for the order below.
#
# Usage: tools/remove-planning-from-history.sh [--trial]
#   --trial  for a copy of the repository that is not a Kvit Works project:
#            leaves out the Kvit Works steps.
#
# KVIT_WORKS names the kvit-works folder (default ~/kvit-works). Its command
# tools/rewrittenhistory writes the map of old to new commits, refuses while
# a track is open, a track's copy is kept or a turn is running, and later
# puts the new commits into Kvit Works' records.
#
# Run it only when:
#   - main has no planning/, is checked out, and is pushed (main and
#     origin/main are the same commit), and nothing is uncommitted;
#   - every kvit-notes track is pushed or discarded and every kept copy is
#     deleted: a copy is kept 24 hours after its track's Push, and opening
#     the project in Kvit Works after then deletes it;
#   - no new kvit-notes track starts until the push it prints is done.
#
# In order, it:
#   1. stops if a condition it can check is not met;
#   2. puts back on disk each file ever committed under planning/ that is
#      missing there (planning/ is ignored, so they stay out of git), except
#      those main once had under requests/ (requests to other projects and
#      their results, now in Kvit Works's shared box for kvit-notes), and
#      saves every branch and tag in planning/before-rewrite.bundle;
#   3. removes planning/ from every commit of every branch with git
#      filter-branch, changing nothing else;
#   4. checks that main's files are unchanged, that no branch or tag reaches
#      planning/, that each branch differs from its old tip only under
#      planning/ and has as many commits, and that no tag changed;
#   5. writes the map of old to new commits with Kvit Works' command and has
#      it check Kvit Works' records of the project;
#   6. prints the remaining steps.
# If a check in 4 or 5 fails, it puts every branch back as it was and stops.

set -euo pipefail
export FILTER_BRANCH_SQUELCH_WARNING=1

trial=false
case "${1:-}" in
--trial) trial=true ;;
"") ;;
*)
	echo "usage: tools/remove-planning-from-history.sh [--trial]" >&2
	exit 2
	;;
esac

cd "$(git rev-parse --show-toplevel)"
project=$PWD
works=${KVIT_WORKS:-$HOME/kvit-works}
map=$project/planning/rewrite-map.txt
bundle=planning/before-rewrite.bundle

die() {
	echo "remove-planning-from-history: $*" >&2
	exit 1
}

# Puts every rewritten branch back on its old commit.
undo() {
	local old
	git for-each-ref --format='%(refname)' refs/original/ | while read -r old; do
		git update-ref "${old#refs/original/}" "$old"
		git update-ref -d "$old"
	done
}

fail() {
	echo "remove-planning-from-history: $*" >&2
	undo
	echo "remove-planning-from-history: every branch is back as it was" >&2
	exit 1
}

# 1. Conditions.
[ -z "$(git for-each-ref refs/original/)" ] ||
	die "refs/original/ exists: an earlier rewrite was not cleaned up"
[ "$(git symbolic-ref -q --short HEAD)" = main ] || die "main is not checked out"
[ -z "$(git status --porcelain --untracked-files=no)" ] || die "uncommitted changes"
[ "$(git worktree list | wc -l)" -eq 1 ] || die "more than one working tree"
[ -z "$(git ls-tree -d main planning)" ] ||
	die "main still has planning/: commit and push its removal first"
[ -n "$(git log --branches --tags --format=%h -1 -- planning)" ] ||
	die "no branch or tag reaches planning/: there is nothing to remove"
if git rev-parse -q --verify refs/remotes/origin/main >/dev/null; then
	[ "$(git rev-parse main)" = "$(git rev-parse origin/main)" ] ||
		die "main and origin/main differ: push or fetch first"
fi
[ ! -e "$bundle" ] || die "$bundle exists from an earlier run: move it away first"
if ! $trial; then
	[ -d "$works/tools/rewrittenhistory" ] ||
		die "$works/tools/rewrittenhistory is missing: set KVIT_WORKS to the kvit-works folder"
	[ ! -e "$map" ] || die "$map exists from an earlier run: move it away first"
fi

# 2. Copies on disk, and a bundle of every branch and tag as they are now.
# The names of the files main once had under requests/, which are kept in
# Kvit Works's shared box for kvit-notes rather than put back.
moved=$(git log main --format= --name-only -- requests | sed -n 's|^requests/||p' | sort -u)
while IFS= read -r f; do
	[ -e "$f" ] && continue
	grep -qxF "$(basename "$f")" <<<"$moved" && continue
	last=$(git rev-list -1 main -- "$f")
	src=$last
	git cat-file -e "$last:$f" 2>/dev/null || src=$last^
	mkdir -p "$(dirname "$f")"
	git show "$src:$f" >"$f" || die "could not put back $f"
	echo "put back: $f"
done < <(git log main --format= --name-only -- planning | grep '^planning/' | sort -u)
git bundle create "$bundle" --branches --tags
echo "saved every branch and tag: $bundle"

old_main=$(git rev-parse main)
old_tree=$(git rev-parse 'main^{tree}')
old_tags=$(git for-each-ref --format='%(refname) %(objectname)' refs/tags/)

# 3. Rewrite.
git filter-branch \
	--index-filter 'git rm -r -q --cached --ignore-unmatch -- planning' \
	--tag-name-filter cat \
	-- --branches --tags

# 4. Checks.
[ "$(git rev-parse 'main^{tree}')" = "$old_tree" ] || fail "main's files changed"
[ "$(git for-each-ref --format='%(refname) %(objectname)' refs/tags/)" = "$old_tags" ] ||
	fail "a tag changed"
left=$(git log --branches --tags --format=%h -- planning)
[ -z "$left" ] || fail "planning/ is still reached from: $left"
rewritten=0
while read -r old; do
	new=${old#refs/original/}
	extra=$(git diff --name-only "$old" "$new" | grep -v '^planning/' || true)
	[ -z "$extra" ] || fail "$new changed outside planning/: $extra"
	[ "$(git rev-list --count "$old")" = "$(git rev-list --count "$new")" ] ||
		fail "$new has a different number of commits"
	rewritten=$((rewritten + 1))
done < <(git for-each-ref --format='%(refname)' refs/original/)

# 5. Kvit Works.
if ! $trial; then
	(cd "$works" && go run ./tools/rewrittenhistory -project "$project" -make-map "$map") ||
		fail "Kvit Works' command could not write the map"
	if ! (cd "$works" && go run ./tools/rewrittenhistory -project "$project" -map "$map"); then
		rm -f "$map"
		fail "Kvit Works' command refused, for the reasons above"
	fi
fi

# 6. What is left.
cat <<EOF

Rewrote $rewritten branches, and every check passed. main was $old_main
and is now $(git rev-parse main), with the same files.

Remaining steps, in this order:

1. Publish main (no tag changed):
     git push --force-with-lease=main:$old_main origin main
EOF
if $trial; then
	echo "2. (Kvit Works' records: left out by --trial.)"
else
	cat <<EOF
2. Put the new commits into Kvit Works' records, which show every writer
   since the rewritten commits as unknown until then:
     (cd $works && go run ./tools/rewrittenhistory -project $project -map $map -backup $project/planning/kvit-records-before-rewrite -write)
EOF
fi
cat <<EOF
3. Delete the old commits from this repository, and check that the old main
   is gone (the last command must fail):
     git for-each-ref --format='delete %(refname)' refs/original/ | git update-ref --stdin
     git reflog expire --expire=now --all && git gc --prune=now
     git cat-file -e $old_main^{commit}
4. Ask GitHub Support to remove the cached views of the old commits:
   github.com/kvit-s/kvit-notes/commit/<old hash> keeps working until they do.
5. Start new kvit-notes tracks only now, from the new main.
6. Once satisfied, delete $bundle and the map.

To undo instead, before step 1:
  git for-each-ref --format='%(refname)' refs/original/ | while read -r r; do git update-ref "\${r#refs/original/}" "\$r" && git update-ref -d "\$r"; done
EOF
