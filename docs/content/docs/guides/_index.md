---
title: Guides
weight: 2
sidebar:
  open: true
---

Deep dives into Shikari configuration, declarative manifests, enterprise scenario repositories, named node groups, and injected provisioning variables.

{{< cards >}}
  {{< card link="configuration" title="Configuration & Licenses" icon="cog" subtitle="User defaults in ~/.shikari/config.yaml and automatic *.hclic license loading." >}}
  {{< card link="declarative-clusters" title="Declarative Clusters (shikari.yaml)" icon="document-text" subtitle="Define clusters in YAML and reconcile with shikari up / down." >}}
  {{< card link="scenarios" title="Scenarios & Private Git Repos" icon="collection" subtitle="Pull scenarios from public or enterprise repositories and follow the layout standard." >}}
  {{< card link="node-groups" title="Named Node Groups" icon="server" subtitle="Add vault, ingress, or custom groups with their own templates and resources." >}}
  {{< card link="helper-variables" title="Helper Variables (SHIKARI_*)" icon="variable" subtitle="Environment variables automatically injected into every VM." >}}
{{< /cards >}}
