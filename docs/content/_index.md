---
title: Shikari
layout: hextra-home
---

<div class="hx:mt-6 hx:mb-6">
{{< hextra/hero-headline >}}
  Multi-VM Local Clusters,&nbsp;<br class="hx:sm:block hx:hidden" />Powered by Lima.
{{< /hextra/hero-headline >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-subtitle >}}
  Spin up, scale, snapshot, and operate realistic multi-node Nomad, Consul, Vault, Boundary, and K3s clusters locally on macOS and Linux.
{{< /hextra/hero-subtitle >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-button text="Get Started" link="docs/getting-started/quickstart" >}}
</div>

<div class="hx:mt-6"></div>

{{< cards >}}
  {{< card link="docs/guides/declarative-clusters" title="Declarative shikari.yaml" icon="document-text" subtitle="Define servers, clients, and custom node groups in a single manifest and reconcile with shikari up / down." >}}
  {{< card link="docs/guides/scenarios" title="Git-Backed Scenarios" icon="collection" subtitle="Pull reusable scenarios from shikari-scenarios or private enterprise Git repositories." >}}
  {{< card link="docs/guides/node-groups" title="Named Node Groups" icon="server" subtitle="Go beyond server/client with custom groups like vault, ingress, or database nodes using their own templates." >}}
  {{< card link="docs/commands" title="Full Cluster Operations" icon="terminal" subtitle="Parallel exec, file copy, SSH config export, cluster-wide snapshots, readiness waits, and product health checks." >}}
{{< /cards >}}
