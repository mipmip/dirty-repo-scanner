# Design

## Context

See proposal.md for motivation. The walk lives in `src/scanner/find.go`:
`walkone` calls `skip(path, config.ScanDirs.Exclude)` for every entry before it
looks for `.git`. Returning `godirwalk.SkipThis` prunes the subtree, so exclude
matching is also the main performance control. `main.go` expands environment
variables in exclude entries before the walk starts.

## Goals / Non-Goals

**Goals:**

- Match basename entries as globs without changing existing exact-name configs.
- Treat absolute entries as subtrees and allow simple path globs.
- Keep pruning at walk time, before any `git status` work.

**Non-Goals:**

- A depth limit or stop-at-repo rule; those are separate ideas.
- `**` recursive globs or gitignore-style negation. Those need a pattern
  library and different semantics.
- Changing `scandirs.include` expansion.

## Decisions

- **Reuse `filepath.Match`.** It is in the standard library, handles `*`, `?`,
  and character classes, and already underlies `Excluder`. `*` does not cross
  separators, which is the expected behaviour for basename patterns.
- **Keep the leading `/` discriminator.** A pattern starting with `/` is a
  path pattern; anything else is a basename pattern. This preserves every
  existing config without a new key.
- **Check path equality, subtree prefix, then glob.** Equality and prefix are
  the common cases. Prefix requires the pattern plus a separator, so
  `/home/user/proj` does not swallow `/home/user/project`.
- **Ignore `filepath.Match` errors and empty patterns.** A malformed pattern
  should not abort a scan; it simply does not match.

## Risks / Trade-offs

- An absolute path glob containing `*` will not cross directory separators. If
  users expect `**`, the docs must state the limitation. Mitigation: document
  the supported syntax next to the config sample.
- Glob metacharacters that were previously literal in a basename entry now
  change meaning. A directory literally named `foo[1]` would need escaping.
  This is unlikely and is the intended trade-off for glob support.
- Absolute entries now also prune descendants. That is a superset of the old
  exact match and follows from the walk pruning at the matched directory.
