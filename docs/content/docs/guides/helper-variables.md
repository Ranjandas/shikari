---
title: Helper Variables (SHIKARI_*)
weight: 5
---

When creating or scaling VMs, Shikari injects `SHIKARI_*` environment variables into each VM's Lima configuration. Provisioning scripts inside scenario templates can read these variables to configure clustering, roles, and quorum without hardcoding topology details.

## Injected Variables Reference

| Variable | Description | When Set |
|---|---|---|
| `SHIKARI_CLUSTER_NAME` | Name of the cluster (e.g., `murphy`). Also used by Shikari to verify cluster membership. | Always |
| `SHIKARI_VM_MODE` | Node role: `server`, `client`, or the custom group name (e.g., `vault`). | Always |
| `SHIKARI_VM_GROUP` | Logical node group: `server`, `client`, or the custom group name (e.g., `vault`). | Always |
| `SHIKARI_SERVER_COUNT` | Total server count targeted when the VM was created or scaled. | Always |
| `SHIKARI_CLIENT_COUNT` | Total client count targeted when the VM was created or scaled. | Always |
| `SHIKARI_LAUNCH_MODE` | Either `create` or `scale`. | Always |
| `SHIKARI_TEMPLATE` | Resolved template locator (absolute file path or `template://...`, including per-group overrides), inherited by `scale`. | Always |
| `SHIKARI_SCENARIO_NAME` | Scenario name derived from the template (unless already set by the template or `--env`). Shown in `shikari list`. | Always |
| `SHIKARI_SERVER_IPS` | Comma-separated IPv4 addresses of server VMs, sorted by VM name. | On clients/groups when `create --ordered` is used |
| `SHIKARI_IMAGE` | Absolute path of custom `--image` or per-group `image` override, inherited by `scale`. | When `--image` or group `image` is set |
| `SHIKARI_NETWORK` | Custom `--network` override, inherited by `scale`. | When `--network` is set |
| `SHIKARI_CPUS` | Per-VM CPU override, inherited by `scale` per role/group. | When `--cpus`, role, or group CPUs are set |
| `SHIKARI_MEMORY` | Per-VM memory override, inherited by `scale` per role/group. | When `--memory`, role, or group memory is set |
| `SHIKARI_DISK` | Per-VM disk override, inherited by `scale` per role/group. | When `--disk`, role, or group disk is set |
| `SHIKARI_USER_ENV_KEYS` | Comma-separated list of non-license user `--env` keys, inherited by `scale`. | When user `--env` vars are passed |

{{< callout type="info" >}}
`SHIKARI_SERVER_COUNT` and `SHIKARI_CLIENT_COUNT` reflect the size of the cluster when each VM was provisioned. On `scale`, newly created VMs receive the updated counts (roles not passed to `scale` keep their current count), while existing VMs retain the counts they were created with.
{{< /callout >}}

## Safe Value Encoding

All environment variable values are base64-encoded and decoded by Lima's `yq` using `@base64d` (compatible with Lima `v2.1+`, where `strenv()` is disabled). Values containing quotes, spaces, commas, backslashes, or newlines are passed safely without shell interpolation.
