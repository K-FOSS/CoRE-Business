# CoRE/CoRE-Business

CoRE Business contains the application charts and manifests for the business
and personal-service layer of the CoRE platform. It includes AI services,
automation, communications, office and collaboration tools, mail, ERP,
identity-integrated utilities and several legacy or experimental workloads.

This is live, environment-specific infrastructure. Manifests contain CoRE
domains, cluster assumptions, secret-store references and custom resource
types. They should not be applied to another Kubernetes environment without a
complete review.

## Deployment model

This repository supplies application implementations; fleet deployment is
owned by [CoRE Backplane](https://writemy.codes/CoRE/CoRE-Backplane). Argo CD
ApplicationSets under Backplane's `Apps/Business/` select clusters, choose a
path in this repository and inject environment-specific values. Many use the
`argocd-lovely-plugin` to combine Helm and Kustomize inputs.

```text
CoRE-Backplane Apps/Business ApplicationSet
  -> cluster-label selection
  -> path in CoRE-Business
  -> Lovely / Helm / Kustomize rendering
  -> target namespace
  -> Kubernetes resources and operators
  -> user-facing service
```

The presence of a chart here does not prove it is deployed. Start in the
Backplane repository and find the active ApplicationSet that references the
path. Some workloads are explicitly under `Apps/Business/Legacy/`; other
directories may be inactive, transitional or manually deployed.

## Repository areas

| Area | Paths | Examples |
| --- | --- | --- |
| AI and automation | `AI/`, `Automation/`, `BusinessProcesses/` | OpenWebUI, speech services, MCP integrations, n8n and workflow tooling. |
| Collaboration and productivity | `Office/`, `Communication/`, `Projects/`, `Tasks/` | Nextcloud, Collabora, Mattermost, Matrix, OpenProject and task services. |
| Identity-facing utilities | `Passwords/`, `Desktop/`, `Terminal/`, `Tools/` | Vaultwarden, Kasm, browser terminals, CyberChef and Draw.io. |
| Business systems | `ERP/`, `Finances/`, `Analytics/`, `Medical/`, `Education/` | ERPNext, finance, analytics, health and learning workloads. |
| Communications | `Mail/`, `AVoIP/`, `Voice/` | Mail, SIP, Asterisk, FreeSWITCH, conferencing and the standalone LiveKit WebRTC SFU. |
| Other application domains | `Family/`, `Feeds/`, `Knowledge/`, `Sharing/`, `Ambient/`, `Browsers/` | Knowledge, feeds, file sharing, ambient audio and browser automation. |
| Standalone/older manifests | `Apps/`, `Avatars/`, `HPSchool/`, `LocalAI/` | Raw manifests and earlier deployment layouts. |
| Experimental material | `Testing/`, `TMP/` | Validation workloads and temporary/legacy content. |

## Currently deployed charts

The following paths are referenced by non-legacy ApplicationSets in CoRE
Backplane. Follow each chart README for its deployment inputs and operational
notes:

| Chart | Backplane owner | Deployment scope |
| --- | --- | --- |
| [AI](AI/README.md) | [AI](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/AI.yaml), [AINode2](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/AINode2.yaml) | AI hub/MCP services, GPUStack with Authentik OIDC, a replicated CPU Speaches backend, and per-cluster LocalAI workers. |
| [Automation](Automation/) | [Automation](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Automation.yaml) | n8n with external database, Redis and S3 credentials. |
| [Ambient](Ambient/README.md) | [Ambient](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Ambient.yaml) | Moodist ambient-sound service on selected infrastructure clusters. |
| [Browsers](Browsers/) | [Browsers](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Browsers.yaml) | Selenium Grid browser automation. |
| [Landing](Landing/README.md) | [Landing](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Landing.yaml) | Forecastle application launchpad at `mylogin.space`, discovering exposed applications from selected namespaces. |
| [Desktop](Desktop/README.md) | [Desktops](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Desktops.yaml) | GPU-backed LinuxServer Selkies desktops, including 120 FPS OrcaSlicer and separate NVIDIA/Intel Steam streams; NVIDIA Steam starts in Big Picture with H.264 locked, and all routes use Authentik proxy authentication. |
| [Office](Office/README.md) | [Office](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Office.yaml) | Nextcloud and Collabora; the AVoIP chart provides its Talk high-performance backend. |
| [Mail](Mail/README.md) | [Mail](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Mail.yaml) | Multi-site Postfix, Dovecot, Rspamd and Maddy mail stack with DKIM/DNS and optional SimpleLogin. |
| [Projects](Projects/README.md) | [Projects](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Projects.yaml) | OpenProject with site-local PostgreSQL, generated temporary S3 credentials and persistent attachments. |
| [Vaultwarden](Passwords/VaultWarden/README.md) | [VaultWarden](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/VaultWarden.yaml) | Password vault, database identity and secret synchronization. |
| [Terminal](Terminal/README.md) | [Terminal](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Terminal.yaml) | Browser-accessible terminal workload. |
| [CyberChef](Tools/CyberChef/README.md) | [Cyberchef](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Cyberchef.yaml) | Public/private Gateway API route for CyberChef. |
| [Draw.io](Tools/DrawIO/README.md) | [DrawIO](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/DrawIO.yaml) | Public/private Gateway API route for Draw.io. |
| [openGym](Personal/Fitness/README.md) | [Fitness](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Personal/Fitness.yaml) | Personal workout tracker at `gym.mylogin.space`, with retained Longhorn data, bundled exercise media, and a retained legacy media claim. |
| [SnapOtter conversions](Tools/Conversions/README.md) | [Conversions](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Conversions.yaml) | Private Authentik-secured conversion service at `conotter.mylogin.space`, with PostgreSQL, Dragonfly and retained Longhorn data. |
| [Fediverse social](Social/Fediverse/README.md) | [Fediverse](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Social/Fediverse.yaml) | Live Mastodon, Bluesky and Tranquil stack; Sharkey chart support for `mylogin.social` is implemented but disabled pending site Dragonfly settings and allocation. |

The Fediverse social stack is live at `mastodon.mylogin.space`,
`bsky.mylogin.social`, and `tranquil-pds.mylogin.space` under the
[Fediverse ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Social/Fediverse.yaml),
which targets `core-home1-talos-prod` in `core-prod` and renders through Lovely.
Mastodon, the self-hosted Bluesky web client/PDS, and Tranquil PDS are the
current production services; the chart also contains optional Bluesky PDS
support, while PeerTube, Lemmy and related federated services are future
additions to this stack. The live value layer supplies the Mastodon
hostname, Gateway attachment and PostgreSQL/S3 provider names. It uses
Authentik OIDC, site PostgreSQL, S3 media storage and Dragonfly.
Mastodon web and Sidekiq share a 50Gi Longhorn RWX PVC for temporary uploads
using the Home1 non-migratable storage class.
The Mastodon Gateway route allows longer requests for media and profile-image
uploads while keeping short web timeouts and unlimited streaming connections.
The chart uses the site PostgreSQL pooling endpoint with a bounded per-process
connection pool; Mastodon read-replica routing is available as an opt-in value
when the storage layer publishes a hot-replica endpoint.
The chart scrapes streaming metrics natively and runs a pinned Ruby exporter
sidecar in each Mastodon web and Sidekiq pod. A weighted universal Sidekiq pool
is supplemented by dedicated feed, federation, pull, mailer and FASP workers,
with a singleton scheduler worker. Prometheus Operator PodMonitors scrape web,
streaming and all Sidekiq workloads plus the separate account exporter, and a
Grafana dashboard ConfigMap is published.
Mastodon web and Sidekiq send sampled OpenTelemetry traces to the site Alloy
OTLP/HTTP receiver.
Mastodon runs Glitch-soc 5.0.1 with a 5,000-character post limit and allows 15
pinned posts per account. Its Argo CD
sync uses pre-deployment database migrations, updates web/streaming and all
Sidekiq workers,
then runs post-deployment migrations; back up PostgreSQL before upgrading.
Web replicas prefer node spreading but may pack three or more pods on one node
when needed. Streaming prefers separate nodes and uses a `ScheduleAnyway`
topology spread constraint with `maxSkew: 2`, allowing a second replica on a
node when needed without enforcing a hard per-node cap.
Tranquil uses its supported bounded SQLx pool against the same primary endpoint;
its current release does not support a separate read-only database pool.

## Work in progress

[LinkStack](Social/Links/README.md) is prepared at `Social/Links` using BJW-S
Common, an official digest-pinned LinkStack image, a single SQLite-backed
replica, retained Longhorn storage and a public Gateway API route. It has no
active Backplane owner yet and requires a future single-cluster owner to inject
site identity, hostname, notification address and TLS listener values.

[Dawarich](Personal/History/README.md) is deployed from `Personal/History` by
the [Personal History ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Personal/History.yaml),
using BJW-S Common, a pinned upstream image, retained Longhorn import/storage
PVCs, site-local Dragonfly, automatically derived site-local PostgreSQL and
Authentik OIDC. The ApplicationSet supplies the site identity, production
namespace, gateway listener and Lovely rendering layer.

See the [repository guide](docs/REPOSITORY.md) for ownership discovery,
configuration layers and change validation.

## Platform integrations

Charts assume infrastructure supplied by CoRE Backplane, including:

- Argo CD and the Lovely rendering plugin.
- Gateway API and CoRE gateway/listener conventions.
- External Secrets secret stores such as `mainvault-core`,
  `corevault-rootsecrets` and older `vault-backend` references.
- CoRE Crossplane APIs such as `User` and `Database` resources.
- Authentik/OIDC, LDAP and platform-specific identity automation.
- Shared PostgreSQL, Redis/Dragonfly, S3-compatible storage, DNS, TLS,
  observability and persistent-storage services.

Secret references in Git are not secret values. Still review templates and
rendered manifests for literal passwords, tokens or deployable defaults.

## Agent and commit workflow

[Agent guidance](AGENTS.md) combines this repository's rules with the current
[CoRE Backplane guidance](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/AGENTS.md).
Requested implementation work includes validation, narrowly scoped commits and
normal pushes to the confirmed intended branch unless the user requests review
only, uncommitted changes or a PR. Deployment requests also include scoped Argo
CD reconciliation and downstream verification. Preserve unrelated work and
inspect the full outgoing commit range before publishing.

Use `type(scope): Summary` commit subjects, with a lowercase type, the component's
established capitalization and a sentence-case summary; for example,
`fix(AVoIP.Kamailio): Correct SIP routing`. Follow the
[repository procedure](docs/REPOSITORY.md#agent-git-and-reconciliation-workflow)
for publishing and deployment. Documentation-only changes need no cluster sync.

## Working with a chart

Before editing a path:

1. Find its owning ApplicationSet in CoRE Backplane's `Apps/Business/` tree.
2. Record the selected clusters, destination namespace, renderer and injected
   values or patches.
3. Inspect `Chart.yaml`, `values.yaml`, `templates/`, `kustomization.yaml`, raw
   resources and any embedded configuration together.
4. Confirm the required CRDs, operators, secret stores, gateways, databases
   and storage classes exist on the target cluster.
5. Render representative output, then review secrets, routes, selectors,
   namespaces, persistent data and deletion behavior.
6. Reconcile through Argo CD and observe downstream controllers plus the
   user-facing service.

For a conventional Helm-only chart, the local baseline is:

```sh
chart='AI'
helm dependency build "$chart"
helm lint "$chart"
helm template core-business "$chart" --values "$chart/values.yaml" >/tmp/core-business-rendered.yaml
git diff --check
```

Add the value layers injected by the owning ApplicationSet before treating the
render as representative. If the path also has a `kustomization.yaml`, remote
resources or Lovely patches, reproduce that composition order and inspect the
complete result. Do not apply the temporary render directly to a cluster.

## Current limitations

- There is no repository-wide automated chart-render or schema-validation
  workflow.
- Several dependencies refer to archived chart repositories, old versions or
  version ranges and require migration before a routine upgrade.
- Active, legacy and experimental directories are not labeled consistently in
  this repository; Backplane ownership is the best deployment indicator.
- Some large values/templates contain application configuration and embedded
  languages that need validation beyond YAML parsing.
- Site-specific hostnames and platform API dependencies limit portability.

## Documentation

- [CoRE-Business architecture and long-term plan](PLAN.md)
- [CoRE-Business implementation backlog](TODO.md)
- [Repository and deployment guide](docs/REPOSITORY.md)
- [AI stack](AI/README.md)
- [CoRE Backplane architecture](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/docs/ARCHITECTURE.md)
- [CoRE Backplane operations](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/docs/OPERATIONS.md)

Where documentation and manifests differ, the manifests, owning Backplane
ApplicationSet and observed controller state are authoritative.

AVoIP administration is enabled by the Backplane owner on YVR and YXL, with
SMS running in YVR and selected for YXL rollout, and managed SIP routing
enabled. DNS-only admin aliases use the existing site HTTPS gateway names;
the routes require Authentik. See
[deployment and rollback](AVoIP/docs/ADMIN.md).
