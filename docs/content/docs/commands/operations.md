---
title: Operations & Utilities
weight: 3
---

## `shikari shell`

Opens an interactive shell inside a running VM. Accepts either the full VM name or `-n <cluster>` with a short instance selector:

```bash
shikari shell murphy-srv-01
shikari shell -n murphy srv-01
shikari shell -n murphy vault-01
```

## `shikari exec`

Executes a command across selected running VMs in a cluster. A single argument is passed to `sh -c` inside the VM (allowing pipes and guest variable expansion); multiple arguments are passed verbatim preserving quoting. Exits with the worst exit code returned by remote commands.

```bash
shikari exec -n murphy -s sudo systemctl is-enabled consul
shikari exec -n murphy -a -p 'cat /etc/hosts | grep srv'
shikari exec -n murphy -g vault vault status
shikari exec -n murphy -i srv-01 -- sh -c 'echo $HOSTNAME'
```

| Flag | Effect |
|---|---|
| `-n`, `--name` | *(required)* Cluster name |
| `-a`, `--all` | Target all running VMs |
| `-s`, `--servers` | Target server VMs |
| `-c`, `--clients` | Target client VMs |
| `-g`, `--group` | Target VMs in a named node group (e.g., `vault`) |
| `-i`, `--instance` | Target a single instance (e.g., `srv-01`, `cli-02`, `vault-01`) |
| `-p`, `--parallel` | Run across targets concurrently and print buffered output cleanly per VM |
| `-q`, `--quiet` | Suppress `Running command against:` headers |

## `shikari copy` (`cp`)

Copies files or directories to and from cluster VMs (wrapping `limactl copy`).

```bash
# Broadcast upload to all servers (prefix remote path with ':')
shikari copy -n murphy -s -r ./config :/tmp/config

# Copy to or from a single instance using short name
shikari copy -n murphy srv-01:/etc/hosts ./hosts
shikari copy -n murphy ./app.hcl cli-01:/tmp/app.hcl

# Copy using full VM name
shikari copy murphy-srv-01:/etc/hosts ./hosts
```

| Flag | Effect |
|---|---|
| `-n`, `--name` | Cluster name (required when using `-a`, `-s`, `-c`, `-i`, or short instance names) |
| `-r`, `--recursive` | Copy directories recursively |
| `-a`, `--all` | Copy to all running VMs in the cluster |
| `-s`, `--servers` | Copy to running server VMs |
| `-c`, `--clients` | Copy to running client VMs |
| `-i`, `--instance` | Copy to or from a specific instance (e.g., `srv-01`) |

## `shikari ssh-config`

Prints aggregated OpenSSH client configuration blocks (`limactl show-ssh --format config`) for a cluster (or all Shikari clusters if `-n` is omitted):

```bash
shikari ssh-config -n murphy
ssh -F <(shikari ssh-config -n murphy) lima-murphy-srv-01
```

## `shikari snapshot`

Creates, applies (restores), lists, and deletes Lima snapshots across every VM in a cluster. Snapshot tags can be passed via `--tag <name>` or as a positional argument (`[tag]`):

```bash
shikari snapshot create -n murphy --tag clean
shikari snapshot list -n murphy [-o json]         # alias: ls
shikari snapshot apply -n murphy --tag clean      # alias: restore
shikari snapshot delete -n murphy --tag clean     # alias: rm
```

## `shikari scenario`

Discovers and caches scenarios from public or private Git repositories (see [Scenarios & Private Git Repositories](/docs/guides/scenarios)):

```bash
shikari scenario list [--local] [--repo <url>] [--ref <ref>] [-o json]  # alias: ls
shikari scenario pull <name>[@<ref>] [--repo <url>] [--ref <ref>] [-f|--force]
shikari scenario path <name>[@<ref>]
```

## `shikari license list`

Lists `~/.shikari/*.hclic` files that will be auto-loaded and the environment variable each populates.

## `shikari completion` & `shikari version`

```bash
shikari completion [bash|zsh|fish|powershell]
shikari version
```
