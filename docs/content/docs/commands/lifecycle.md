---
title: Cluster Lifecycle
weight: 1
---

## `shikari create`

Creates a new multi-VM cluster. Refuses to run if any existing Lima VM shares the `<name>-` prefix.

```bash
shikari create \
  --name murphy \
  --servers 3 \
  --clients 3 \
  --scenario nomad-consul-quickstart \
  --cpus 2 --memory 4GiB --disk 50GiB \
  --ordered --rollback
```

| Flag | Description |
|---|---|
| `-n`, `--name` | *(required)* Alphanumeric cluster name |
| `-s`, `--servers` | *(required)* Number of server VMs (`-srv-`) |
| `-c`, `--clients` | Number of client VMs (`-cli-`, default `0`) |
| `-g`, `--group` | Additional named node group in `name=count` form (repeatable, e.g., `-g vault=1`) |
| `-t`, `--template` | Lima template file path or `template://` name (default `./hashibox.yaml`) |
| `--scenario` | Scenario name (`<name>[@<ref>]`), auto-pulled if not cached locally; mutually exclusive with `-t` |
| `-a`, `--arch` | VM architecture (`aarch64`, `x86_64`; defaults to host architecture) |
| `-i`, `--image` | Disk image path (`qcow2` or `raw`) overriding the template |
| `-e`, `--env` | Environment variable `KEY=VALUE` (repeatable; preserves commas and special characters) |
| `--cpus`, `--server-cpus`, `--client-cpus` | CPU count override (role-specific overrides cluster-wide) |
| `--memory`, `--server-memory`, `--client-memory` | Memory override, e.g., `4GiB` |
| `--disk`, `--server-disk`, `--client-disk` | Disk size override, e.g., `50GiB` |
| `--network` | Network backend override (e.g., `vzNAT`, `lima:shared`, `lima:user-v2`) |
| `--ordered` | Spawn servers before clients/groups and inject `SHIKARI_SERVER_IPS` |
| `--rollback` | Automatically delete newly created VMs if creation fails partway |

## `shikari up` / `shikari down`

Manage clusters declaratively from a `shikari.yaml` manifest (see [Declarative Clusters](/docs/guides/declarative-clusters)).

```bash
shikari up [-f shikari.yaml] [--force]
shikari down [-f shikari.yaml] [--force]
```

| Flag | Description |
|---|---|
| `-f`, `--file` | Path to the cluster manifest file (default `shikari.yaml`) |
| `--force` | On `up`, allow scaling down when manifest counts decreased; on `down`, force-delete immediately without stopping first *(note: `-f` is `--file`, not `--force`)* |

## `shikari scale`

Adds or removes VMs in an existing cluster. Unspecified roles keep their current counts. New VMs take the lowest free numbers (filling gaps) and automatically inherit recorded cluster metadata (`SHIKARI_TEMPLATE`, `SHIKARI_IMAGE`, `SHIKARI_NETWORK`, `SHIKARI_CPUS`/`MEMORY`/`DISK`, `SHIKARI_USER_ENV_KEYS`, and architecture) unless overridden via flags.

```bash
shikari scale -n murphy -c 5
shikari scale -n murphy -g vault=2
shikari scale -n murphy -s 1 -f --pre-destroy 'consul leave'
```

| Flag | Description |
|---|---|
| `-n`, `--name` | *(required)* Cluster name |
| `-s`, `--servers`, `-c`, `--clients`, `-g`, `--group` | Target VM counts (at least one required) |
| `-f`, `--force` | Required to confirm scaling down (removes highest-numbered VMs) |
| `--pre-destroy` | Remote command executed inside each VM being removed before deletion (skips deletion if hook fails) |
| `-t`, `-a`, `-i`, `-e`, `--cpus`, `--server-cpus`, `--client-cpus`, `--memory`, `--server-memory`, `--client-memory`, `--disk`, `--server-disk`, `--client-disk`, `--network` | Override inherited settings for newly created VMs |

## `shikari start` / `shikari stop` / `shikari restart`

```bash
shikari start -n murphy    # Starts stopped VMs (retries once on failure)
shikari stop -n murphy     # Stops running VMs
shikari restart -n murphy  # Stops running VMs, then starts all VMs in the cluster
```

## `shikari destroy`

Destroys all VMs belonging to the cluster. Refuses if any VM is not stopped (naming blocking VMs and their status) unless `-f` is passed.

```bash
shikari destroy -n murphy
shikari destroy -f -n murphy
```
