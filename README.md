# dirty-repo-scanner

Do you find yourself context-switching between a bunch of different git repos?

Have you ever accidentally discovered that changes you've made locally have not
been committed or pushed to your git server?

`drs` (dirty-repo-scanner) is a text-mode UI tool to find git repos that have uncommitted files or which have not
been pushed to a remote.

## Source-mode installation

```bash
go install github.com/mipmip/dirty-repo-scanner@master
```

## Configuration

Copy [config.yml](src/config.yml) to `~/.config/dirty-repo-scanner/config.yml` and edit to your needs.

The config path follows the XDG Base Directory Specification. If `$XDG_CONFIG_HOME` is set, the config is read from `$XDG_CONFIG_HOME/dirty-repo-scanner/config.yml`.

### Excluding directories

`scandirs.exclude` prunes directories during the walk, before any git status
work:

```yaml
scandirs:
  include:
    - $HOME/gh.*
  exclude:
    - .chatcms-state*          # basename glob
    - $HOME/gh.x/legacy        # absolute path and everything below it
    - /home/pim/*/vendor       # absolute path glob
```

An entry starting with `/` is an absolute path: it excludes that directory and
its whole subtree, and may contain simple globs. Any other entry is a glob
matched against the directory basename. Exact names and paths keep working.
`*` does not cross `/`, so `**` is not supported.

Excluding a directory prunes everything below it, which also cuts scan time on
large generated trees.

## Running

```bash
drs [ <directories...> ]
```

If one/more directories are specified as `<directories>`, then this will override the
`scandirs.include` from your config file.

## Script output

For scripts and status bars, `drs` can print its result without starting the UI.

Print one dirty repository per line, sorted, using absolute paths:

```bash
drs --list
```

The command exits 0 even when no repository is dirty, in which case stdout is
empty.

Print the same repositories as a JSON array:

```bash
drs --json
```

Example:

```json
[
  {
    "path": "/home/user/src/project",
    "vcs": "git",
    "status": {
      "staged": 1,
      "unstaged": 2,
      "untracked": 0
    }
  }
]
```

`path` is the absolute repository path, `vcs` is `git` or `jj`, and the counts
are derived from the git status entries. A file that is both staged and modified
counts in both `staged` and `unstaged`.

In both modes stdout contains only the payload. Diagnostics, including walk
errors, go to stderr. Walk errors do not change the exit status; a repository
whose status cannot be read makes the command exit non-zero without writing a
partial payload. The modes cannot be combined with each other, `--debug`, or
`--multiplex`. `--debug` is intended for development and is not a stable
contract.

![demo](demo.gif)

## UI

Simple key navigation in the UI as follows:

| Key                        | Action                                           |
| -------------------------- | ------------------------------------------------ |
| `j`/`k` or `<up>`/`<down>` | Navigation inside repositories or diff views     |
| `<tab>`                    | switch focus between repositories and diff views |
| `<enter>`                  | Open terminal in selected repo directory         |
| `s`                        | Rescan directories                               |
| `q` / `ctrl-C`             | quit                                             |

Inside the "diff" view, a list of dirty files is shown, with the git status
for both staged changes (`S`) and working directory (`W`).

## Multiplex mode

Run `drs --multiplex` to turn the scanner into a quick repo switcher. In this
mode, pressing `<enter>` on a repo runs the configured `switch_command` and then
quits, instead of opening the editor. This is meant to be launched inside a tmux
popup so selecting a repo switches your session to it.

Configure the command in `config.yml`:

```yaml
switch_command: tmux switch-client -t %REPO_NAME
```

Two placeholders are substituted for the selected repo before the command runs:

| Placeholder          | Value                              |
| -------------------- | ---------------------------------- |
| `%WORKING_DIRECTORY` | the repository's absolute path     |
| `%REPO_NAME`         | the repository directory base name |

The command is split with shell-quoting rules and executed without a shell, so
quoted arguments and paths containing spaces are preserved. `--multiplex`
requires `switch_command` to be set, otherwise `drs` exits with an error.

Example tmux binding that opens the scanner in a popup:

```tmux
bind-key C-d display-popup -E "drs --multiplex"
```

Note: tmux rejects `.` and `:` in session names, so choose a `switch_command`
that suits your repository names when using `%REPO_NAME`.

## Jujutsu (jj) support

Repositories driven by [Jujutsu](https://github.com/jj-vcs/jj) are recognised
and marked in the list (`jj` vs `git`). For a jj repo, the modified-file list is
produced with `jj diff -s` and per-file diffs with `jj diff --git`, while
dirtiness is still detected with a read-only `git status` (the scan never
snapshots or mutates working copies).

Only **colocated** jj repos are supported — those created with
`jj git init --colocate`, which keep both `.jj` and `.git`. Native-only jj
working copies (no `.git`) are not scanned yet. If the `jj` executable is not on
your `PATH`, jj repos fall back to git display with a warning in the log panel.

## Development

```bash
make lint
```

