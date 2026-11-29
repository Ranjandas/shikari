---
title: Inspection & Environment
weight: 2
---

## `shikari list`

Lists Shikari clusters and their VMs with architecture, host-reachable IP, status, scenario, disk, memory, CPUs, and image path.

```bash
shikari list
shikari list -n murphy
shikari list -n murphy --no-header
shikari list -n murphy -o json
```

In `-o json` output, disk and memory are reported in bytes (`disk_bytes`, `memory_bytes`) and `role` is `server`, `client`, or the custom node group name.

## `shikari status`

Displays per-node state/IP for a cluster plus product health checks run on the first running server. By default, active services (`consul`, `nomad`, `vault`, `boundary`, `k3s`) are auto-detected.

```bash
shikari status -n murphy
shikari status -n murphy --products consul,nomad
shikari status -n murphy -o json
```

## `shikari wait`

Blocks until every VM in the cluster is `Running`, has a host-reachable IP, and completes `cloud-init` provisioning (failing fast on `status: error`). Optionally verifies product health checks as well.

```bash
shikari wait -n murphy --timeout 5m
shikari wait -n murphy --timeout 3m --interval 2s --products consul,nomad
```

## `shikari doctor`

Checks local prerequisites and environment readiness (`host` OS/arch/CPUs, `limactl >= v0.17.0`, networking backend hints, `~/.shikari/*.hclic` readability, and existing Shikari cluster counts). Exits non-zero if any required check fails.

```bash
shikari doctor
shikari doctor -o json
```

## `shikari env`

Prints client environment variables to connect host CLI binaries to the cluster. Supported products: `consul`, `nomad`, `vault`, `boundary`, and `k3s` (comma-separated, e.g., `consul,nomad`).

```bash
eval $(shikari env -n murphy --tls --acl consul,nomad)
shikari env -n murphy --shell fish consul,nomad | source
shikari env -n murphy --shell json consul,nomad
eval $(shikari env -n murphy --unset consul,nomad,k3s)
```

| Flag | Effect |
|---|---|
| `-n`, `--name` | *(required)* Cluster name |
| `-t`, `--tls` | Use HTTPS and export `<PRODUCT>_CACERT` from `srv-01`'s `copied-from-guest/` directory |
| `-a`, `--acl` | Export bootstrap token variable (`consul`, `nomad`) |
| `-i`, `--insecure` | Skip TLS verification |
| `-u`, `--unset` | Emit unset statements instead of exports (including `KUBECONFIG` for `k3s`) |
| `-s`, `--server` | Target a specific server (e.g., `srv-02`) instead of the first running server |
| `--shell` | Output syntax: `posix` (default), `fish`, `powershell`, or `json` |

For `k3s`, the kubeconfig is copied from `srv-01` with `0600` permissions and `KUBECONFIG` is pointed at it.
