# K-FOSS/CoRE-Business Personal/Travel

This directory contains personal travel, flight, routing, adventure planning,
logging, and tracking applications for
[K-FOSS/CoRE-Business](https://github.com/K-FOSS/CoRE-Business).

The active stack is AdventureLog, TREK, and AirTrail, deployed by the
[Personal Travel ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Personal/Travel.yaml)
to `core-home1-talos-prod` in `core-prod` through Lovely. It is a
[BJW-S Common library chart](https://bjw-s-labs.github.io/helm-charts/docs/common-library/).
All five application HTTPRoutes carry `mylogin.space/filter: anubis` to opt in
to the shared [Backplane Security Filtering](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Security/Filtering/README.md)
policy, including the separate TREK API route.
AdventureLog is the [self-hosted travel tracker and trip planner](https://adventurelog.app/)
from [seanmorley15/AdventureLog](https://github.com/seanmorley15/AdventureLog), pinned here
to v0.13.0.

[TREK](https://liketrek.com/) is a self-hosted collaborative trip planner with
maps, itineraries, budgets, packing lists, and real-time collaboration. It is
managed by the same root chart, with `core-personal-travel-trek-data` and
`core-personal-travel-trek-uploads` retained data and uploads PVCs.
TREK OIDC is provisioned through Authentik and receives its generated client
credentials from the `trek-oidc` connection Secret; its callback is
`https://trek.mylogin.space/api/auth/oidc/callback`, matching [TREK's OIDC
guide](https://github.com/liketrek/TREK/wiki/OIDC-SSO).
TREK's `ALLOW_INTERNAL_NETWORK` setting is configurable as the boolean
`trek.allowInternalNetwork` value and defaults to `true`.
Its `ALLOWED_ORIGINS` includes both the public hostname and the in-cluster
Service DNS address generated from the release namespace.
The Authentik provider uses the site's `tls` certificate key pair so TREK receives
an asymmetric (RS256) ID token, as required by TREK 4.3.4.
TREK is pinned to v4.3.4, whose release rebuilds the image with patched Node.js.
Its entrypoint starts as root to fix data ownership, then drops to the image's
`node` user; `CHOWN`, `SETUID`, and `SETGID` are retained only for that
transition.

The AdventureLog frontend, AdventureLog API, TREK UI, and AirTrail routes are protected
fail-closed by Envoy Gateway
[`SecurityPolicy`](https://gateway.envoyproxy.io/docs/tasks/security/ext-auth/)
resources that call the site's Authentik forward-auth outpost
(`aaa-myloginspace-proxy`). The chart creates separate Authentik forward-single
providers for the four public hostnames and grants the route namespace access
to the outpost Service with a Gateway API `ReferenceGrant`. The Crossplane
Terraform Workspace uses the short external name `core-personal-travel-auth`
while retaining its Kubernetes object name for upgrade continuity; this avoids
exceeding Kubernetes' 63-byte state-lock label limit when the site injects a
long release name.

TREK's versioned `/api/v1` route is intentionally separate from the protected
UI route so requests authenticated by a TREK API key reach TREK directly. TREK
still validates the key and its read scopes; only the Authentik browser forward-auth
check is bypassed for that path. The `/mcp` endpoint remains behind Authentik.

The chart runs AdventureLog's split frontend and backend images behind the
`main-gw` Gateway. The frontend is exposed at `adventurelog.mylogin.space` and
the backend/API at `adventurelog-api.mylogin.space`; uploaded media is stored in
a retained Longhorn PVC mounted only by the backend. PostgreSQL is supplied by
the site's shared Backplane database service through a
`mylogin.space/v1alpha1 User` resource, and the chart enables the required
PostGIS extension with Crossplane.
The relevant site services are owned by the Backplane
[Storage ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/Base.yaml)
and [PostgreSQL ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml)
ApplicationSets; the database user contract is defined by the
[Backplane User XRD](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml).
The generated Django secret and first-admin password are retained by External
Secrets; no credential values are committed.

AdventureLog SMTP follows the Tranquil design in the Fediverse stack: it reuses
the AdventureLog User connection Secret (`adventurelog-database`) for the
SMTP username and password. The User resource declares
`adventurelog@mail.mylogin.space` as its email and AdventureLog uses that same
address as its outbound sender with implicit TLS on
`mail.mylogin.space:465`. No mail credential values are committed. AdventureLog
maps this to its documented `EMAIL_*` settings, including `EMAIL_USE_SSL`.

The chart also provisions an independent PostgreSQL identity for AirTrail through a second
`mylogin.space/v1alpha1 User` resource. It publishes the generated
`username/password` connection secret as `airtrail-database`; AirTrail's
`DB_USERNAME`, `DB_DATABASE_NAME`, and `DB_URL` use that generated username
field. AirTrail is pinned to v3.13.0 by digest, exposed at
`airtrail.mylogin.space`, and stores uploads on a retained Longhorn PVC. This
follows [AirTrail's PostgreSQL configuration](https://github.com/JohanOhly/AirTrail/blob/main/.env.example)
and its [production Compose definition](https://github.com/JohanOhly/AirTrail/blob/main/docker/production/compose.yml).
AirTrail native OIDC is provisioned through Authentik using the
[AirTrail OAuth configuration](https://airtrail.johan.ohly.dk/docs/features/oauth): the generated
`airtrail-oidc` connection Secret supplies the client ID, client secret, and discovery URL to the
container, and the strict callback is `https://airtrail.mylogin.space/login`. The Authentik
application is limited to the `Home Users` group. The existing Envoy forward-auth policy remains
in place as the outer route protection.
The AirTrail container starts as root with only the `CHOWN`, `SETGID`, and
`SETUID` capabilities so its v3.13 entrypoint can repair the retained uploads
claim and then drop to UID/GID `1000`. The pod uses filesystem group `1000` so
the resulting non-root process can write uploads; probes use `/`, which is the
serving endpoint exposed by the pinned image.

AdventureLog resource names remain under the existing `adventurelog` prefix.
Other application resources use the `core-personal-travel-` prefix. The TREK
PVC names changed from the earlier `adventurelog-trek-*` names; the old claims
are retained by Kubernetes and require an explicit data migration before their
contents can be used by the renamed claims.

All four application containers disable Kubernetes service-account token
mounting and have CPU and memory requests and limits. The AdventureLog OIDC
setup Job also has bounded resources. TREK and AirTrail use independently
configured limits. The current AirTrail image embeds Node
22.23.3, which predates the October 21 Node.js security release; no later
stable image rebuild with Node 22.23.4 was available during this review.

The first-admin password is generated into the `adventurelog-admin` Secret and
must be retrieved through the cluster's approved secret-access workflow. For
the existing database, the image's first-boot admin creation hook is disabled
so an existing user with the same email is not recreated; the existing account
remains authoritative. Set `adventurelog.adminSecret.bootstrap` to `true` only
when initializing an empty AdventureLog database. User registration is
disabled.

## TODO

- [ ] Replace the current AdventureLog backend runtime with a rootless-capable
  image before treating this deployment as production-ready. The pinned
  upstream image currently runs Supervisor-managed Nginx, memcached, cron, and
  Gunicorn as a bundled root-oriented process set.
- [ ] Investigate moving AdventureLog's cache to the site's Dragonfly cluster.
  The pinned image currently hard-codes Django's cache to local memcached, so
  this requires an upstream configuration change or a maintained derivative
  image.
- [ ] Evaluate flight-tracker alternatives against the deployed AirTrail before
  expanding the stack:
  - [Jetlog](https://github.com/pbogre/jetlog), a self-hosted flight log with
    map/statistics views and import/export support; review its authentication,
    image pinning, and external API behavior before deployment.
  - A small companion service backed by the [OpenSky Network API](https://openskynetwork.github.io/opensky-api/)
    for live aircraft positions. OpenSky is suitable for research and
    non-commercial use, but does not provide commercial schedules or delay
    data.
  - [FlightAware AeroAPI](https://www.flightaware.com/commercial/aeroapi/)
    for richer flight status, ETA, history, and alerts if paid API access is
    justified; [ADS-B Exchange](https://www.adsbexchange.com/data-products/)
    is an alternative for live positional data.
- [ ] Decide whether the requirement is primarily personal flight history,
  flight-status notifications, or a live aircraft map before choosing the
  deployment.
- [ ] Verify the selected project supports the repository's BJW-S, Lovely,
  Backplane PostgreSQL, private Gateway, and Authentik conventions, then add
  its own chart and ApplicationSet rather than coupling it to AdventureLog.
