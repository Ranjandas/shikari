---
title: Configuration & Licenses
weight: 1
---

## User Configuration (`~/.shikari/config.yaml`)

Shikari reads optional machine-local defaults from `~/.shikari/config.yaml`. You can point to a different file with `--config <path>` or `SHIKARI_CONFIG`.

```yaml
parallelism: 3
scenarios:
  repo: Ranjandas/shikari-scenarios
  ref: main
```

### Rules & Precedence

- **Precedence:** CLI flag > environment variable > config file > built-in default.
- **Missing files:** If the default `~/.shikari/config.yaml` does not exist, Shikari uses built-in defaults silently. Passing an explicit `--config` or `SHIKARI_CONFIG` pointing to a missing file returns an error.
- **Strict validation:** Unknown keys and invalid values (such as `parallelism: 0`) return an error immediately so typos never go unnoticed.
- **Create-time defaults only:** Anything `scale`, `env`, or `list` needs later is recorded on the cluster's VMs as `SHIKARI_*` env vars, so editing `config.yaml` never changes how existing clusters behave.
- **No secrets in config:** Keep HashiCorp licenses in `~/.shikari/*.hclic` files instead.

### Environment Variable Overrides

| Environment Variable | Config Key | Default |
|---|---|---|
| `SHIKARI_CONFIG` | *(config file path)* | `~/.shikari/config.yaml` |
| `SHIKARI_PARALLELISM` | `parallelism` | `3` |
| `SHIKARI_SCENARIOS_REPO` | `scenarios.repo` | `Ranjandas/shikari-scenarios` |
| `SHIKARI_SCENARIOS_REF` | `scenarios.ref` | `main` |

## License Auto-Loading

License files (`*.hclic`) found in `~/.shikari/` are automatically loaded as environment variables during `create`, `scale`, and `up`.

- File `~/.shikari/consul.hclic` populates `CONSUL_LICENSE`.
- File `~/.shikari/nomad.hclic` populates `NOMAD_LICENSE`.
- Non-alphanumeric characters in filenames are normalized to `_` (e.g., `nomad-ent.hclic` → `NOMAD_ENT_LICENSE`).
- If a license variable is provided manually via `--env CONSUL_LICENSE=...`, auto-loading is skipped for that exact key.
- Empty or whitespace-only `.hclic` files emit a warning and are skipped.

Inspect which licenses will be auto-loaded:

```bash
shikari license list
```

{{< callout type="warning" >}}
Licenses are passed to VMs as environment variables, so Lima stores them in plain text in `~/.lima/<vm-name>/lima.yaml` and adds them to `/etc/environment` inside the VMs (readable by any user inside the VM). They are base64-encoded in the `limactl start --set` command line while VMs are being created. Destroying the cluster removes the copies in `~/.lima`. Do not share a VM's `lima.yaml` or `~/.lima` directory with a license loaded.
{{< /callout >}}
