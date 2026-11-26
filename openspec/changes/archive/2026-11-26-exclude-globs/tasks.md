# Tasks

## 1. Glob and subtree exclude matching

- [x] 1.1 Rewrite `skip` in `src/scanner/find.go` to match basename entries with `filepath.Match`, absolute entries by exact path, subtree prefix, and full-path glob, and ignore empty entries; verify with `go test ./src/scanner`
- [x] 1.2 Extend `TestSkip` with glob, subtree, path-boundary, absolute-glob, and empty-pattern cases; verify `go test ./src/scanner -run TestSkip` passes
- [x] 1.3 Add a walk test proving a nested repo under a glob-excluded directory is not discovered; verify `go test ./src/scanner -run TestWalk` passes

## 2. Documentation

- [x] 2.1 Update the `scandirs.exclude` comments in `src/config.yml` to describe basename globs, absolute subtrees, and the no-`**` limitation; verify the sample stays valid YAML
- [x] 2.2 Add an exclude section to `README.md` with a `.chatcms-state*` example; verify the documented example matches the implemented behaviour

## Workflow follow-up

- Update `CHANGELOG.md` under `## [Unreleased]`.
- Archive the change and ship it through the project gate.
