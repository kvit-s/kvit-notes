# Request to Kvit Works: what rewriting a project's history does to the app

This request comes from Kvit Notes (`/home/sk/kvit-notes`,
`github.com/kvit-s/kvit-notes`, public), a project Kvit Works manages with
tracks and agent sessions. The owner has decided to remove twelve files from
the project's git history, with a force-push to GitHub. Before that runs,
the owner wants to know what it does to Kvit Works' own record of the
project, and whether the app keeps working on the project afterwards.

This asks for an answer and leaves Kvit Works unchanged. If something would
break, say what would make the rewrite safe without making the change; the
owner decides that separately.

## The rewrite

Twelve working notes under `planning/` were committed by mistake and must
leave the public history. They were added in commit `69abc1c` (2026-10-22,
"Save work on main before starting copy-feedback", author "Kvit Agent"),
and no later commit changed them. A track now on its way to main removes
them from the tree and ignores `planning/` again.

Once that track is on main and pushed, a script runs in `/home/sk/kvit-notes`:

```sh
git filter-branch \
  --index-filter "git rm -q --cached --ignore-unmatch -- <the twelve planning/ paths>" \
  --tag-name-filter cat \
  -- --branches --tags
```

then deletes `refs/original/`, expires every reflog and runs
`git gc --prune=now`, so the old commits are gone from the repository. Then
`git push --force-with-lease` replaces main on GitHub. GitHub has only main
and seven tags.

A trial on a copy of the repository gave this result:

- Commit `69abc1c` and every commit after it, on every branch, get a new
  hash: 16 commits on main, and the commits of the branches below. The
  commits before it, all tags and `experiment/qwidgets` keep their hashes.
- Each commit keeps its author, dates and message, and every tree is
  unchanged apart from the twelve files.
- 17 local branches are rewritten and keep their names:
  - `main`;
  - nine `track/…` branches: `copy-code-block-8af878`,
    `copy-feedback-c23e36`, `hide-markdown-escapes-f79f29`,
    `kvit-notes-caret-blink-b-64a7c6`, `kvit-notes-tables-brief-e818a6`,
    `pdf-pringint-c3dcfe`, `public-planning-folder-27872e` (the track that
    carries this request), `table-cell-text-selectio-932c34` and
    `this-request-comes-from-41620c`;
  - seven branches each named after the full hash of the commit it points
    to, all of them "settle turn" commits or one "Update kvit-agent
    session" commit: `036a228d…`, `18b557fd…`, `57d92b3b…`, `b02f1443…`,
    `bd088ac3…`, `c90da7c0…`, `de312f68…`. After the rewrite each still has
    its old name but points to a commit with a different hash.

The project folder is the repository's only working tree. While this
request was written it had the track branch checked out, and main was
checked out nowhere.

## Questions

1. **Records that name commits.** Which records Kvit Works keeps for a
   project, in the project's `.kvit/` or elsewhere, name commits of the
   project's repository by hash, and what each uses the hash for. For
   example: turn and session records, the log of who changed which files
   (`.kvit/provenance/`), track records, the branches named after a commit,
   worktrees.
2. **After the rewrite.** For each of those, what the app does when the
   commit it names no longer exists: for an archived track, for an open
   track, for a session with turns, for the attribution of who wrote each
   file, and for the branches named after a commit. Whether anything fails,
   shows wrong information, or quietly brings the old commits back, for
   example by merging an old branch into the new main.
3. **A safe procedure.** What the owner should do before and after the
   rewrite so the app stays correct. For example: which tracks and sessions
   to close or archive first, which branches to delete or recreate, whether
   `git filter-branch`'s map from old to new hashes could be applied to the
   app's records, or whether there is a supported way to do this. If none is
   safe, say so.
4. **The save commit.** Commit `69abc1c` appears to be the app's own commit
   made before starting a track. It added a folder that had never been
   committed, which is how these notes became public. What that commit
   includes, and whether it adds files git has never tracked.

## Where to answer

Answer in the track's reply. Name the files and lines in Kvit Works that
each answer rests on, and say which answers you checked by running
something and which you read from the code.
