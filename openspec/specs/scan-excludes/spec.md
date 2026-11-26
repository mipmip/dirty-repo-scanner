# scan-excludes Specification

## Purpose
Lets users prune generated or irrelevant directory trees from the scan with
glob patterns and absolute subtrees instead of listing every concrete path.

## Requirements

### Requirement: Basename exclusion patterns are globs

Entries in `scandirs.exclude` that do not start with `/` SHALL be matched
against the basename of each visited path using shell glob syntax
(`filepath.Match`). An exact name remains a valid pattern.

#### Scenario: Glob prunes matching directories

- **WHEN** `scandirs.exclude` contains `.chatcms-state*` and the walker visits
  `.chatcms-state-vmtest`
- **THEN** that directory and everything below it SHALL be skipped

#### Scenario: Exact basename still matches

- **WHEN** `scandirs.exclude` contains `vendor` and the walker visits a
  directory named `vendor`
- **THEN** that directory and everything below it SHALL be skipped

#### Scenario: Non-matching sibling is walked

- **WHEN** `scandirs.exclude` contains `.chatcms-state*` and the walker visits
  `.cache`
- **THEN** that directory SHALL still be walked

### Requirement: Absolute exclusion patterns cover subtrees

Entries in `scandirs.exclude` that start with `/` SHALL match the path itself,
any path below it, and the full path as a glob pattern.

#### Scenario: Exact absolute path matches

- **WHEN** `scandirs.exclude` contains `/home/user/projects/vendor` and the
  walker visits that directory
- **THEN** the directory and everything below it SHALL be skipped

#### Scenario: Descendant of an excluded path matches

- **WHEN** `scandirs.exclude` contains `/home/user/projects/vendor` and the
  walker visits `/home/user/projects/vendor/lib`
- **THEN** that path SHALL be skipped

#### Scenario: Prefix without a path boundary does not match

- **WHEN** `scandirs.exclude` contains `/home/user/proj` and the walker visits
  `/home/user/project`
- **THEN** that path SHALL still be walked

#### Scenario: Absolute path glob matches

- **WHEN** `scandirs.exclude` contains `/home/user/*/vendor` and the walker
  visits `/home/user/app/vendor`
- **THEN** that directory and everything below it SHALL be skipped

### Requirement: Empty exclusion entries are ignored

An empty string in `scandirs.exclude` SHALL NOT match any path and SHALL NOT
cause the walk to fail.

#### Scenario: Empty entry during walk

- **WHEN** `scandirs.exclude` contains an empty string
- **THEN** the walk SHALL continue without panicking
