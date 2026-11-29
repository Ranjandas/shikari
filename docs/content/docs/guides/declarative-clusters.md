---
title: Declarative Clusters (shikari.yaml)
weight: 2
---

Instead of passing a long list of flags to `shikari create`, you can define your entire cluster in a version-controlled `shikari.yaml` file and manage it with `shikari up` and `shikari down`.

## Complete Schema Example

```yaml
name: murphy
arch: aarch64                    # optional; defaults to host architecture
scenario: nomad-consul-quickstart # optional; mutually exclusive with template
# template: ./hashibox.yaml      # optional; relative paths resolve against shikari.yaml's directory
image: ./images/hashibox.qcow2   # optional; overrides template image
network: lima:shared             # optional (e.g., vzNAT, lima:shared, lima:user-v2)
ordered: true                    # boot servers before clients and inject SHIKARI_SERVER_IPS
rollback: true                   # clean up partial VMs if create fails partway
pre_destroy: "consul leave"      # optional hook run before deleting VMs on scale-down

# Cluster-wide resource defaults (optional)
cpus: 2
memory: 2GiB
disk: 40GiB

servers:
  count: 3
  cpus: 2                        # overrides cluster-wide cpus
  memory: 4GiB

clients:
  count: 3
  cpus: 4
  memory: 4GiB
  disk: 60GiB

# Optional custom named node groups
groups:
  vault:
    count: 1
    template: ./vault.yaml
    # arch: aarch64              # optional; overrides cluster-wide arch
    cpus: 2
    memory: 2GiB
    disk: 40GiB
    env:
      VAULT_MODE: ha

# Cluster-wide environment variables
env:
  CONSUL_DATACENTER: dc1
```

## Validation Rules

- `shikari.yaml` is decoded strictly (`KnownFields`): unknown YAML keys fail immediately.
- `name` is required (alphanumeric characters only).
- `scenario` and `template` cannot both be set.
- At least one node across `servers`, `clients`, or `groups` is required.
- Relative `template` (`.yaml`/`.yml`) and `image` paths are resolved relative to the directory containing `shikari.yaml`, so `shikari up -f labs/nomad/shikari.yaml` works from any working directory.

## `shikari up` Reconciliation

```bash
shikari up                         # reads ./shikari.yaml
shikari up -f path/to/shikari.yaml
shikari up --force                 # allow scaling down if manifest counts decreased
```

1. **Cluster does not exist**: Creates all declared servers, clients, and groups (respecting `ordered`, `rollback`, `scenario` auto-pull, and auto-loaded licenses).
2. **Cluster already exists**:
   - Starts any stopped VMs in the cluster.
   - Reconciles `servers`, `clients`, and `groups` counts to match the manifest (scaling down requires `--force`).
   - If all VMs are already running at the target counts, reports `Cluster <name> is already up to date.`

## `shikari down`

```bash
shikari down                         # gracefully stops running VMs, then deletes all VMs
shikari down -f path/to/shikari.yaml
shikari down --force                 # force-deletes immediately without stopping first
```
