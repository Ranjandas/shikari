---
title: Shikari — The Professional Guide to Multi-VM Clusters
layout: hextra-home
---

<section class="safari-hero">
  <div class="safari-hero-grid">
    <div>
      <div class="safari-stamp">
        <span class="safari-stamp-dot"></span>
        <span>The Professional Guide · v0.10.0</span>
      </div>
      <h1 class="safari-hero-title">
        Tame <span class="safari-highlight">Multi-VM Clusters</span> on Your Laptop.
      </h1>
      <p class="safari-hero-sub">
        Spin up, scale, snapshot, and operate realistic Nomad, Consul, Vault, Boundary, and K3s clusters locally with Lima — complete with declarative manifests, private Git scenarios, and named node groups.
      </p>
      <div class="safari-actions">
        <a class="safari-btn-primary" href="docs/getting-started/quickstart/">Start the Expedition &rarr;</a>
        <a class="safari-btn-secondary" href="docs/commands/">CLI Reference</a>
      </div>
    </div>

    <div class="safari-terminal" aria-label="Shikari CLI preview">
      <div class="safari-terminal-bar">
        <div class="safari-terminal-dots">
          <span style="background:#d45b35"></span>
          <span style="background:#eab24c"></span>
          <span style="background:#38a169"></span>
        </div>
        <span>field-log · murphy</span>
      </div>
      <div class="safari-terminal-body"><span class="t-prompt">$</span> <span class="t-cmd">shikari up</span>
<span class="t-vm">[murphy-srv-01]</span> Lima VM murphy-srv-01 spawned successfully.
<span class="t-vm">[murphy-srv-02]</span> Lima VM murphy-srv-02 spawned successfully.
<span class="t-vm">[murphy-cli-01]</span> Lima VM murphy-cli-01 spawned successfully.
<span class="t-vm">[murphy-vault-01]</span> Lima VM murphy-vault-01 spawned successfully.

<span class="t-prompt">$</span> <span class="t-cmd">shikari status -n murphy</span>
<span class="t-dim">Cluster: murphy (scenario: nomad-consul-quickstart)</span>

<span class="t-tag">VM NAME          ROLE     STATUS   IP</span>
murphy-srv-01    server   <span class="t-ok">Running</span>  192.168.105.11
murphy-srv-02    server   <span class="t-ok">Running</span>  192.168.105.12
murphy-cli-01    client   <span class="t-ok">Running</span>  192.168.105.13
murphy-vault-01  vault    <span class="t-ok">Running</span>  192.168.105.14

<span class="t-ok">--- consul (healthy) ---</span>
<span class="t-ok">--- nomad (healthy) ---</span></div>
    </div>
  </div>
</section>

<!-- Original jungle-ridge & expedition trail divider -->
<div class="safari-trail-divider" aria-hidden="true">
  <svg viewBox="0 0 1200 72" fill="none" xmlns="http://www.w3.org/2000/svg" width="100%" height="56" preserveAspectRatio="none">
    <path d="M0 54 C 160 18, 320 68, 520 34 C 720 0, 920 62, 1200 28" stroke="#1b342a" stroke-opacity="0.35" stroke-width="2.5" stroke-dasharray="7 8" stroke-linecap="round"/>
    <circle cx="260" cy="43" r="5" fill="#e2a43b" stroke="#1b342a" stroke-width="2"/>
    <circle cx="600" cy="24" r="6.5" fill="#c24b27" stroke="#1b342a" stroke-width="2"/>
    <circle cx="940" cy="44" r="5" fill="#175943" stroke="#1b342a" stroke-width="2"/>
  </svg>
</div>

<div class="safari-section-head">
  <span class="safari-kicker">Field Guide · 3-Step Expedition</span>
  <h2 class="safari-section-title">From Zero to Multi-Node Lab in Three Panels</h2>
</div>

<div class="safari-comic-strip">
  <div class="safari-panel">
    <span class="safari-panel-badge">PANEL 01</span>
    <h3>Pick a Scenario or Write YAML</h3>
    <p>Pull from <code>shikari-scenarios</code> or your own private enterprise Git repo, or declare everything in <code>shikari.yaml</code>.</p>
    <div class="safari-panel-code">shikari scenario pull nomad-consul
shikari up -f shikari.yaml</div>
  </div>

  <div class="safari-panel">
    <span class="safari-panel-badge">PANEL 02</span>
    <h3>Wait, Verify &amp; Wire Your Shell</h3>
    <p>Block until cloud-init and services are healthy, then point your local CLI tools right at the cluster.</p>
    <div class="safari-panel-code">shikari wait -n murphy --products consul
eval $(shikari env -n murphy --tls nomad)</div>
  </div>

  <div class="safari-panel">
    <span class="safari-panel-badge">PANEL 03</span>
    <h3>Operate, Snapshot &amp; Reset</h3>
    <p>Run parallel commands, copy configs, scale groups with drain hooks, or rewind every VM to a clean snapshot.</p>
    <div class="safari-panel-code">shikari exec -n murphy -a -p 'uptime'
shikari snapshot restore -n murphy clean</div>
  </div>
</div>

<div class="safari-section-head">
  <span class="safari-kicker">Field Kit · Core Capabilities</span>
  <h2 class="safari-section-title">Built for Serious Local Cluster Labs</h2>
</div>

{{< cards >}}
  {{< card link="docs/guides/declarative-clusters" title="Declarative shikari.yaml" icon="document-text" subtitle="Describe servers, clients, custom groups, images, and env vars once — reconcile anytime with shikari up / down." >}}
  {{< card link="docs/guides/scenarios" title="Public & Enterprise Git Scenarios" icon="collection" subtitle="Native git cloning works out of the box with SSH keys, private repos, and a clean scenario layout standard." >}}
  {{< card link="docs/guides/node-groups" title="Named Node Groups" icon="server" subtitle="Add vault, ingress, or database groups with their own templates, resources, and SHIKARI_VM_GROUP context." >}}
  {{< card link="docs/commands/operations" title="Day-2 Cluster Ops" icon="terminal" subtitle="Parallel exec, broadcast copy, SSH config export, cluster-wide snapshots, readiness waits, and shikari doctor." >}}
{{< /cards >}}

<div class="safari-lore">
  <svg class="safari-lore-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none" aria-hidden="true">
    <circle cx="32" cy="32" r="29" fill="#F3E5C0" stroke="#1B3B2F" stroke-width="3"/>
    <path d="M16 37C16 24.5 23 17 32 17C41 17 48 24.5 48 37H16Z" fill="#DFB262" stroke="#1B3B2F" stroke-width="2.8" stroke-linejoin="round"/>
    <ellipse cx="32" cy="16.5" rx="4" ry="2.2" fill="#C78A2E" stroke="#1B3B2F" stroke-width="2.4"/>
    <path d="M16.2 33.5C21 35 26.5 35.6 32 35.6C37.5 35.6 43 35 47.8 33.5V37.5H16.2V33.5Z" fill="#B84A27" stroke="#1B3B2F" stroke-width="2.4" stroke-linejoin="round"/>
    <path d="M9 39.5C14.5 36.2 23 35.5 32 35.5C41 35.5 49.5 36.2 55 39.5C51 43.8 42.5 45.5 32 45.5C21.5 45.5 13 43.8 9 39.5Z" fill="#E9C67E" stroke="#1B3B2F" stroke-width="2.8" stroke-linejoin="round"/>
    <path d="M32 22L33.8 26.2L38 28L33.8 29.8L32 34L30.2 29.8L26 28L30.2 26.2L32 22Z" fill="#1B3B2F"/>
  </svg>
  <p>
    <strong>Why "Shikari"?</strong> Inspired by the classic Indian comic-book safari guide — an unlikely adventurer who always emerges victorious from the wildest jungles. Shikari guides you through the wilds of multi-VM distributed clusters so your labs boot cleanly, behave predictably, and reset in seconds.
  </p>
</div>
