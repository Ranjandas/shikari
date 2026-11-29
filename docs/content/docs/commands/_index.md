---
title: CLI Reference
weight: 3
sidebar:
  open: true
---

Complete command reference for `shikari`.

## Global Behavior

- **`--config <path>`**: Override the user configuration file (defaults to `SHIKARI_CONFIG` or `~/.shikari/config.yaml`).
- **Parallelism & Output**: Lifecycle commands (`create`, `up`, `down`, `scale`, `start`, `stop`, `restart`, `destroy`, `snapshot`, `copy`) run up to `3` VMs concurrently by default (configurable via `parallelism` in `config.yaml` or `SHIKARI_PARALLELISM`). Output lines are prefixed with `[<vm-name>] ` to avoid interleaved logs.
- **Cancellation**: Pressing `Ctrl+C` (`SIGINT`/`SIGTERM`) cancels queued tasks, aborts pending retries, and terminates in-flight `limactl` subprocesses cleanly.
- **Exit Codes**: Commands exit non-zero on failure; `shikari exec` exits with the worst exit code returned by remote commands.

{{< cards >}}
  {{< card link="lifecycle" title="Cluster Lifecycle" icon="play" subtitle="create, up, down, scale, start, stop, restart, destroy." >}}
  {{< card link="inspection" title="Inspection & Environment" icon="search" subtitle="list, status, wait, doctor, env." >}}
  {{< card link="operations" title="Operations & Utilities" icon="terminal" subtitle="shell, exec, copy, ssh-config, snapshot, scenario, license, completion." >}}
{{< /cards >}}
