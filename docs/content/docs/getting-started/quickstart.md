---
title: Quickstart
weight: 2
---

This walkthrough launches a multi-node cluster, waits for provisioning, inspects health, connects host CLIs, takes a snapshot, and tears the cluster down.

{{% steps %}}

### Pull a Scenario

Fetch a reusable scenario from [shikari-scenarios](https://github.com/Ranjandas/shikari-scenarios) (or your own configured Git repository):

```bash
shikari scenario list
shikari scenario pull nomad-consul-quickstart
```

### Launch the Cluster

You can create the cluster imperatively with `shikari create` or declaratively with `shikari.yaml`.

**Option A — Imperative CLI:**

```bash
shikari create \
  --name murphy \
  --servers 3 \
  --clients 3 \
  --scenario nomad-consul-quickstart \
  --ordered \
  --rollback
```

**Option B — Declarative `shikari.yaml`:**

```yaml
name: murphy
scenario: nomad-consul-quickstart
ordered: true
rollback: true
servers:
  count: 3
  cpus: 2
  memory: 2GiB
clients:
  count: 3
  cpus: 4
  memory: 4GiB
```

```bash
shikari up
```

### Wait for Provisioning and Check Status

Block until every VM is running, has a host-reachable IP, and finishes `cloud-init`:

```bash
shikari wait -n murphy --timeout 5m --products consul,nomad
```

Inspect node state, IPs, and auto-detected product health checks:

```bash
shikari status -n murphy
```

### Connect Host CLIs with `shikari env`

Export client environment variables pointing at the first running server:

```bash
eval $(shikari env -n murphy --tls --acl consul,nomad)
consul members
nomad node status
```

For `fish` shells, use `--shell fish`:

```fish
shikari env -n murphy --shell fish consul,nomad | source
```

### Snapshot and Tear Down

Bookmark a clean state across all VMs so you can reset your lab in seconds:

```bash
shikari snapshot create -n murphy --tag clean
# ... run experiments ...
shikari snapshot apply -n murphy --tag clean
```

When finished, stop or destroy the cluster:

```bash
shikari stop -n murphy
shikari destroy -n murphy
# Or if created via shikari.yaml:
shikari down
```

{{% /steps %}}
