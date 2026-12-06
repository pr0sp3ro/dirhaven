# Dirhaven

Jump between projects in tmux. Pick a project from a fuzzy list and Dirhaven opens its tmux session with the windows, panes and commands you configured, or switches to the session if it is already running.

![Dirhaven project picker](docs/picker.png)

- **Fuzzy picker** built on fzf, with favorites on top and running sessions marked.
- **Project discovery** from directories such as `~/src`, plus individually registered projects anywhere on disk.
- **Startup layouts** per project: named windows, split panes, working directories and startup commands.
- **Persistent sessions**: reopening a project switches to its existing session instead of starting over.

## Installation

Requires Go 1.22+, `tmux` and `fzf`.

```sh
go install github.com/pr0sp3ro/dirhaven/cmd/dirhaven@latest
```

Or from a clone, with `./scripts/install`, which builds the binary into `~/.local/bin` and creates an empty configuration file.

## Quick start

```sh
dirhaven source add ~/src          # every subdirectory of ~/src becomes a project
dirhaven                           # open the picker
dirhaven open blog                 # open a project by name
dirhaven open .                    # open the current directory as a project
```

In the picker:

| Key | Action |
| --- | --- |
| Type | Filter by project name |
| Enter | Open the selected project |
| Ctrl-F | Toggle favorite |
| Esc | Cancel |

`*` marks a favorite and `+` a project with a running tmux session. Inside tmux, Dirhaven switches the current client. Outside tmux, it attaches.

## Examples

The configuration lives in `~/.config/dirhaven/config.toml` (or `$XDG_CONFIG_HOME/dirhaven/config.toml`). Projects found in sources open a single shell window. Add a `[projects.<name>]` section to give a project its own layout.

A web app with an editor, a dev server next to a test watcher, and a shell:

```toml
[[sources]]
path = "~/src"

[projects.shop]
path = "~/src/shop-frontend"
favorite = true
windows = [
    { name = "editor", command = "nvim" },
    { name = "dev", layout = "even-horizontal", panes = [
        { command = "npm run dev" },
        { command = "npm test -- --watch" },
    ] },
    { name = "shell" },
]
```

A monorepo where each window starts in a different subdirectory:

```toml
[projects.portal]
path = "~/work/customer-portal"
windows = [
    { name = "api", directory = "backend", command = "go run ./cmd/server" },
    { name = "web", directory = "frontend", command = "npm run dev" },
    { name = "db", command = "docker compose up postgres" },
    { name = "git", command = "git status; exec $SHELL" },
]
```

Dotfiles kept outside your source directories, with a side-by-side editor and shell:

```toml
[projects.dotfiles]
path = "~/.dotfiles"
favorite = true
windows = [
    { name = "edit", layout = "main-vertical", panes = [
        { command = "nvim" },
        { directory = "~/.config" },
    ] },
]
```

The same can be done from the command line:

```sh
dirhaven project add dotfiles ~/.dotfiles
dirhaven favorite add dotfiles
dirhaven config set projects.dotfiles.windows '[{ name = "edit", command = "nvim" }, { name = "shell" }]'
```

## Shell integration

A short alias and a zsh key binding that opens the picker with `Ctrl-G`:

```zsh
alias dh='dirhaven'

dirhaven-picker() { dirhaven; zle reset-prompt }
zle -N dirhaven-picker
bindkey '^G' dirhaven-picker
```

## Configuration reference

| Setting | Meaning |
| --- | --- |
| `sources[].path` | Directory whose immediate subdirectories are projects |
| `projects.<name>.path` | Project directory, required |
| `projects.<name>.favorite` | Show the project at the top, default `false` |
| `projects.<name>.windows` | Ordered startup windows, default one shell window |
| window `name` | Window name, required |
| window `command` | Startup command, default a shell |
| window `directory` | Working directory, relative to the project |
| window `panes` | Ordered panes, replaces `command` |
| window `layout` | tmux layout for the panes, default `tiled` |
| pane `command` | Startup command, default a shell |
| pane `directory` | Working directory, relative to the window |

- **Names.** Project identifiers use ASCII letters, digits, `_` and `-`. Window names may also contain spaces and periods.
- **Paths.** `~` is expanded, environment variables are not. Paths may only contain the characters allowed in window names plus `/` and `~`, and all directories must exist when the session is created.
- **Commands.** Commands run through the shell, so pipes, `;` and redirection work. A window or pane stays open after its command exits, so its output remains visible.
- **Layouts.** `even-horizontal`, `even-vertical`, `main-horizontal`, `main-vertical` or `tiled`. Setting `layout` needs tmux 3.3+, and the `*-mirrored` variants need tmux 3.5+. In `main-*` layouts the first pane is the main one.
- **Discovery.** Sources are scanned one level deep. Symlinks are followed and `.git` is skipped. An explicit project with the same path overrides the discovered one.

### Editing

```sh
dirhaven config edit                                   # open the file in $VISUAL or $EDITOR
dirhaven project edit shop                             # same, after printing the project's section
dirhaven config get projects.shop
dirhaven config set projects.shop.windows.0.command 'nvim .'
dirhaven config set projects.shop.windows.1.layout main-vertical
```

Indexes are zero-based. Every change is validated before it is saved, and invalid files are never overwritten. Commands that write the file may reformat it and drop comments, so edit it by hand if you keep comments.

## Sessions

Each project gets one session, named after the directory plus a short hash of its path, so projects with the same name in different places do not collide. Windows are created only when the session is first started. Reopening a project never reruns commands, and configuration changes take effect the next time the session is created.

## Commands

```text
dirhaven                          open the picker
dirhaven open <name|path>         open a project
dirhaven list                     list projects, favorites first

dirhaven source add|remove <path>
dirhaven project add <name> <path>
dirhaven project show|edit <name>
dirhaven favorite add|remove <name|path>

dirhaven config get [key]
dirhaven config set <key> <value>
dirhaven config edit

dirhaven --help | --version
```

Removing a source keeps its tmux sessions and any explicitly configured projects. Favoriting a discovered project saves it to the configuration under its directory name.

## Development

```sh
go test ./...
```

## License

[MIT](LICENSE)
