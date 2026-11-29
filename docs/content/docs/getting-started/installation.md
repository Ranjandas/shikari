---
title: Installation
weight: 1
---

## Prerequisites

- **Lima `v0.17.0` or later**: Used for running VMs (Lima `v2.1+` is fully supported). Shikari passes `--arch` and `--set` to `limactl start`.
- **Networking**:
  - **macOS**: [socket_vmnet](https://github.com/lima-vm/socket_vmnet) configured per [Lima requirements](https://lima-vm.io/docs/config/network/#socket_vmnet), or Apple Virtualization NAT (`--network vzNAT`).
  - **Linux**: Configure a Lima network reachable from the host (e.g., `--network lima:user-v2`).
- **Git** *(optional)*: Required when using `shikari scenario list` / `pull` to fetch scenarios from public or private Git repositories.
- **Packer & QEMU** *(optional)*: Required only if baking custom golden images from [shikari-scenarios/packer](https://github.com/Ranjandas/shikari-scenarios/).

### Supported Platforms

Shikari is built primarily for **macOS** (Apple Silicon and Intel). Linux binaries (`amd64` and `arm64`) are also published, though Linux is currently community-tested because `socket_vmnet` is macOS-only.

## Install Shikari

Download the latest pre-built binary for your platform from [GitHub Releases](https://github.com/Ranjandas/shikari/releases/latest) and place it on your `PATH`, or install via Homebrew:

```bash
brew install ranjandas/shikari/shikari
```

## Verify Your Environment

Run `shikari doctor` to verify `limactl` availability and minimum version, host OS/architecture, networking backend, license files, and existing clusters:

```bash
shikari doctor
```

Pass `-o json` for machine-readable output:

```bash
shikari doctor -o json
```

## Shell Completion

`shikari completion <shell>` generates completion scripts for `bash`, `zsh`, `fish`, and `powershell`. Dynamic runtime completions are built in for cluster names (`-n`), cluster instances (`exec -i`, `copy -i`, `env -s`), running VMs (`shell`), comma-separated `env` products, and `-o`/`--shell` formats.

### Zsh

Ensure completion is enabled (`autoload -U compinit; compinit` in `~/.zshrc`):

```bash
# macOS (Homebrew)
shikari completion zsh > $(brew --prefix)/share/zsh/site-functions/_shikari

# Linux
shikari completion zsh > "${fpath[1]}/_shikari"
```

### Bash

Requires the `bash-completion` package:

```bash
# macOS (Homebrew)
shikari completion bash > $(brew --prefix)/etc/bash_completion.d/shikari

# Linux
shikari completion bash | sudo tee /etc/bash_completion.d/shikari > /dev/null
```

### Fish

```bash
shikari completion fish > ~/.config/fish/completions/shikari.fish
```

Start a new shell afterwards (or test in your current session with `source <(shikari completion zsh)` / `shikari completion fish | source`).
