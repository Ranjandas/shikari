---
title: Named Node Groups
weight: 4
---

In addition to the built-in `server` (`-srv-`) and `client` (`-cli-`) roles, Shikari supports arbitrary **named node groups** (e.g., `vault`, `ingress`, `db`, `workers`). Each custom group gets its own VM naming prefix (`<cluster>-<group>-01`), `SHIKARI_VM_GROUP` environment variable, and optional per-group template, image, architecture, resource sizing, and environment variables.

## Naming & Backwards Compatibility

- Built-in roles keep `<cluster>-srv-01` (`SHIKARI_VM_GROUP=server`) and `<cluster>-cli-01` (`SHIKARI_VM_GROUP=client`).
- Custom groups use `<cluster>-<group>-01` (`SHIKARI_VM_GROUP=<group>`, `SHIKARI_VM_MODE=<group>`).
- Group names must be alphanumeric and cannot reuse reserved names (`srv`, `cli`, `server`, `client`).
- Cluster membership is always verified via `SHIKARI_CLUSTER_NAME`, so unrelated Lima VMs are never touched.

## Using `--group` on the CLI

Add one or more `--group` (`-g`) flags to `create` or `scale`:

```bash
# Create 3 servers, 2 clients, 1 vault node, and 2 ingress nodes
shikari create \
  -n murphy \
  -s 3 -c 2 \
  -g vault=1 \
  -g ingress=2 \
  -t ./hashibox.yaml

# Scale the vault group up to 3 nodes
shikari scale -n murphy -g vault=3

# Scale ingress down to 1 node
shikari scale -n murphy -g ingress=1 -f
```

## Per-Group Templates & Overrides in `shikari.yaml`

For heterogeneous clusters (for example, Ubuntu servers plus Rocky Linux database nodes or a dedicated Vault template), configure `groups:` in `shikari.yaml`:

```yaml
name: murphy
template: ./hashibox.yaml
servers:
  count: 3
clients:
  count: 2
groups:
  vault:
    count: 1
    template: ./vault.yaml
    image: ./images/vault.qcow2
    cpus: 2
    memory: 2GiB
    env:
      VAULT_CLUSTER: murphy
  ingress:
    count: 2
    template: ./envoy.yaml
    cpus: 2
    memory: 1GiB
```

```bash
shikari up
```

## Operating on Node Groups

- **`list` & `status`**: Display the group name in the `role` field (`list -o json`, `status`).
- **`exec`**: Target an entire group with `-g` / `--group`, or a specific group node with `-i`:
  ```bash
  shikari exec -n murphy -g vault vault status
  shikari exec -n murphy -i vault-01 hostname
  ```
- **`shell`**: Open a shell into any group node:
  ```bash
  shikari shell -n murphy vault-01
  ```
- **`create --ordered`**: Spawns `srv` nodes first, collects `SHIKARI_SERVER_IPS`, and then spawns both `cli` nodes and custom groups with `SHIKARI_SERVER_IPS` injected.
