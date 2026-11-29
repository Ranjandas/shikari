---
title: Documentation
next: /docs/getting-started/installation
---

**Shikari** is an opinionated CLI that creates and manages multi-VM local clusters using [Lima](https://lima-vm.io). Originally built for HashiCorp stacks (Nomad, Consul, Vault, Boundary) and K3s, Shikari handles VM provisioning, parallel lifecycle operations, metadata tracking, and day-2 operations while delegating in-VM application setup to reusable scenario templates.

{{< cards cols="2" >}}
  {{< card link="getting-started/installation" title="Installation & Setup" icon="download" subtitle="Prerequisites, supported platforms, installation, doctor checks, and shell completion." >}}
  {{< card link="getting-started/quickstart" title="Quickstart" icon="lightning-bolt" subtitle="Launch your first multi-VM cluster in minutes using imperative CLI or shikari.yaml." >}}
  {{< card link="guides" title="Guides" icon="book-open" subtitle="Configuration, declarative clusters, enterprise scenarios, named node groups, and helper variables." >}}
  {{< card link="commands" title="CLI Reference" icon="terminal" subtitle="Complete reference for every Shikari subcommand and flag." >}}
{{< /cards >}}
