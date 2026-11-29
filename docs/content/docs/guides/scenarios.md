---
title: Scenarios & Private Git Repositories
weight: 3
---

Shikari separates VM lifecycle management from in-VM software provisioning. Reusable provisioning definitions live in **scenario repositories** (such as [Ranjandas/shikari-scenarios](https://github.com/Ranjandas/shikari-scenarios) or your organization's private Git repositories) and are fetched via `git`.

## Enterprise & Private Git Repositories

Because `shikari scenario` uses your native `git` client, it automatically works with SSH keys, macOS Keychain / Git credential helpers, GitHub Enterprise Server, GitLab, and Bitbucket—no custom token management needed.

Configure your default repository in `~/.shikari/config.yaml`:

```yaml
scenarios:
  repo: git@github.corp.example.com:platform/shikari-scenarios.git
  ref: main
```

Supported `repo` formats:

- **GitHub shorthand**: `Ranjandas/shikari-scenarios` (expanded to `https://github.com/Ranjandas/shikari-scenarios.git`)
- **HTTPS URL**: `https://git.corp.example.com/team/scenarios.git`
- **SSH URL**: `git@github.corp.example.com:team/scenarios.git`
- **Local path**: `/path/to/local/scenarios-repo` (useful for air-gapped environments or developing new scenarios)

You can override the repo or ref per command with `--repo` / `--ref` or via `SHIKARI_SCENARIOS_REPO` / `SHIKARI_SCENARIOS_REF`.

## Scenario Repository Layout Standard

To make any public or internal Git repository discoverable by Shikari, follow this layout:

```text
my-scenarios-repo/
└── scenarios/                  # optional wrapper directory (repo root is scanned if absent)
    ├── nomad-consul-quickstart/
    │   ├── hashibox.yaml       # Lima template
    │   └── provision.sh        # supporting scripts (copied alongside template)
    └── k3s-multinode/
        └── k3s-multinode.yaml
```

Shikari scans `scenarios/` if present (otherwise the repository root). A subdirectory `<name>/` is recognized as a scenario when it contains one of the following template files (checked in priority order):

1. `hashibox.yaml` or `hashibox.yml` *(default `shikari-scenarios` convention)*
2. `<name>.yaml` or `<name>.yml`
3. `lima.yaml` or `lima.yml`
4. A single `*.yaml` or `*.yml` file in the directory

Directories without a matching template (such as `packer/` or `.github/`) are ignored.

## Local Cache Layout (`~/.shikari/scenarios/`)

When you pull a scenario, Shikari copies the entire scenario directory (template + provisioning scripts + assets) into `~/.shikari/scenarios/<name>` (or `<name>@<ref>` when a specific ref is pinned) along with a `.shikari-scenario.yaml` metadata file recording the source repo, ref, and template filename.

## Common Workflows

```bash
# List scenarios in the configured remote repository
shikari scenario list

# List scenarios from a specific enterprise repo and tag
shikari scenario list --repo git@git.corp.example.com:team/scenarios.git --ref v2.0.0

# Pull a scenario (optionally pinned to a branch, tag, or commit SHA)
shikari scenario pull nomad-consul-quickstart
shikari scenario pull nomad-consul-quickstart@v1.2.0

# Overwrite an existing local copy
shikari scenario pull nomad-consul-quickstart --force

# List locally cached scenarios
shikari scenario list --local

# Print the resolved template path for scripting
shikari scenario path nomad-consul-quickstart

# Launch directly by scenario name (auto-pulls if not cached locally)
shikari create -n murphy -s 3 -c 3 --scenario nomad-consul-quickstart
```
