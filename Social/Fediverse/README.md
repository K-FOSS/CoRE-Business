# CoRE-Business/Social/Fediverse

This chart is the federated-social application stack for CoRE. It currently
deploys [Mastodon](https://joinmastodon.org/) using TheEssem's
[Chuckya fork](https://github.com/TheEssem/chuckya) as a small
Kubernetes instance using the [BJW-S Common library
chart](https://bjw-s-labs.github.io/helm-charts/docs/common-library/) 5.0.1.
It also has disabled [Sharkey](https://joinsharkey.org/) support, based on the
[upstream Sharkey project](https://activitypub.software/TransFem-org/Sharkey),
for a `mylogin.social` instance. Its site-local Dragonfly endpoint and Secret
are intentionally left for the owning ApplicationSet to inject before activation.
Mastodon web, streaming, universal and queue-specific Sidekiq workers, and
database migrations are rendered through Common. The public
[Gateway API](https://gateway-api.sigs.k8s.io/) route sends
`/api/v1/streaming` to Mastodon’s streaming process and all other paths to web.
The web rule targets the Common `web` Service by identifier; that Service sets
`sessionAffinity: 'None'` so new connections can be distributed across ready
web replicas. A route-targeted Envoy Gateway
[BackendTrafficPolicy](https://gateway.envoyproxy.io/docs/tasks/traffic/load-balancing/)
uses round-robin balancing for requests to the HTTPRoute's web and streaming
backend pods. Envoy passively ejects a backend after five consecutive 5xx
responses for 30 seconds, with at most half of a backend's endpoints ejected at
once. Its circuit breaker permits up to 1,024 parallel requests and queues up
to 256 pending requests per backend, with up to 16 concurrent retries. Envoy
retries once, with jittered backoff, only on connection failure, a reset before
request delivery, or an HTTP/2 refused stream. These conditions indicate that
the backend did not process the request, so retries do not replay completed
state changes. HTTP 5xx, timeouts and other post-delivery failures are not
retried. Kubernetes startup, readiness and liveness probes remain specific to
each container, including the separate `/health` and
`/api/v1/streaming/health` endpoints. Mastodon web, streaming and Sidekiq
Deployments require a replica to remain Ready for 30 seconds before Kubernetes
counts it as available for rollout progress. Web and streaming readiness probes
also wait 30 seconds after container start before their first check, delaying
traffic to a new replica until that interval has elapsed and its health check
passes.
Because the route-targeted policy overrides the Gateway-targeted `main-gw`
policy, it also carries that policy's compression, connection buffer, DNS,
HTTP/2, WebSocket upgrade, TCP keepalive, connection idle, maximum connection
duration, and TCP connect timeout settings. The HTTPRoute gives media and
profile-image uploads a longer deadline, keeps 45-second backend and 60-second
request timeouts for ordinary web requests, and disables both route timeouts
for streaming.
Web, Sidekiq and migration workloads use the latest Chuckya nightly image,
pinned to an immutable GHCR manifest digest and source commit
[`82f4403`](https://github.com/TheEssem/chuckya/commit/82f4403ea143730d6396ec78d05de8cc59e1f0fe).
Streaming uses the matching Chuckya `mastodon-streaming` nightly image, also
pinned to its immutable multi-architecture GHCR manifest digest. The Chuckya
image identifies itself as `nightly.2026-12-18`, includes compiled assets, and
runs Node.js `26.15.1`. The
chart runs pre-deployment migrations with
`SKIP_POST_DEPLOYMENT_MIGRATIONS=true` at sync wave `10`, rolls out web,
streaming and all Sidekiq workers at wave `20`, then runs post-deployment
migrations at wave `30`. This matches the 4.7-to-5.0 upgrade path; back up
PostgreSQL before reconciling the new image.

Each top-level service is independently controlled by its `enabled` value:
`mastodon.enabled`, `bluesky.enabled`, `tranquil.enabled` and
`sharkey.enabled`. Disabling a
service removes its workloads, routes, identity claim, auxiliary secrets and
service-specific supporting resources from the rendered chart.

Sharkey is disabled by default and is not currently rendered by the active
ApplicationSet. When enabled, it runs the digest-pinned official Sharkey image
as one replica, uses the current `mylogin.space` `User` claim for its dedicated
PostgreSQL role and database, persists local media files on a retained
ReadWriteOnce Longhorn PVC, and exposes `mylogin.social` through a public
Gateway API HTTPRoute. Its config uses PostgreSQL's SQL-like full-text search
and TLS to connect to Dragonfly. The ApplicationSet must inject the site-local
Dragonfly hostname and password Secret name/key before enabling Sharkey. The
configured Redis database is `155`; allocate and document that number in the
Backplane Dragonfly registry before activation. Sharkey's upstream config has
no object-storage settings, so its media files use the retained PVC.

When `bluesky.enabled` is true, this chart also deploys the official
[Bluesky Personal Data Server](https://github.com/bluesky-social/pds), using
[AT Protocol](https://atproto.com/) defaults. The PDS image is pinned to
release `0.4.7001`. Its Deployment, Service, retained Longhorn PVC and public
HTTPRoute are kept under the separate `bluesky` values subtree. The PDS uses
SQLite and site-local
S3. By default, its JWT and PLC rotation secrets are generated once, pushed to
Vault and pulled back into the runtime Secret; its admin password comes from the
generated `password` in the Bluesky [mylogin.space User XRD](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
connection Secret. Set `bluesky.existingSecret` to retain the legacy complete
Secret override. It does not use Mastodon’s PostgreSQL, Redis, Authentik or
migration configuration; those remain scoped to the Mastodon path.
The optional `bluesky.web` deployment provides a self-hosted Bluesky web client
at `bsky.mylogin.social`, backed by the public Bluesky AppView and the existing
PDS login flow. The web client is configured with Tranquil as its AT Protocol
PDS host, so its OAuth authorization and user session are handled by Tranquil;
the public AppView remains used for app data. Users authenticate against
`tranquil-pds.mylogin.space` while `pds.mylogin.social` is introduced as an
additional Tranquil endpoint. The web client hostname is not itself an AT
Protocol PDS endpoint. It uses a pinned Witchsky source revision with OAuth
metadata generated for `bsky.mylogin.social`. K8GB publishes the Tranquil
route at `bsky-pds.gslb.mylogin.space`; a `DNSEndpoint` aliases
`pds.mylogin.social` to that global name for internal and public DNS. The
`bsky-web` Service is exported through Cilium
ClusterMesh with shared service state and local endpoint affinity. The image is
built by the
repository's [Witchsky Forgejo workflow](../../.forgejo/workflows/witchsky.yaml)
from the upstream [Witchsky fork](https://tangled.org/maelstrom.dev/witchsky.app-fork)
Both the primary and K8GB Witchsky HTTPRoutes carry `mylogin.space/filter: anubis`
to opt in to the shared [Backplane Security Filtering](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Security/Filtering/README.md)
policy. Their `/` path rules send ordinary requests to Witchsky. The shared
`anubis-challenge` HTTPRoute captures `/.within.website` and forwards challenge
requests to Anubis, so that path is not sent to the Witchsky backend.

The optional Elk client is served at `elk.mylogin.social` and is configured as
a single-instance client for `mastodon.mylogin.space`. Elk uses Mastodon OAuth;
Mastodon then applies its existing Authentik OIDC flow, so Elk does not receive
or store a second OIDC client secret. Its `fedi-elk` Service is exported through
Cilium ClusterMesh with local endpoint affinity. K8GB publishes
`fedi-elk.gslb.mylogin.space`; DNS must provide the external CNAME from
`elk.mylogin.social` to that GSLB hostname. Browser CORS remains governed by
the Mastodon API and OAuth endpoints; no wildcard CORS proxy is added here.
Elk is built and published by the upstream [Elk project](https://github.com/elk-zone/elk)
and uses the `v1.0.1` release pinned by GHCR image digest.
and published to the repository registry under the pinned source commit.

When `tranquil.enabled` is true, the [Tranquil PDS](https://tangled.org/tranquil.farm/tranquil-pds)
is deployed at `tranquil-pds.mylogin.space` with its own User, User-managed
PostgreSQL database, username-derived S3 bucket, Vault-backed runtime Secret and
HTTPRoute. During the hostname migration, this remains its configured
`PDS_HOSTNAME`; `pds.mylogin.social` is accepted as an additional route and
user-handle domain. The shared GSLB route targets the same Tranquil Service,
and the `pds.mylogin.social` CNAME points at `bsky-pds.gslb.mylogin.space`.
The internal and public ExternalDNS selectors are carried on the separate
`DNSEndpoint`, while the HTTPRoutes remain private Gateway routes. The User XRD
creates the PostgreSQL database and username bucket from the account username,
which is also used directly in Tranquil’s `DATABASE_URL`.
Tranquil stores repository state in PostgreSQL and blobs in S3, so this
chart does not create an application
PVC for it. It does not share the existing PDS’s SQLite volume or signing
secrets.
Its cache backend is the site-local Dragonfly-compatible Valkey endpoint using
the existing `mastodon-redis` Secret. Because the Tranquil image currently
lacks Redis TLS support, it connects to a pod-local `redis://` socket and the
`socat` sidecar bridges that socket to the Dragonfly TLS endpoint.
Tranquil runs with two replicas because PostgreSQL stores repository state, S3 stores blobs, and
Valkey shares cache/rate-limit state. The experimental local `tranquil-store`
backend remains unused.
Each replica uses a bounded SQLx PostgreSQL pool with 10 maximum connections,
2 minimum idle connections, and a 10-second acquisition timeout by default;
these are configurable under `tranquil.psql`. Tranquil v0.8.0 has one pool for
reads, writes, and migrations and does not expose a separate read-only pool, so
the chart does not configure a PostgreSQL read replica for it.
Tranquil’s native generic OIDC SSO is enabled through Authentik, with the
callback registered at
`https://tranquil-pds.mylogin.space/oauth/sso/callback`; its client credentials
and application-specific issuer URL are generated by the Authentik Crossplane
Workspace and consumed from its connection Secret.
No operator PLC recovery key is configured by default; Tranquil therefore
uses its per-account signing keys. If an operator recovery key is added later,
it must be stored as a public `did:key` and supplied through `PLC_ROTATION_KEY`.
The private Tranquil image is pulled from [ATCR](https://atcr.io/) with a
namespace-local Docker registry Secret reconciled from the `AppPassword`
property at `Social/Fediverse/Bluesky` in `mainvault-core`; the registry
username is the non-secret `kjones.pds.mylogin.space` value.
The image is pinned to the live `v0.8.0` release rather than the mutable
`latest` tag.
Tranquil uses its native `MAIL_*` configuration with `mail.mylogin.space:465`
and implicit TLS, authenticating with the Tranquil User connection Secret.

The BJW-S Common resource maps are generated in `templates/common.yaml`.
`values.yaml` contains site inputs, application tunables and secret references,
while controllers, Services, persistence, routes and monitors remain close to
the templates that consume them. Bluesky is disabled by default, so the current
production ApplicationSet keeps the live deployment Mastodon-only until its
value layer explicitly enables and configures the PDS. PeerTube and Lemmy are
not yet rendered by this chart.

The Mastodon web route uses a 30-second overall request timeout and a 15-second
per-backend timeout, configurable through `mastodon.gateway`. These explicit
Gateway API timeouts bound stalled web requests while allowing the backend
request to expire first. The `/api/v1/streaming` rule keeps both timeouts at
`0s` because streaming connections are intentionally long-lived. Neither the
HTTPRoute nor its BackendTrafficPolicy configures retries. See the Gateway API
[HTTPRoute timeout](https://gateway-api.sigs.k8s.io/reference/api-types/httproute/)
specification.

## Ownership and activation

The active owner is the [Fediverse ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Social/Fediverse.yaml)
in CoRE-Backplane. Its merge generator selects `core-home1-talos-prod` when the
cluster has tenant `core.mylogin.space`, bare-metal infrastructure and region
`yvr`; it renders this repository at `targetRevision: HEAD` with the
`argocd-lovely-plugin`, targets namespace `core-prod`, and preserves resources
when the ApplicationSet is deleted. The ApplicationSet currently supplies the
environment, cluster, datacenter, region, `mastodon.mylogin.space` hostname,
`main-gw`/`https-myloginspace` Gateway attachment, and the PostgreSQL and S3
provider names. `examples/site.yaml` mirrors those production merge values for
local rendering; it contains no credentials.

The PostgreSQL and object-storage prerequisites are owned by the
[storage PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml)
and [storage base ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Base.yaml).
The claim follows the current [mylogin.space User XRD](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml).
Those prerequisites must be healthy before the application can become ready:
the `User` claim creates the `mastodon_production` database and
`mastodon-media` bucket, then writes PostgreSQL/S3 connection material to
namespace-local Secrets.

The chart renders the following application resources in `core-prod`: web,
streaming and Sidekiq Deployments; pre- and post-deployment migration Jobs and
a one-shot VAPID/encryption bootstrap Job; the web and streaming Services;
public `HTTPRoute` resources;
the
`mylogin.space/v1alpha1` `User`; an Authentik Crossplane `Workspace`; External
Secrets, PushSecrets and a Password generator; and the VAPID ServiceAccount,
Role and RoleBinding. The checked-in chart is the complete rendering unit, so
changes to routing, persistence, secrets or identity should be reviewed against
all of these resources rather than against `templates/` in isolation.

## Secrets and identity

No credentials are generated in Helm values. Following the [Backplane Dragonfly
secret pattern](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Storage/Dragonfly/CoRE/templates),
External Secrets uses a `Password` generator and a `CreatedOnce` generator-backed
ExternalSecret to create a one-time bootstrap Secret containing Mastodon
`SECRET_KEY_BASE` and `OTP_SECRET`. PushSecret persists them to the configured
Vault path, and another ExternalSecret recreates the runtime Secret from Vault.
A one-shot
Mastodon bootstrap Job runs the official VAPID generator, writes the valid key
pair to a namespace-local bootstrap Secret, and PushSecret persists that pair
to the same Vault record. External Secrets then recreates the runtime Secret
from Vault. The Vault record uses
`Social/Fediverse/<region>/<datacenter>/<cluster>/Mastodon` by default.
The bootstrap Job addresses the Kubernetes API through
`kubernetes.default.svc.<cluster-domain>` so it resolves with the site's
injected DNS configuration without depending on a search suffix.
The same one-shot bootstrap runs Mastodon’s `db:encryption:init` task and
stores `ACTIVE_RECORD_ENCRYPTION_DETERMINISTIC_KEY`,
`ACTIVE_RECORD_ENCRYPTION_KEY_DERIVATION_SALT`, and
`ACTIVE_RECORD_ENCRYPTION_PRIMARY_KEY` in that Vault record; these values must
never be regenerated for an existing database.

The Dragonfly password is pulled from the site-local path published by the
[CoRE Dragonfly chart](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Storage/Dragonfly/CoRE):
`Storage/DragonFly/CoRE/<region>/<datacenter>/<cluster>/Creds`. No runtime
Secret values belong in Git. Mastodon web, streaming and Sidekiq pods watch the
runtime S3 credentials Secret named by `mastodon.user.s3CredentialsSecretName`
through [Stakater Reloader](https://github.com/stakater/Reloader), so a rotated
S3 credential causes all three processes to restart and receive the new values.

When Bluesky is enabled without `bluesky.existingSecret`, the default Vault path
is `Social/Fediverse/<region>/<datacenter>/<cluster>/Bluesky` and stores
`PDS_JWT_SECRET` plus `PDS_PLC_ROTATION_KEY_K256_PRIVATE_KEY_HEX`. The SMTP URL
must be supplied through `bluesky.emailSmtpUrl` because it is connection
configuration, not safely randomizable data; `existingSecret` can supply it as
`PDS_EMAIL_SMTP_URL` instead. Preserve the Vault record and User connection
Secret together when recovering the PDS.

The `User` claim writes PostgreSQL `username` and `password` to
`mastodon.user.connectionSecretName`; the database name is the explicit
`mastodon.psql.database` value. Its service-account S3 credentials are
written to `mastodon.user.s3CredentialsSecretName` as `AccessKey` and
`SecretAccessKey`. Do not copy those values into Git or logs.
Mastodon derives `SMTP_FROM_ADDRESS` as `<mastodon.user.username>@mail.mylogin.space`.
Its post limit is set to 5,000 characters through the Glitch-soc
`MAX_TOOT_CHARS` setting, which is consumed by the pinned
[status length validator](https://github.com/glitch-soc/mastodon/blob/v5.0.1/app/validators/status_length_validator.rb).
Each account may pin up to 15 posts through `MAX_PINNED_TOOTS`; Mastodon’s
default is five.
The chart sets `MAX_PROFILE_FIELDS` to eight total profile metadata fields,
allowing more external social links than Mastodon's default four-field limit.
It uses Authentik's OIDC `preferred_username` claim as the external
identity key, while email and profile data come from the `email` and `profile`
scopes. It reuses the User claim's LDAP username and password for SMTP
authentication using the shared `mail.server`, `mail.port`, and `mail.tls`
settings (implicit TLS on `mail.mylogin.space:465` by default); the runtime
Secret does not contain separate mail credentials. The same shared settings
are used by both PDS instances.
`PREPARED_STATEMENTS=false` is set because the site PostgreSQL connection may
pass through transaction pooling; Mastodon documents that prepared statements
are incompatible with that mode.

The chart sets Mastodon `DB_POOL` to `mastodon.psql.poolSize` (10 by default)
for each web, streaming and Sidekiq process. Puma runs 2 worker processes with
2 threads each, and Sidekiq runs with 2 threads; these limits are configurable
under `mastodon.concurrency`. This limits application-side
connection fan-out while the site-local `psql-local...` endpoint supplies the
shared transaction-pooling layer. The value must be sized with the number of
replicas and the PostgreSQL/PGPool capacity in the owning
[PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml).

Mastodon 4.2 and newer can route eligible reads to a hot PostgreSQL replica.
Set `mastodon.psql.replica.enabled`, `host`, and `database` in the owning
Backplane merge values only after the storage layer publishes a replica
endpoint. The chart reuses the generated Mastodon database credentials,
disables replica-side database tasks, and keeps prepared statements disabled.
The option is disabled by default because no replica endpoint is currently
declared in this repository. Synapse/MAS have connection pools but no
equivalent application-level read split, and Tranquil currently exposes only a
single PostgreSQL `DATABASE_URL`, so those services remain on their primary
pool endpoint.

The PostgreSQL hostname is automatically formed as
`psql-local.<cluster>.<datacenter>.<region>.mylogin.space`; the Dragonfly
hostname is automatically formed as
`dragonfly.<cluster>.<datacenter>.<region>.mylogin.space`. Both can be explicitly
overridden through `mastodon.psql.host` or `redis.host` when a site topology
requires it.
All Mastodon Redis clients use the TLS-enabled `rediss://` URL, Ruby Redis
driver, and the Secret-backed Dragonfly password; this includes Rails cache,
websocket/streaming, Sidekiq and migrations. Mastodon requires this URL scheme
and driver combination for Redis TLS.

The S3 endpoint and public media hostname are automatically formed as
`s3.<cluster>.<datacenter>.<region>.mylogin.space` and use HTTPS; S3 credentials
remain sourced from the generated service-account Secret. Requests use
path-style bucket URLs (`/bucket/key`) rather than bucket subdomains. Mastodon
4.7.0 inverts `S3_OVERRIDE_PATH_STYLE` when passing this option to the AWS SDK,
so the chart deliberately sets it to `false`.
`S3_PERMISSION` is empty so Mastodon does not send a `public-read` object ACL;
the Backplane-managed bucket policy provides object access without ACL APIs.

The official Mastodon image requires its `/opt/mastodon` working directory to be
writable, so its containers retain a writable root filesystem while running
non-root with dropped capabilities and RuntimeDefault seccomp. Web and Sidekiq
mount the shared `mastodon.uploadTmp` Longhorn PVC at `/tmp`; a root init
container sets standard sticky-directory permissions (`1777`) before each starts.
Streaming and one-shot jobs retain isolated `/tmp` `emptyDir` volumes. The VAPID
bootstrap ServiceAccount is bound to the namespace Secret Role using the name
generated by BJW-S Common.
Argo CD orders platform prerequisites and generators at wave `-10`, runs the
VAPID bootstrap Sync hook at `-5`, publishes and pulls generated Secrets at
waves `0` and `5`, runs pre-deployment database migrations at `10`, and starts
the web, streaming and Sidekiq Deployments at `20`. The post-deployment
migration hook runs at `30` after those workloads become healthy. This ensures
the migration Jobs consume generated runtime Secrets and lets Mastodon 5.0
separate pre- and post-deployment migration phases.
Web, streaming and Sidekiq use `RollingUpdate` with `maxUnavailable: 1` and
`maxSurge: 1`. Web and streaming autoscale from their own container CPU and
memory utilization, with three minimum and five maximum replicas; the
five-replica ceiling matches the current five-node Home1 cluster. Web uses
preferred pod anti-affinity and a `ScheduleAnyway` topology spread constraint,
so the scheduler favors spreading replicas across nodes while allowing three
or more web pods on one node when placement requires it. Streaming retains
preferred pod anti-affinity and a `DoNotSchedule` topology spread constraint,
so the scheduler favors spreading replicas across worker nodes while allowing
multiple streaming replicas on one node when the available topology requires
it. Both use the configured hostname topology key. Their HPAs target 70% CPU
and 75% memory. They can scale up by at most two pods per minute and wait ten
minutes before scaling down, removing at most one pod every five minutes.
These limits are configurable in the controller autoscaling values in
`values.yaml`.

Tranquil autoscaling uses the `tranquil` container's CPU and memory, keeps two
replicas minimum and allows up to four, with the same scale-up and scale-down
behavior. Tranquil's SQLx pool can open up to ten connections per replica, so
four replicas can use up to 40 application connections through the shared
PostgreSQL pooler.

The current resource starting points are 500m CPU/2Gi memory requested and
2 CPU/4Gi limited for web; 100m/128Mi requested and 1 CPU/512Mi limited for
streaming; 100m CPU/1Gi memory requested and 4Gi memory limited for Sidekiq;
and 100m/128Mi requested and 500m/512Mi limited for Tranquil. Tranquil's socat
sidecar requests 10m/32Mi and is limited to 100m/64Mi. Sidekiq stays at three
replicas because CPU and memory do not measure queue backlog; queue-depth
autoscaling needs a queue metric. Its two worker threads and Mastodon's two Puma
workers with two threads each remain appropriate for the currently observed
low CPU usage. The SQLite-backed Bluesky PDS remains one replica and is not
autoscaled.

Mastodon `DB_POOL=10` is a per-process pool. With two Puma workers and five web
pods, web alone can open up to 100 database connections; streaming and Sidekiq
add their own pools. Watch PostgreSQL/PGPool connection use as HPA scales. See
Mastodon's [scaling guidance](https://docs.joinmastodon.org/admin/scaling/).
Web and streaming expose HTTP startup/readiness/liveness checks;
the streaming Service port advertises `appProtocol: kubernetes.io/ws` so the
Envoy Gateway preserves websocket upgrades.
Sidekiq uses a process-existence startup/readiness/liveness check modeled on
Mastodon’s container deployment guidance.

## Monitoring

Monitoring is enabled by default. Mastodon streaming exposes its native
Prometheus endpoint at `/metrics` on port `4000`. Each web and Sidekiq Pod runs
Mastodon's bundled Ruby `prometheus_exporter` in a sidecar on port `9394`; the
app process sends metrics to that pod-local exporter over loopback. These
sidecars use the same digest-pinned Mastodon image as the app. The chart emits
Prometheus Operator `PodMonitor` resources for web, streaming and Sidekiq
through the pinned
[BJW-S Common library chart](https://bjw-s-labs.github.io/helm-charts/docs/common-library/).
The Prometheus Operator must be installed by the platform and its selector must
include these monitors in `core-prod`.

The chart also runs a digest-pinned [Prometheus Community JSON exporter](https://github.com/prometheus-community/json_exporter)
for the configured local account. It calls Mastodon’s public [account lookup
API](https://docs.joinmastodon.org/methods/accounts/#lookup) for
`kjones@mastodon.mylogin.space` and publishes follower, following, status,
locked and bot metrics through a separate `PodMonitor`; `probe_success`
indicates whether the lookup succeeded. The web Service exposes only its
application port, and the account exporter needs no metrics-only Service.
Streaming metrics are scraped through its Pod port `4000`, which remains the
application Service port for WebSocket traffic. No Mastodon access token is used.

Detailed web-request and Sidekiq-job metrics are disabled by default to limit
cardinality; enable `monitoring.webDetailedMetrics` or
`monitoring.sidekiqDetailedMetrics` only after checking scrape volume. Separate
per-Pod exporters allow Puma's default multiple worker processes to send metrics
to one collector without competing to bind the same port. See Mastodon's
[Prometheus configuration](https://github.com/mastodon/documentation/blob/main/content/en/admin/config.md#prometheus)
and the upstream [Ruby Prometheus exporter](https://github.com/discourse/prometheus_exporter).
Mastodon web and Sidekiq also export OpenTelemetry traces to the site-local
`core-collectors-alloy-otlp` Service on OTLP/HTTP port `4318`. They use the
`http/protobuf` protocol, `tracecontext,baggage` propagation, and the same
10-percent parent-based trace sampling configured by the observability stack.
Glitch-soc initializes its [Ruby instrumentation and service names](https://github.com/glitch-soc/mastodon/blob/v5.0.1/config/initializers/opentelemetry.rb)
when `OTEL_EXPORTER_OTLP_ENDPOINT` is present. The endpoint uses the
ApplicationSet-injected cluster domain; central Alloy enriches and forwards
the traces to Tempo. See the Backplane [Collectors ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Observability/Collectors.yaml)
and [Collectors stack](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Observability/Collectors/README.md).
The stack publishes the upstream Grafana [Mastodon Puma Stats dashboard](https://grafana.com/grafana/dashboards/23723-mastodon-puma-stats/)
and [Mastodon Sidekiq Stats dashboard](https://grafana.com/grafana/dashboards/23724-mastodon-sidekiq-stats/)
in a ConfigMap labeled `grafana_dashboard: 'true'`, which the repository
dashboard syncer discovers and imports from Grafana's revision-pinned JSON
endpoints ([Puma revision 1](https://grafana.com/api/dashboards/23723/revisions/1/download),
[Sidekiq revision 1](https://grafana.com/api/dashboards/23724/revisions/1/download)).
The same ConfigMap includes a local `Social / Fediverse` overview with
site-local [Dragonfly](https://www.dragonflydb.io/docs/managing-dragonfly/operator/prometheus-guide)
connection, memory, command, and cache-hit metrics plus Fediverse logs from
[Loki](https://grafana.com/docs/loki/latest/). The [Dragonfly PodMonitor](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Storage/Dragonfly/CoRE/templates/PodMonitor.yaml)
scrapes Dragonfly's native Prometheus endpoint; this installation has no
separate Redis exporter. These Dragonfly panels describe the shared
`dragonfly-core` instance, including other application consumers, rather than
Mastodon's individual logical databases. The dashboard syncer selects the
cluster-local metrics source; Loki panels filter `core-prod` and the
Fediverse workload service names.
These dashboards use Mastodon's bundled Ruby `prometheus_exporter` metric
families. Puma per-controller panels require
`monitoring.webDetailedMetrics: true`; Sidekiq per-job panels require
`monitoring.sidekiqDetailedMetrics: true`. Both options remain disabled by
default because they increase metric cardinality and collection overhead.

The Authentik [Terraform provider](https://registry.terraform.io/providers/goauthentik/authentik/latest/docs)
is reconciled by a Crossplane `tf.upbound.io/v1beta1` `Workspace`. It creates a
confidential OIDC provider, application, `Mastodon Users` group, entitlement and
bindings. The generated client values are consumed from the Workspace
connection Secret. `OMNIAUTH_ONLY` is enabled by default, so membership in the
Authentik access group is the login path; add users to that group deliberately.
The callback is `https://<domain>/auth/auth/openid_connect/callback`.
The chart mounts a small Rails initializer into the web, Sidekiq and migration
containers that sets `OmniAuth.config.full_host` to the configured public
Mastodon URL. This keeps OmniAuth callback URL generation independent of
request `Host` and `X-Forwarded-Host` headers, as recommended by the
[OmniAuth host configuration](https://github.com/omniauth/omniauth/blob/master/lib/omniauth/strategy/hosts.rb).

Mastodon’s public federation and API paths must remain reachable without an
Authentik gateway policy. The application itself enforces OIDC login. If
`oidc.assumeEmailIsVerified` is enabled, only do so when the identity provider
authoritatively verifies email addresses.

## Storage and lifecycle

PostgreSQL is the durable application store and S3 is the durable media store.
The 50Gi [`ReadWriteMany` Longhorn](https://longhorn.io/docs/1.12.1/nodes-and-volumes/volumes/rwx-volumes/) upload PVC is shared by web and Sidekiq
replicas for transient files. It is created in `core-prod` before the wave-20
Deployments using the Home1 `mastodon-upload-rwx` class from the
[storage base ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Base.yaml).
That class sets `migratable: 'false'` for filesystem RWX use and must exist
before the PVC is synced. The PVC does not replace S3 backups. Removing it from the chart
allows Argo CD to prune it; deleting the owning ApplicationSet preserves managed
resources until they are deliberately removed.
Files already in `/tmp` are not copied from the old pod-local volumes during
rollout; in-progress uploads or processing can be interrupted. Longhorn's RWX
share manager adds an NFS dependency, so check the PVC and mount conditions if
web or Sidekiq pods cannot start. Mastodon requires S3-compatible
access to the bucket, and the selected provider must support the configured
signature/path-style behavior and public media reads as described in the
[Mastodon object-storage documentation](https://docs.joinmastodon.org/admin/optional/object-storage/).
The upload PVC holds temporary upload and processing files; delete stale files
when no uploads or jobs use them, since the shared directory survives pod
rollouts. Mastodon accepts image uploads up to 64 MiB and video/audio uploads
up to 600 MiB through the `MAX_IMAGE_SIZE` and `MAX_VIDEO_SIZE` settings; a
media PVC would not replace S3.
The User claim and S3 credential Secret have Argo `Prune=false,Delete=false`
semantics so removing the application does not implicitly delete identity or
data. Deliberately decommission the database, bucket and credentials only after
an explicit backup and retention review.

The reference BlueSky PDS remains a single replica because its SQLite database
is mounted from a ReadWriteOnce Longhorn volume; running concurrent PDS writers
during a rollout would risk database corruption. BlueSky upgrades therefore use
`Recreate`. The pod waits 20
seconds in a `preStop` hook for Service/Gateway endpoint propagation, then the
PDS receives `SIGTERM` and has a 60-second termination grace period to finish
active HTTP/WebSocket work. This provides a graceful handoff between instances
without claiming zero-downtime multi-writer operation. Tranquil uses the same
graceful termination settings, but its PostgreSQL-backed repository state and
S3 blob storage allow the application PVC to be omitted. The reference PDS implements the
signal shutdown path in its [upstream server
code](https://github.com/bluesky-social/atproto/blob/main/packages/pds/src/index.ts),
and Kubernetes documents the [pod termination
lifecycle](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination).

The `mastodon` User also enables the XRD's separate S3 credential-generation
path and writes its result to `mastodon-s3-user-generated`. That Secret is a
diagnostic comparison only; Mastodon continues using the service-account
credentials in `mastodon-s3-user`.

The pre-deployment migration Job must complete before the web, streaming and
Sidekiq workloads update; the post-deployment migration Job runs after those
workloads become healthy. Database migrations can be irreversible across
releases: back up the PostgreSQL database and retain the generated Mastodon
Vault record before upgrades. The bootstrap Job is intentionally idempotent: it
exits when the VAPID bootstrap Secret already exists, preserving VAPID and Active Record
encryption keys. Never delete or regenerate that Secret or its Vault record for
an existing database. Follow Mastodon’s
[backup](https://docs.joinmastodon.org/admin/backups/) and
[upgrade](https://docs.joinmastodon.org/admin/upgrading/) guidance.

For a failed rollout, inspect the migration Job and the generated Secret
conditions before restarting workloads. Restore PostgreSQL and the retained
Vault record together when recovering an instance; restoring the database
without its Mastodon encryption keys can make encrypted application data
unreadable. If the application is deliberately decommissioned, preserve the
`User`, database, bucket and Vault record until backups and retention have been
verified. The ApplicationSets preserve their resources on deletion, and the
chart marks the identity/data resources and generated secrets as retained, so
cleanup is an explicit storage and identity operation rather than an Argo prune
side effect.

## Validation

From this directory:

```sh
helm dependency build .
helm lint . -f examples/site.yaml
helm template mastodon . --namespace core-prod -f examples/site.yaml \
  --api-versions gateway.networking.k8s.io/v1/HTTPRoute >/tmp/mastodon-rendered.yaml
helm template bluesky . --namespace core-prod -f examples/site.yaml \
  --set bluesky.enabled=true --set bluesky.hostname=pds.example.com \
  --set bluesky.s3.crossplaneProvider=s3-yvr-home1-core \
  --set bluesky.s3.terraformProvider=s3-yvr-home1-core \
  --api-versions gateway.networking.k8s.io/v1/HTTPRoute >/tmp/bluesky-rendered.yaml
git diff --check
```

Inspect the complete render for the destination namespace, gateway listener,
Secret references, public route, provider names and absence of literal Secret
data. After Argo CD applies the active ApplicationSet, verify the User claim,
PostgreSQL Role/Database, S3 bucket/service account, Authentik Workspace,
HTTPRoute `Accepted`/`ResolvedRefs`, migration Job, all workload probes and the
web, streaming and Sidekiq Prometheus targets.
Then verify trusted TLS, OIDC login, email confirmation, media upload, and
remote ActivityPub federation from an unrelated account.

The upstream references for this stack are [Mastodon source and releases](https://github.com/mastodon/mastodon),
[Mastodon configuration](https://docs.joinmastodon.org/admin/config/),
[External Secrets Operator generators](https://external-secrets.io/latest/api/generator/password/)
and [PushSecret](https://external-secrets.io/latest/api/pushsecret/),
[Crossplane](https://www.crossplane.io/docs/),
[Crossplane Terraform provider](https://github.com/crossplane-contrib/provider-terraform),
[Authentik](https://goauthentik.io/) and [its OIDC provider documentation](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/).
