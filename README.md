# git-user

`git-user` is an interactive CLI for managing multiple Git identities and  
switching between them without retyping `git config` commands.

It stores reusable profiles locally on your machine, then applies the selected
profile to either the current repository or your global Git configuration

## Requirements

- Git available on your `PATH`

## Installation

```sh
go install github.com/Lexographics/git-user@latest
```

## Quick Start

Add your first identity:

```sh
git-user add
```

Switch to a saved identity:

```sh
git-user # same as git-user switch
```

Check the active identity:

```sh
git-user status
```

List all saved identities:

```sh
git-user list
```

Remove one or more saved identities:

```sh
git-user remove
```

## Scopes

By default, `git-user` detects which Git config scope to use:

- Inside a Git repository, it uses local config: `git config --local`.
- Outside a Git repository, it uses global config: `git config --global`.

You can override this with flags:

```sh
git-user switch --local
git-user status --global
git-user list --local
```

`--local` and `--global` cannot be used together.

## Commands

### `git-user add`

Starts an interactive form for adding a profile with:

- name
- email
- optional signing key
- optional `gpg.format` when a signing key is provided

Saved profiles must have unique email addresses.

### `git-user switch`

Starts an interactive selector and applies the selected profile to Git config.

The command sets:

```sh
user.name
user.email
```

If the selected profile has a signing key, it also sets:

```sh
user.signingKey
gpg.format
```

If the selected profile has no signing key, existing signing settings are unset
for the selected scope.

### `git-user list`

Prints all saved profiles. The active profile for the selected scope is marked
with `*`.

### `git-user status`

Shows the current Git identity for the selected scope, including signing key
settings when present.

### `git-user remove`

Starts an interactive multi-select for deleting saved profiles.
Removing a stored profile does not rewrite your active Git
config.

## Profile Storage

Profiles are stored in:

```text
~/.git-users.json
```

The file is written with `0600` permissions so only your user can read and write
it.

Example:

```json
[
  {
    "name": "John",
    "email": "john@example.com",
    "signingKey": "example",
    "gpgFormat": "ssh"
  }
]
```

