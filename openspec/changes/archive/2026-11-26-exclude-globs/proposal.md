# Proposal

## Why

`scandirs.exclude` only matches exact names or exact absolute paths, so a
directory tree full of generated working copies (for example
`.chatcms-state-vmtest/sites/<uuid>/working-copy`) can only be pruned by listing
every path or every concrete name. The scanner walks those trees and reports
nested repositories that the user does not care about.

## What Changes

- Basename entries in `scandirs.exclude` are matched as glob patterns with
  `filepath.Match` instead of exact string equality. `.chatcms-state*` now
  prunes `.chatcms-state`, `.chatcms-state-repro`, `.chatcms-state-test`, and
  `.chatcms-state-vmtest`.
- Absolute path entries in `scandirs.exclude` match the path itself, the whole
  subtree below it, and simple globs such as `/home/user/*/vendor`.
- Empty exclude entries are ignored instead of panicking.
- Exact-name and exact-path behaviour is preserved, so existing configs keep
  working.

## Capabilities

### New Capabilities

- `scan-excludes`: how `scandirs.exclude` patterns match directories during the
  filesystem walk.

### Modified Capabilities

None.

## Impact

- `src/scanner/find.go` (`skip`).
- `src/scanner/find_test.go` (matching and walk coverage).
- `src/config.yml` and `README.md` documentation.
- No new dependencies, no config format break.
