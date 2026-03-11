# treegrep

`tree` meets `grep`. Search for files and directories by pattern and see the full tree structure above each match.

```
$ treegrep controller auth
.
├── internal
│   └── auth
│       └── controller.go
└── pkg
    └── middleware
        └── auth_controller.go
```

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/arnavsurve/treegrep/main/install.sh | bash
```

Or with Go:

```bash
go install github.com/arnavsurve/treegrep@latest
```

## Usage

```
treegrep [--expand] <pattern>... [directory]
```

- Multiple patterns are **ANDed** — every pattern must appear somewhere in the path
- Matching is **case-insensitive** against the full relative path
- The last argument is used as the directory if it exists on disk, otherwise it's treated as a pattern
- Defaults to the current directory

### Flags

`--expand` — show the full subtree below matching directories, not just the match + ancestors

### Examples

```bash
# find paths containing "migration"
treegrep migration

# find paths containing both "auth" and "controller"
treegrep auth controller

# search within a subdirectory
treegrep Button src/components

# match against full relative paths
treegrep components/Button src

# show everything inside matching directories
treegrep --expand utils src
```

## Skipped directories

The following directories are skipped during traversal:

`.git`, `node_modules`, `.next`, `__pycache__`, `.yarn`, `.turbo`, `dist`, `.build`
