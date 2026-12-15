# Repository and deployment guide

See [AVoIP administration](../AVoIP/docs/ADMIN.md) for site-local admin access,
shared provider/DID configuration, verification evidence and routing activation.
The [UI design specification](../AVoIP/docs/UI-DESIGN.md) covers the inbox and admin pages.
AVoIP Admin also supports configurable [call Limit Profiles](../AVoIP/docs/ADMIN.md#call-limit-profiles)
for DID/inbound and extension/outbound calls, including tenant and site defaults;
the shared catalog uses the existing CoRE-Voice database, while quota counters
remain local to each telephony site.

The [Caller Intelligence design package](../AVoIP/docs/caller-intelligence/README.md)
records AVoIP discovery, API/data/cache proposals, provider licensing and budgets,
and a staged protection rollout. These are proposed contracts, not deployed resources.

For SIP Core keypad failures, use the [INFO routing and ACK verification
guide](../AVoIP/docs/SIPCORE-DTMF.md). It explains MIME classification,
scoped Kamailio reconciliation and verification without logging PINs or digits.
For remote hangups, also check the [retransmitted-answer Contact alias
repair](../AVoIP/docs/SIPCORE-REMOTE-HANGUP.md).
For native SIP-over-TLS ACK loss, Envoy flow reuse and retransmitted SDP,
use the [TLS dialog runbook](../AVoIP/docs/NATIVE-SIP-TLS.md).
The [AVoIP registrar path](../AVoIP/README.md) uses each Kamailio pod's
private TLS profile to verify FreeSWITCH before looking up extension `7101`;
Kamailio core logging defaults to level `1`.
Its Home1-only FreeSWITCH AVP/SDES compatibility setting must be verified
with a live Groundwire call after the scoped rollout.

CoRE Business is organized by application domain. Most top-level deployment
directories are Helm charts, but some also include Kustomize input or raw
Kubernetes resources. The corresponding Argo CD ApplicationSets live in the
separate CoRE Backplane repository.

## Finding deployment ownership

For a path such as `Office`:

1. Search `CoRE-Backplane/Apps/Business/` for the CoRE Business repository URL
   or `path: Office`.
2. Read the ApplicationSet generators and cluster-label selectors.
3. Record `targetRevision`, destination namespace and whether Lovely is used.
4. Read all values and patches injected by the ApplicationSet.
5. Inspect the whole local path, including Helm, Kustomize, remote resources
   and raw YAML.

From a sibling checkout of CoRE Backplane, useful searches include:

```sh
rg -n 'K-FOSS/CoRE-Business|path: Office' Apps/Business
rg -n 'argocd-lovely-plugin|namespace:|targetRevision:' Apps/Business
```

A search result is only a possible owner. Confirm the entry is active and its
generator selects the intended registered cluster. References under
`Apps/Business/Legacy/` identify legacy deployment paths.

## Configuration layers

A deployed resource may be affected by:

1. This repository's `values.yaml` and templates.
2. A chart dependency and its defaults.
3. Values injected by the Backplane ApplicationSet.
4. Local or remote Kustomize resources and patches.
5. The Lovely renderer's composition order.
6. Admission webhooks and application-specific operators.
7. Crossplane resources that create identities, databases or secrets.

Inspect every applicable layer. A successful render with only local default
values does not show what Argo CD will deploy.

## Common integration patterns

### Phone-number commit guard

The repository's [phone-number commit guard](PHONE-NUMBER-GUARD.md) documents
the local pre-commit and commit-message hooks and how to enable them in a
checkout.

### Remote hangup latency investigation

The application-boundary findings and current AVoIP gateway investigation are
documented in [remote hangup latency](remote-hangup-latency.md). The latest
trace shows an unanswered carrier BYE followed by a separate browser BYE, and
a five-second FreeSWITCH bridge-leg teardown gap. It does not establish
carrier-BYE receipt time at Sofia or identify a CoRE-Business call-state
handler on the signaling path. The issue remains intermittent and unresolved.

### Secrets

The repository uses `ExternalSecret` to read from platform secret stores and
`PushSecret` or Crossplane connection secrets to publish generated material.
Store references are environment-specific. Do not replace them with literal
credentials for convenience, and do not expose rendered Secret data in logs or
reviews.

### Identity

Custom `mylogin.space/v1alpha1` `User` resources, Authentik Terraform
workspaces, LDAP configuration and OIDC settings participate in the same
identity flow. Review redirect URIs, group/entitlement bindings and service
accounts together.

The active [AI chart](../AI/README.md), owned by the
[AI ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Tools/AI.yaml)
and
[AINode2 ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Tools/AINode2.yaml),
creates GPUStack's Authentik OIDC provider and application through a Crossplane
Terraform Workspace. Access is limited to the managed `GPUStack Users` group;
the generated client credentials are delivered to the GPUStack server through
a connection Secret rather than stored in Git. The chart can also reconcile
named GPUStack API keys from Kubernetes-generated Secrets. This workflow
requires a separately managed, management-scoped bootstrap API key and keeps
consumer token values out of Git and controller logs.

The active [Desktop chart](../Desktop/README.md), owned by the
[Desktops ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Tools/Desktops.yaml),
creates Authentik single-application proxy providers through a Crossplane
Terraform Workspace. Provider attachment is deliberately manual so an identity
operator can review the target outpost. Envoy Gateway SecurityPolicies use
fail-closed external-authorization checks against the configured outpost to
protect each desktop HTTPRoute; access is granted through the `Desktop Users`
Authentik group after attachment. The OrcaSlicer and Steam workloads fix the
Selkies stream target at 120 FPS; achieving a visible 120 Hz refresh also
depends on client display and browser support and sufficient network and GPU
capacity. The NVIDIA Steam instance uses a 250 GiB RWO game volume; the Intel
instance uses a dedicated 300 GiB `desktop-rwx` RWX volume. Both use a
container-scoped unconfined seccomp profile required by game sandboxing. The
NVIDIA instance's blanket toleration accepts all node taints, subject to its
AMD64, CUDA 13 and GPU scheduling constraints. It starts Steam in Big Picture
mode and locks the Selkies stream to the H.264 encoder and streaming mode.

### Networking

Newer paths generally expose HTTP services through Gateway API `HTTPRoute`
resources. Confirm the referenced gateway, namespace permissions, listener
section, hostname, TLS certificate and security policy. Older paths may still
contain Ingress, Istio `VirtualService`, LoadBalancer annotations or raw
service exposure.

### Data services

Applications commonly rely on shared PostgreSQL, Redis/Dragonfly and
S3-compatible object storage. Review database ownership, credentials, bucket
policy, persistence, backup coverage and deletion semantics before changing a
connection or resource identity.

AVoIP's [Flowroute SMS stack](../AVoIP/docs/FLOWROUTE-SMS.md) has separate web,
API, and webhook workloads. The webhook stores inbound message records in its
`CoRE-Voice` User claim database. Its two-or-more stateless replicas deduplicate
Flowroute retries by message ID. YVR's public callback route requires
a provisioned callback token and immutable webhook image digest. YXL's
desired SMS stack uses separate public hostnames and does not enable the
legacy Flowroute callback. The protected
API uses the same PostgreSQL records for conversations and sends through
Flowroute with separate Vault sourced credentials. The service uses the
current global PSQL provider; YXL's User connection URI instead targets its
site-local PGPool frontend to that global cluster. These layers are owned by the
[AVoIP ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml),
[PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml),
and [User implementation](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User).
`AVoIP Admins` desired state declares the `voip@` aliases on `snd.fyi`,
`resolvemy.host` and `writemy.codes` as separate Authentik LDAP group attribute
values; reconciliation retains its existing shared SMS number attributes.
Postfix still requires an LDAP-backed lookup to confirm that these values are
visible through the deployed Outpost.

The active, multi-site [Mail chart](../Mail/README.md), owned by the
[Mail ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Mail.yaml),
uses the current
[`mylogin.space` User XRD](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
to provision Maddy's PostgreSQL database and S3 service account. Its merge
generator targets the approved `dc1-k3s-node1`, `core-dc1-talos-prod` and
`core-home1-talos-prod` clusters. Lovely injects each cluster's DNS domain,
LDAP endpoint, site-local PostgreSQL and Dragonfly endpoints, and PostgreSQL/S3
provider names into Maddy, Postfix, Dovecot and Rspamd. Those dependencies are
defined by the
[PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml),
[storage base ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Base.yaml),
and
[Dragonfly ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Dragonfly/CoRE.yaml).
Dragonfly credentials remain platform-managed and are rendered into Rspamd's
configuration by External Secrets rather than committed to this repository.
The checked-in values remain DC1 K3s defaults; validate a render with every
target's injected values before changing this production stack.
Postfix accepts the three public alias domains through virtual alias mapping
and expands Authentik group members to their primary `mail.mylogin.space`
addresses; `mail.mylogin.space` remains the mailbox domain.
The selected Mail credential hub exclusively owns the generated Postfix,
Maddy and optional SimpleLogin identities and publishes their connection
fields below its cluster path in the shared Vault store. Other Mail targets
pull from that selected hub path into workload-local Secrets. Chart deletion
retains both the remote records and the last spoke copies, so credential
decommissioning and rotation remain explicit operator actions.
The hub also owns Mail's `DKIMKey` and publishes its generated private key
below the selected cluster path; spokes recreate the expected local DKIM Secret
through External Secrets and do not generate independent signing identities.
The Mail chart selects `dc1-k3s-node1` as that credential hub and uses the
[BJW-S common library](https://bjw-s-labs.github.io/helm-charts/docs/common-library/)
to generate its standard workloads, Services, persistence and optional route;
operator-specific custom resources remain explicit Helm templates.

The active [Office chart](../Office/README.md), owned by the
[NextCloud ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Tools/NextCloud.yaml),
uses the CoRE `User` resource's temporary S3 access key, secret key and session
token to authenticate a Crossplane Terraform Workspace. The Workspace creates
a durable MinIO service account and publishes its generated key pair to the
Secret consumed by Nextcloud. The Workspace uses an `Orphan` deletion policy,
so permanent removal requires explicit service-account revocation.

Nextcloud Talk's high-performance backend is deployed from the AVoIP chart on
Home1/YVR, alongside Office. The [AVoIP ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
owns the signaling Gateway route and public TURN/media LoadBalancer. The
same ApplicationSet supplies the complete
[named Kamailio instance list](../AVoIP/README.md#named-kamailio-instances)
for each AVoIP site. The Admin catalog currently routes the voice DID to YVR
extension `67` and the other DID to extension `66` at both sites. Each DID's
post-answer fax detection setting can transfer detected faxes to the existing
receiver. The
[AVoIP inbound call path](../AVoIP/docs/PHONE-TREE.md) records the DID routes,
IVR behavior, GG playback after failed inbound Asterisk handoffs, and retained
fax spool. The [inter-site voice investigation](../AVoIP/docs/INTERSITE-VOICE.md)
records the 2026-10-17 CANCEL and FreeSWITCH rejection causes and the
remaining live call checks. The
chart's [private Kamailio role](../AVoIP/docs/KAMAILIO-VALUES.md),
[YXL and YVR carrier mTLS transport and YVR Asterisk NANP outbound calling](../AVoIP/docs/OUTBOUND-PILOT.md) and
[private PostgreSQL-backed registrar pilot](../AVoIP/docs/INTERNAL-REGISTRAR.md),
and the opt-in HA registrar backend in the [AVoIP chart](../AVoIP/README.md)
are documented separately: YXL and YVR enable the carrier mTLS transport
while only YVR Asterisk SIP Core account `7101` is configured for general
standard NANP outbound calls. The desired-state update places regional
Flowroute registrations in two-replica FreeSWITCH deployments at both sites
and keeps inbound DIDs on Kamailio; the existing carrier path continues to anchor media through
RTPEngine. FreeSWITCH includes its configured outbound codec preferences on
the Flowroute leg so G.711 can be negotiated when the SIP Core leg uses a
different codec. The private registrar remains disabled in the
[AVoIP ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml).
For the YVR public IVR callback, Kamailio checks the main voice DID against
the provider's verified E.164 caller ID list after normalizing an 11-digit
FreeSWITCH From user; see the [SIP Core callback route](../AVoIP/docs/SIPCORE-HASS.md).
YXL uses that carrier link for Admin-managed YVR DID destinations. The exact peer
allowlist and rollback are documented in the
[inter-site voice guide](../AVoIP/docs/INTERSITE-VOICE.md).
The registrar pilot requires a site-local `User` database claim and migration
Job; it is not yet an operational SIP user service or WSS ingress.
Separately, Home1's static SIP Core extension pilot is active over the
three-replica WSS edge with the digest-pinned LF-heartbeat image; the operator
confirmed a long-lived registration and a successful ring/audio test. This
does not enable the dynamic registrar or first-party webphone. See the
[SIP Core live status](../AVoIP/docs/SIPCORE-HASS.md#verified-pilot).
The Nextcloud administrator still needs to register `https://talk.mylogin.space`
with the generated signaling secret and configure the `talk-media.mylogin.space`
TURN endpoint; see [AVoIP setup and verification](../AVoIP/README.md#nextcloud-talk-high-performance-backend).
The AVoIP chart also mounts a retained, cluster-local RWX sound library into
enabled Asterisk and FreeSWITCH workloads and serves a browser recorder/editor
under Homer's hostname. The [sound library guide](../AVoIP/docs/avoip/sound-library.md)
documents the Authentik group, WAV format, PBX file paths and retained-volume
behavior; the [AVoIP ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
selects the production clusters and existing StorageClass values.
The active YXL DIDs cross the authenticated inter-site link to their
Admin-selected YVR destinations; see the [phone tree](../AVoIP/docs/PHONE-TREE.md).
Kamailio and RTPEngine default listeners use each pod's Downward API address for
concrete local HEP source metadata; [Homer verification](../AVoIP/docs/HOMER.md#verification)
distinguishes locally emitted traces from received SIP peer addresses.
Kamailio's private UDP NG control uses explicit request timeout/retries and
periodic RTPEngine redetection after transient errors; see [AVoIP RTPEngine
recovery](../AVoIP/docs/avoip/rtpengine-ha.md).

The active [Vaultwarden chart](../Passwords/VaultWarden/README.md), owned by the
[VaultWarden ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Tools/VaultWarden.yaml),
runs the upstream Vaultwarden image through the BJW-S common library chart. A
hub-only [`mylogin.space` User
claim](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
provisions its stable PostgreSQL role and `bitwarden` database with the site's
providers, while the workload connects through the target's site-local PGPool
endpoint defined by the [PostgreSQL
ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Storage/PSQL.yaml).
The owning ApplicationSet must inject cluster/site identity, the PGPool host
and the hub-only User enablement; the chart verifies that the enabled claim is
rendering on the configured hub cluster. A hub-only External Secrets
`PushSecret` publishes the generated connection fields to the shared Vault
store, and spoke-only `ExternalSecret` resources recreate the workload Secret
without duplicating the User claim or database role.

Vaultwarden's `/data` directory is stored on a retained 1 GiB Longhorn
`ReadWriteOnce` PVC, preserving its local RSA private key and mobile client
sessions across pod replacement. The claim survives Argo CD pruning and
Application deletion; its data needs deliberate recovery or deletion during
decommissioning. No recurring Longhorn backup job is selected for this claim.

The active AI chart provisions OpenWebUI's database identity on the site-local
`psql-<datacenter>-<region>` providers and connects it to the corresponding
`psql-local.<cluster>.<datacenter>.<region>.mylogin.space` endpoint. OpenWebUI
uses the same site's TLS-enabled Dragonfly service for its cache and websocket
manager, with namespace-local credentials synchronized through External
Secrets and explicit logical database allocations `150` and `151`.

The AI chart's separate CPU and NVIDIA CUDA Speaches backends share their
downloaded model cache using a chart-managed Longhorn ReadWriteMany
StorageClass. The StorageClass disables Longhorn volume migration and retains
the underlying PV after claim deletion; operators must deliberately recover or
delete that retained data when removing the backends. The `core-speaches-cpu` and
`core-speaches-cuda` Services are exported as Cilium ClusterMesh global
services from each target cluster and prefer healthy local backends, falling
back to shared remote backends only when local endpoints are unavailable.
The Gateway distributes traffic evenly between CPU and CUDA by default.
Kubernetes `ClientIP` affinity pins direct clients, while the Gateway policy
uses a generated secure cookie for per-session consistent hashing and disables
HTTP stream timeouts. The CUDA backend has a blanket `operator: Exists`
toleration and can therefore tolerate every node taint when its shared-GPU
resource and remaining scheduling constraints match.

## Active SnapOtter conversions

[SnapOtter conversions](../Tools/Conversions/README.md) uses BJW-S Common 5.0.1
for a non-root workload, Service, retained Longhorn PVC and private
Authentik-secured Gateway API route at `conotter.mylogin.space`. It is owned by
the [Conversions ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Conversions.yaml),
which selects `core-home1-talos-prod`, deploys to `core-prod` and renders with
Lovely. The ApplicationSet injects `cluster.name`, `datacenter` and `region`,
and preserves resources on deletion.

The chart pins [SnapOtter 2.3.0](https://github.com/snapotter-hq/SnapOtter/releases/tag/v2.3.0)
to its multi-platform image digest. This release fixes six security
advisories, including one high-severity issue. PostgreSQL currently uses the
User claim's single database-owner role for runtime and migrations; the
upstream-supported separate migration URL is not configured because this
deployment does not provision a second database identity.

Following GPUStack in the [AI ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/AI.yaml),
the chart automates an Authentik OAuth2 provider/application, `SnapOtter Users`
group and entitlement bindings through a Crossplane Terraform Workspace.
Generated OIDC credentials go directly to a connection Secret. SSO creates
ordinary users with email auto-linking disabled; local login remains
available for recovery. A CoRE User claim provisions the PostgreSQL role and
owned database using the selected site's `psql-<datacenter>-<region>`
providers. The app uses the matching `psql-local` endpoint from the
[PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml).
Missing site identity fails rendering. An ExternalSecret reads the selected
site's Dragonfly password from `corevault-rootsecrets` at
`Storage/DragonFly/CoRE/<region>/<datacenter>/<cluster.name>/Creds`, as published
by the [Dragonfly ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Dragonfly/CoRE.yaml).
It builds a TLS URL on logical database 152 and Reloader restarts the workload
on Secret changes. All BullMQ pools use the `{snapotter}` hashtag for the
shared server's existing hashtag locking. The separate `snapotter-runtime`
Secret is now generated once by External Secrets' Password generator with
distinct immutable bootstrap-password and cookie-secret values, retained
independently of the ExternalSecret owner. Logical database selection does not
isolate shared credentials;
queue compatibility and recovery must be verified after reconciliation.

See the component README for provisioning, allowed/denied SSO verification,
operator conditions and recovery. Argo removal retains the data PVC and User
claim; the User composition also orphans SQL roles/databases. OIDC Workspace
removal deletes its managed Authentik resources. Removing group membership
does not revoke existing SnapOtter sessions or local accounts.

## Active OpenProject

[OpenProject](../Projects/README.md) is owned by the
[Projects ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Projects.yaml),
which selects `core-home1-talos-prod`, deploys to `core-prod`, and renders the
chart through Lovely. The chart uses BJW-S Common rather than the previous
third-party OpenProject chart. It consumes the current
[`mylogin.space` User XRD](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
for the existing PostgreSQL database and S3 bucket. Temporary S3 credentials
are written to an explicit namespace-local Secret and loaded by the workload;
the old Vault-backed OpenProject S3 Secret is no longer rendered.

The User Composition refreshes temporary S3 credentials, and the workload has
Reloader annotations for both the User connection Secret and S3 credential
Secret. Removing the chart does not delete the orphaned PostgreSQL or S3 data;
verify downstream User, provider, Secret and storage conditions before testing
the public route.

## Active Landing

[CoRE Landing](../Landing/README.md) publishes Forecastle as the application
launchpad at `mylogin.space`. It is owned by the [Landing ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Landing.yaml),
which selects the `core.mylogin.space` tenant's bare-metal infrastructure
cluster in `yvr` and deploys to `core-prod` with direct Helm rendering at
`targetRevision: HEAD`. The ApplicationSet enables namespace creation and
server-side apply and preserves resources when the generated Argo CD
Application is deleted.

The chart uses its local `prod` values for the `core-prod` namespace, `main-gw`
Gateway and `https-myloginspace` listener. Forecastle reads annotated Ingress,
HTTPRoute and `ForecastleApp` resources cluster-wide through the upstream chart's
RBAC, but displays only the configured `core-prod` namespace. Authentication is
not provisioned by this chart; review any gateway policy before exposing the
launchpad. Verify the route, `/healthz`, namespace-scoped discovery and CRD
discovery after reconciliation.

## Active Fediverse social stack

[Fediverse social](../Social/Fediverse/README.md) is the repository's federated-
social stack. Its current production components run the official Mastodon image
with BJW-S Common 5.0.1, a self-hosted Bluesky web client, separate web,
streaming and Sidekiq Deployments, a
migration hook, and a public Gateway API HTTPRoute. It is live
at `mastodon.mylogin.space` and `bsky.mylogin.social`, and owned
by the [Fediverse ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Social/Fediverse.yaml),
whose merge generator selects `core-home1-talos-prod` for the `yvr` bare-metal
site and deploys to `core-prod` with Lovely at `targetRevision: HEAD`.

The chart also contains Bluesky PDS support under the `bluesky` values tree;
the web client uses `bsky.mylogin.social` and the PDS remains at
`pds.mylogin.space`. Sharkey support for `mylogin.social` is implemented in
the chart but remains disabled. Its site-local Dragonfly endpoint and password
Secret must be injected by the ApplicationSet, and its Redis database number
must be allocated in Backplane's Dragonfly registry before activation. It uses
a retained Longhorn PVC for media files and a dedicated PostgreSQL `User`
claim. PeerTube and Lemmy are not yet represented as workloads.

The current ApplicationSet injects `env`, `datacenter`, `region`, cluster
identity, the `mastodon.mylogin.space` hostname, the `main-gw` /
`https-myloginspace` Gateway attachment, and the PostgreSQL/S3 provider names.

The chart follows the current
[`mylogin.space` User XRD](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
to provision PostgreSQL and an S3 bucket/service account, using the selected
site's [PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml)
and [storage base ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Base.yaml).
Crossplane Terraform creates the Authentik OIDC provider, application, access
group and entitlement bindings. A 50Gi Longhorn RWX PVC using Home1's
non-migratable storage class supplies shared temporary upload space to Mastodon
web and Sidekiq; PostgreSQL and S3 remain
the durable stores, while Mastodon signing/session keys are
generated once, pushed to Vault and restored through External Secrets.
`OMNIAUTH_ONLY` defaults to true, so group
membership and email-verification policy must be reviewed before exposing the
public route.
Tranquil PDS is also live at `tranquil-pds.mylogin.space` on the pinned
`v0.8.0` image, with its User-managed PostgreSQL database, S3 blob storage,
Valkey-compatible cache, and Authentik OIDC route.
Mastodon uses the site PostgreSQL pooling endpoint and a bounded per-process
connection pool. Its 4.2+ read-replica support is exposed as an opt-in chart
value and remains disabled until the storage layer publishes a hot-replica
endpoint; Synapse/MAS and Tranquil remain on their supported primary database
paths. Tranquil’s SQLx pool is bounded per replica, but its current release has
no separate read-only pool.
Mastodon web and Sidekiq use per-pod Ruby Prometheus exporter sidecars, while
streaming exposes native metrics; Prometheus Operator PodMonitors scrape all
three and the separate account exporter, and the chart provides a dashboard
ConfigMap for Grafana's syncer. The web Service has no metrics port.
Mastodon web and Sidekiq export 10-percent sampled OpenTelemetry traces to the
site-local Alloy OTLP/HTTP receiver, which forwards them to Tempo.
The pinned Glitch-soc Mastodon 5.0.1 image uses the configured 5,000-character
`MAX_TOOT_CHARS` post limit and allows 15 pinned posts per account through
`MAX_PINNED_TOOTS`. The chart runs pre-deployment database migrations,
updates the web, streaming and Sidekiq workloads, then runs post-deployment
migrations. Back up PostgreSQL before reconciliation.
Web replicas prefer spreading across nodes but may schedule three or more pods
on one node when needed; streaming retains required anti-affinity.

## Repository status

The live [openGym chart](../Personal/Fitness/README.md) is owned by the
[Fitness ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Personal/Fitness.yaml).
It deploys through Lovely to `core-fitness-prod` on
`core-home1-talos-prod`, with a Gateway API route at `gym.mylogin.space`,
retained Longhorn data and a legacy exercise-media claim, and Authentik
forward-auth. openGym v1.4.2 bundles exercise media in its web image; the
legacy media claim is retained but unmounted. Both pods disable automatic
service-account token mounts, run non-root with read-only root filesystems,
bounded `/tmp` storage and resource limits. The ApplicationSet preserves
resources on deletion; back up the `/data` claim before migration or removal,
and inspect the legacy media claim before manual cleanup. Verify
`/api/health`, profile creation, passkey sign-in from a second device and
exercise-media loading after reconciliation.

The prepared [LinkStack chart](../Social/Links/README.md) has no active
Backplane owner. It follows the current single-replica, retained-Longhorn and
Gateway API pattern, but must not be treated as deployed until a non-legacy
ApplicationSet references `Social/Links` and supplies its site values.

Use these as working heuristics, not a formal lifecycle contract:

- An active Backplane `Apps/Business/` reference is the strongest indicator of
  an actively deployed path.
- A reference under `Apps/Business/Legacy/` is transitional or legacy.
- `TMP/` and `Testing/` are experimental and must not be assumed safe for
  production.
- `Apps/`, `Avatars/`, `HPSchool/` and `LocalAI/` contain standalone or earlier
  layouts that may not follow current chart conventions.
- A chart without a Backplane reference may be inactive, manual, a dependency,
  or planned work.

## Validation baseline

For a conventional Helm-only chart:

```sh
chart='AI'
helm dependency build "$chart"
helm lint "$chart"
helm template core-business "$chart" --values "$chart/values.yaml" >/tmp/core-business-rendered.yaml
git diff --check
```

Add representative ApplicationSet-injected values. Validate Kustomize/Lovely
output where used, and validate embedded configuration with its own parser.
Dependency builds may create ignored `charts/` directories and `Chart.lock`
files; do not force-add them.

Before completion, review both source and rendered output for:

- Secret values and unsafe defaults.
- Target namespaces, clusters and selectors.
- Public hostnames, gateway listeners and authentication policies.
- RBAC or identity entitlement expansion.
- Persistent-volume, database and object-storage changes.
- Ownership, finalizers, deletion policies and resource renames.
- Compatibility with installed CRDs and controller versions.

After reconciliation, check Argo CD and every downstream controller, then test
the actual user workflow. `Synced`, accepted YAML and ready pods are supporting
signals rather than the complete health model.

## Agent Git and reconciliation workflow

Follow the combined [agent guidance](../AGENTS.md), adapted from
[Backplane agent guidance](https://github.com/K-FOSS/CoRE-Backplane/blob/main/AGENTS.md)
and the [Backplane operating procedure](https://github.com/K-FOSS/CoRE-Backplane/blob/main/docs/OPERATIONS.md#agent-git-and-argo-cd-procedure).
User requests to review only, leave changes uncommitted, use a PR or defer
deployment override the standing commit/push and reconciliation allowance.

1. Inspect the worktree, index, remote, branch and unpublished commits. Identify
   task paths and hunks; preserve unrelated edits and commits. Use an isolated
   worktree based on the intended remote branch when the shared index or outgoing
   history contains unrelated work.
2. Complete the applicable rendering, parser, API and lifecycle checks above.
   Review the task diff and run `git diff --check` scoped to the changed files.
3. Write a Conventional Commit subject: `type(scope): Summary`. Keep the type
   lowercase, preserve scope capitalization and start the summary uppercase.
   Use component scopes such as `AVoIP.Kamailio`, `Social.Matrix` or `Repository`.
   Use commas for multiple scopes only when one cohesive change spans them.
   Add a body when rationale or operational impact needs explanation.
4. Confirm the intended remote and destination branch, fetch it, stage only task
   paths or hunks and review the exact outgoing diff and complete commit range.
   Publish with a normal fast-forward push; follow required PRs and checks.
   Do not force-push, blanket-stage or rewrite another author's history.
5. For requested deployments, reconcile the full published revision through only
   the necessary owning Backplane parents and affected child applications. Check
   active operations, hooks and waves first; resource-selective sync skips hooks.
   Leave pruning disabled unless removal is explicitly part of the reviewed task.
   Argo CD CLI/API refresh and sync requests or an Application `operation` through
   kubectl are normal reconciliation; direct workload mutation is an incident
   action. Follow the Backplane procedure for operation-state and resource-filter
   handling rather than copying a stale operation patch.
6. Follow downstream conditions and test the user-facing workflow. Diagnose a
   failed reconciliation before a scoped, safe retry of the same reviewed commit.
   This allowance does not cover destructive data actions, force/replacement syncs
   or broader incident mutations. Report the commit, affected targets, actual
   validation results and remaining blockers. Documentation-only updates do not
   require cluster reconciliation.

Application data-service changes also follow the shared-service rules in
[agent guidance](../AGENTS.md#shared-application-data-services): use the platform
`User` claim and stable connection Secret, verify implemented Composition behavior,
and coordinate explicit Dragonfly database allocations with the
[Backplane allocation registry](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Storage/Dragonfly/CoRE/README.md).
Removal requires checking external resources and orphan/deletion policies; deleting
a claim does not establish that its data or grants were removed.

AVoIP administration is enabled by the Backplane owner on YVR and YXL, with
SMS running in YVR and selected for YXL rollout, and managed SIP routing
enabled. DNS-only admin aliases use the existing site HTTPS gateway names;
the routes require Authentik. See
[deployment and rollback](../AVoIP/docs/ADMIN.md).
