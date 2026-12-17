# Personal History

This prepared chart deploys [Dawarich](https://dawarich.app/), a self-hosted
location-history application, using the [BJW-S Common library](https://bjw-s-labs.github.io/helm-charts/docs/common-library/).
It runs Dawarich's web and Sidekiq processes, publishes
`dawarich.mylogin.space` through a Gateway API HTTPRoute, accepts direct HTTP
traffic at `http://history.core-prod.svc.cluster.local:3000/`, and retains
imports, exports and application storage on Longhorn RWX PVCs using the chart-managed
`core-history-rwx` StorageClass with two replicas and migration disabled. The web and Sidekiq
containers share these claims so watched imports and generated files remain
available to both processes. The route carries `mylogin.space/filter: anubis`
to opt in to the shared [Backplane Security Filtering](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Security/Filtering/README.md)
policy.

The public route permits Dawarich to be embedded by `https://office.mylogin.space`
through its `Content-Security-Policy` `frame-ancestors` directive. The Office
route allows Dawarich as a frame source alongside the existing SMS integrations.

The app Pod has a dedicated migration init container using Dawarich's official
`web-entrypoint.sh`; it waits for PostgreSQL, runs primary/data migrations and
seeds before the web container starts. Dawarich's web entrypoint remains on the
web container as an idempotent upgrade safeguard, while Sidekiq waits for the
same database to become available.

The chart uses the pinned upstream `freikin/dawarich:1.24.0` multi-platform
image digest. Its upstream
entrypoint starts with only `CHOWN`, `SETGID`, and `SETUID` capabilities to
correct mounted-volume ownership, then re-execs the Rails and Sidekiq processes
as UID/GID 1000. Kubernetes service-account token mounts remain disabled and
all application containers have resource limits. PostgreSQL
is provisioned through the CoRE `User` resource: the composition creates a
username-owned database and the chart uses the generated `username` Secret key
as `DATABASE_NAME`. It uses the automatically derived site-local
`psql-<datacenter>-<region>` providers and does not deploy a database. Dawarich
connects to the matching
`psql-local.<cluster>.<datacenter>.<region>.mylogin.space` endpoint. Redis is the existing site-local
Dragonfly service. The chart reads the Dragonfly password from the Backplane
Vault secret store and constructs a TLS Redis URL; the chart default is logical
database `152`, while the owning ApplicationSet overrides the deployed value
to `153`.
The chart also uses the site PostgreSQL Terraform provider to ensure the
`postgis` extension exists in the Dawarich database before migrations succeed;
the application role is not granted extension-creation privileges.
The owning deployment must ensure the [Dragonfly ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Storage/Dragonfly/CoRE.yaml)
and [PostgreSQL ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Storage/PSQL.yaml)
are active for the selected cluster.

Authentik OAuth2/OIDC is created by a Crossplane Terraform `Workspace` using
the site `authentik` ProviderConfig. The generated client credentials are
written to the Workspace connection Secret and consumed by both Dawarich
containers. The callback is
`https://dawarich.mylogin.space/users/auth/openid_connect/callback`; the
application is configured for OIDC-only login and automatic account creation.
Review the access group and issuer values before activation.

The owning [Personal History ApplicationSet](https://github.com/K-FOSS/CoRE-Backplane/blob/main/Apps/Business/Personal/History.yaml)
deploys `Personal/History` through the Argo CD Lovely renderer to the
production cluster selected by its generator (currently
`core-home1-talos-prod`) in the `core-prod` namespace. It injects the cluster,
datacenter and region identity, attaches the `main-gw` /
`https-myloginspace` listener, derives both PostgreSQL provider names as
`psql-<datacenter>-<region>`, and selects Dragonfly logical database `153`.
The ApplicationSet preserves generated resources on Application deletion;
review that policy before removing the deployment.

Build and render with representative site values:

```sh
helm dependency build Personal/History
helm lint Personal/History \
  --set cluster.name=core-home1-talos-prod \
  --set datacenter=home1 \
  --set region=yvr
helm template core-business-history Personal/History --namespace core-history-prod \
  --set cluster.name=core-home1-talos-prod \
  --set datacenter=home1 \
  --set region=yvr \
  >/tmp/core-business-history.yaml
```

Review the [Dawarich self-hosting guide](https://dawarich.app/docs/self-hosting/introduction/),
[Dawarich 1.24.0 release notes](https://github.com/Freika/dawarich/releases/tag/1.24.0),
[Dawarich environment variables](https://dawarich.app/docs/self-hosting/environment-variables/),
[Dawarich OIDC guide](https://dawarich.app/docs/self-hosting/configuration/oidc-authentication/),
[Dawarich source repository](https://github.com/Freika/dawarich),
[Authentik OAuth2 provider documentation](https://docs.goauthentik.io/add-secure-apps/providers/oauth2/),
[Crossplane Terraform Workspace](https://marketplace.upbound.io/providers/upbound/provider-terraform),
[Kubernetes Gateway API](https://gateway-api.sigs.k8s.io/), and
[External Secrets](https://external-secrets.io/latest/).

After activation, verify the User and Workspace conditions, ExternalSecret
readiness, PostgreSQL migrations, Dragonfly TLS connectivity, OIDC callback,
location import, background processing and restoration of all three PVCs. The
OIDC environment is rendered into all three Dawarich containers: issuer,
redirect URI, provider name and boolean settings are concrete values, while the
client ID and secret use the generated Workspace Secret. Verify the rendered
manifests contain no unexpanded template markers before syncing. Dawarich 1.24.0
backfills missing import speed data and links localized country names during
upgrade; these jobs can be slow on a large history. Review the [1.23.0 upgrade
notes](https://github.com/Freika/dawarich/releases/tag/1.23.0) as well, especially
the changed integration redirect behavior and the removal of `curl`, `git` and
`npm` from the runtime image. Review affected map, Immich and trip data after
the upgrade.
Removing the chart preserves the PVCs, generated runtime secret and database
connection Secret; treat those retained resources as a deliberate migration
and deletion decision.
