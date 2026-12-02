# AVoIP

[AVoIP administration](docs/ADMIN.md) provides group-aware SMS administration,
multiple messaging accounts and a managed SIP provider/DID/caller-ID catalog.
Its Extensions screen controls outbound enablement, verified caller ID, provider,
and egress site; disabled decisions are sent to Homer. The SIP users screen
manages non-secret username-to-extension assignments and registration enablement
in the PostgreSQL catalog. SIP passwords and Digest verifiers stay outside
Admin; the YVR desired registrar uses Secret-backed credential sync, whose
live convergence must be checked separately. Routing activation is independent
of UI enablement. Both
interfaces follow the [shared Material Design 2 specification](docs/UI-DESIGN.md).

The optional authenticated [Bridged calls](docs/BRIDGED-CALLS.md) page lets a
user schedule or place a callback-first call to an authorized extension. It is
disabled by default pending private Event Socket wiring and live teardown
acceptance.

The proposed [CoRE Caller Intelligence & Call Protection](docs/caller-intelligence/README.md)
package documents number/business policies, reputation, lookup budgets, APIs and
a future Kamailio bridge. It adds no running service or telephony configuration.

YXL voice/IVR calls ring and immediately enter the answering IVR
on their authenticated YVR ingress. See the [phone tree](docs/PHONE-TREE.md)
for the scoped timing value and verification procedure.

SIP Core relays SIP INFO DTMF to Asterisk through the validated dialog path;
only an exact trickle ICE media type enters RTPEngine's fragment handler. See
[DTMF routing, regression checks and ACK verification](docs/SIPCORE-DTMF.md)
for the Kamailio MIME parser caveat and live acceptance procedure.

Inbound Flowroute SMS has its own Go HTTP receiver, PostgreSQL-backed message
and MMS image storage, and public callback route. An optional Authentik proxy
inbox filters messages by user and group number attributes. The primary-region
Authentik workspace also manages the `AVoIP Users` and `AVoIP Admins` groups;
assign people to those groups in Authentik. `AVoIP Admins` is an application
access group and does not grant Authentik superuser privileges. The inbox
allows either group. See the
[Flowroute SMS guide](docs/FLOWROUTE-SMS.md) for scaling, data handling,
deployment inputs and verification.
The `AVoIP Admins` desired state declares `voip@snd.fyi`,
`voip@resolvemy.host` and `voip@writemy.codes` as separate values in its
`mailacceptinggeneralid` LDAP attribute for Postfix group alias expansion.
Runtime alias resolution still requires LDAP-backed verification. Its existing
attributes, including shared `sms_numbers`, are retained when these values are
reconciled.
For inbound-call ACKs or remote BYEs rejected after a retransmitted answer,
see the [SIP Core Contact alias repair](docs/SIPCORE-REMOTE-HANGUP.md). Client
registrations and initial calls over TLS or WSS force an owner-flow alias even
when the advertised Contact already matches the private transport source.
The [native TLS dialog runbook](docs/NATIVE-SIP-TLS.md) records the later
public-Contact, owner socket and retransmitted-SDP corrections and their
post-TOPOS/live verification requirements.
The complete Groundwire 7101 registration, call, HA, media, and traffic
matrix investigation is in [Groundwire SIP flows](docs/GROUNDWIRE-SIP-FLOWS.md).
The focused October 23 Groundwire, JsSIP, and correlated carrier evidence is
recorded in [the three-dialog capture report](docs/SIP-CALL-CAPTURES-2026-10-23.md).

The current Home1 SIP Core Gateway contract and its one-hour connection
duration constraint are documented in the
[SIP HA integration baseline](docs/SIP-STATEFUL-HA.md#sip-core-wss-integration-baseline-observed-2026-10-09).
Native SIP clients can also register over TLS through a Gateway `TLSRoute`
selected by the `sipcore.mylogin.space` SNI. The route shares SIP Core's
per-extension Digest accounts. RTPEngine terminates ICE and media encryption
at the public media boundary. The hidden FreeSWITCH-facing leg is conventional
RTP/AVP for browser WSS and native SIP/TLS endpoints; WebRTC flags are applied
only to SDP leaving RTPEngine toward a browser. Home1 retains
`NDLB-allow-crypto-in-avp` only as scoped compatibility on the
Kamailio-facing profile. See the [SIP Core client guide](docs/SIPCORE-HASS.md)
for connection settings and the [TLS runbook](docs/NATIVE-SIP-TLS.md) for
compatibility and live verification limits.
The chart supports a separate `internal-wss` Kamailio instance for the opt-in
three-replica WSS edge. The ordinary `internal` private-SBC remains its own
one-replica Deployment. Home1's active ApplicationSet uses the instance name
`internal-websocket` for its three-replica WSS edge and retains `internal` as
the one-replica private-SBC. See the
[HA rollout guide](docs/SIP-STATEFUL-HA.md#implemented-wss-edge-mode) for the
current topology and connection-owner behavior.

This chart is the site-specific desired state for the AVoIP stack in `core-prod`.
The Forgejo-built [managed Kamailio routing image](image/kamailio-routing/Containerfile)
includes the pinned core-compatible `tcpops`, `auth_radius`, and `misc_radius`
modules. It links the RADIUS modules against Debian's radcli library; their
presence in the image does not enable RADIUS authentication or change the
current PostgreSQL-backed SIP Digest design. See Kamailio's
[`auth_radius`](https://www.kamailio.org/docs/modules/6.1.x/modules/auth_radius.html)
and [`misc_radius`](https://www.kamailio.org/docs/modules/6.1.x/modules/misc_radius.html)
module documentation and Debian's [`radcli` package](https://packages.debian.org/bookworm/amd64/libs/libradcli4).
The [SIP, identity, and RTC architecture plan](docs/SIP-STATEFUL-HA.md) and its
[phased TODO tracker](TODO.md) describe proposed stateful routing, web phone,
directory switchboard, MatrixRTC and native calling work, with evidence gates
and rollback. They do not change the deployed call path.
The active [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
deploys it to the DC1 hub, Home1, and the `dc1-k3s-node1` spoke. DC1 and Home1
enable the telephony workloads; `dc1-k3s-node1` does not enable Asterisk
or FreeSWITCH. Speech recognition and synthesis are provided by the existing
[CoRE AI stack](https://github.com/K-FOSS/CoRE-Business/tree/main/AI), not by
workloads duplicated in this chart. Homer has an Authentik-protected web route
where enabled.

Enabled Asterisk and FreeSWITCH stacks share a retained `ReadWriteMany` sound
library on the existing `avoip-homer-rwx` Longhorn class. The recorder/editor
is available at `/audio-library/` on Homer's hostname behind the existing
Authentik `Home Users` authorization. Each cluster has its own volume. See the
[sound library guide](docs/avoip/sound-library.md) for formats, PBX paths,
retention and verification.

The dedicated WSS edge has an opt-in, exact LF/LF heartbeat compatibility
patch for Home Assistant SIP Core. It is disabled by default; Home1 enables it
on `internal-websocket` using a separately built, digest-pinned Kamailio 6.1.4
image. The TLS/PROXY flow requires a matching `tcpops` module, compiled from
the same patched source as the Kamailio binary, to route in-dialog requests
back over Envoy's accepted connection. The
[Forgejo workflow](../.forgejo/workflows/kamailio-lf-heartbeat.yaml) tests an
amd64 build and publishes an amd64 image on `main`; its successful run
reports the immutable digest. Home1 is running tag
`6.1.4-lf-heartbeat-5264324a63deaa38db2d0bba0d973d8296683899` at digest
`sha256:5eb5f47706f13edd4a9db90b1670c12c2354476d7eff8c08e748876cadec3545`.
See the [SIP Core
compatibility notes](docs/SIPCORE-HASS.md#home-assistant-lf-only-heartbeat-compatibility)
and [test instructions](tests/README.md#home-assistant-lf-only-heartbeat-regression).

The private Kamailio registrar supports a database-only provisioning mode.
The Home1 [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
now selects its PostgreSQL role, database, schema and stable connection Secret
without enabling SIP registration; live provisioning is pending reconciliation. See the
[registrar integration contract](docs/INTERNAL-REGISTRAR.md#database-only-provisioning)
for ordering, access boundaries, and the separate prerequisites for enabling
REGISTER handling.

The chart also supports an opt-in HA cutover with
`asterisk.sipCore.registrarBackend: 'kamailio'`. It requires the same
three-replica `websocketHA` instance for WSS and TLS, a dedicated PostgreSQL
`User` claim and connection Secret, a Vault-backed credential-sync CronJob,
and a FreeSWITCH mTLS peer. That instance authenticates REGISTER and client
INVITEs, stores per-pod Contact Paths, and forwards calls to FreeSWITCH.
FreeSWITCH, AVoIP Admin and Kamailio own endpoint call routing and carrier
policy. They deliver inbound extensions through the `sipcore-registrar`
gateway. The switch omits 7101's Asterisk PJSIP auth/AOR/endpoint. Asterisk
remains in the call path only for voicemail, reached over the private
FreeSWITCH peer.
FreeSWITCH sends this gateway's TLS traffic without SNI. For the HA registrar,
the private `5062` listener binds the pod IP and the startup command writes a
matching TLS profile before Kamailio starts. This makes that port request and
verify the FreeSWITCH client certificate while the separate owner port `5063` retains
its existing server-authenticated behavior. The SIP route then checks the
verified certificate SAN and allowed source, assigns the
`freeswitch-registrar` role, and limits inbound lookup to configured AoRs
such as `7101`; Kamailio's location database and contact Path select the
registered endpoint owner. See [Kamailio's TLS profile documentation](https://www.kamailio.org/docs/modules/6.1.x/modules/tls.html)
for IP and port matching. The registrar has its own
Vault-issued client certificate and FreeSWITCH-specific TLS client profile for
endpoint-initiated BYEs returning to the FreeSWITCH service. This profile
verifies FreeSWITCH with the internal CA. FreeSWITCH's Kamailio-only Sofia
profile includes that same CA in its client certificate trust bundle, so an
endpoint BYE can return over mutual TLS. The registrar certificate is mounted
only in the registrar pods and does not change carrier egress authorization.
Kamailio selects that Vault client profile for the FreeSWITCH registrar
listener on port `5061`; extension-originated application calls to port `5072`
use a separate profile that verifies FreeSWITCH's public certificate with the
system CA bundle. Both profiles require the configured FreeSWITCH destination
and an explicit server ID selected by the trusted routing script.
The Home1 [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
injects the registrar peer and allowed extension in `core-prod`. A scoped
ConfigMap and StatefulSet reconciliation rolls the three owners in sequence;
validate a live inbound call and registration refresh after the rollout.
Kamailio now defaults to core debug level `1` without enabling raw SIP dumps.
For the HA registrar, each StatefulSet pod starts with a distinct Kamailio
`server_id`; registration rows therefore cannot mistake a process-local
WebSocket/TLS connection ID from one replica for a local connection on
another. REGISTER handling rewrites the Contact to its replica owner and
stores that owner's TLS Path before saving the location row. Inbound
FreeSWITCH extension lookups use Kamailio's parallel location branches and
retain each branch's owner Path. The owner pod alone resolves the Contact
alias and writes to its accepted TLS or WebSocket flow. Legacy WebSocket
rows with `.invalid` Contacts and no valid owner Path are dropped as individual
branches until the client registers again; other active branches continue.
After a chart rollout, allow clients to refresh registrations before expecting
all pre-existing contacts to ring.
When the Kamailio registrar is enabled, every new SIP Core client call must
pass Digest authentication and have an active registration for that
authenticated AoR. This applies to internal extension dialing and authorized
PSTN destinations; valid credentials alone do not permit calls from an
unregistered account. Inbound calls from the trusted FreeSWITCH registrar peer
use the separate extension authorization route. If extension ringing is
unanswered and Asterisk voicemail is enabled, FreeSWITCH continues the
configured bridge sequence to voicemail.
The YVR IVR's configured 7101 selection and authenticated YXL-to-YVR 7101
handoff also use this gateway. The current
[YVR ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
selects this backend. Reverting the switch restores Asterisk's
endpoint, but active registrations must re-register because the two registrar
databases do not share Contact state.

When CDR or AVoIP Admin telephony integration is enabled, FreeSWITCH writes
persistent CDR data to PostgreSQL through `mod_pgsql`; the FreeSWITCH service
identity is defined in [FreeSwitchUser.yaml](templates/FreeSwitch/FreeSwitchUser.yaml).
Active channel inventory remains local to each FreeSWITCH replica, and the
Admin API queries every replica and deduplicates channels by UUID. This avoids
making transient channel state depend on a shared database schema while still
using PostgreSQL for durable CDR records. The database is provisioned by the current
[PostgreSQL ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml)
and [SSO User Composition](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserComposition.yaml).
See FreeSWITCH's [core database settings](https://developer.signalwire.com/freeswitch/configuration/core-settings/)
for the supported PostgreSQL backend.

The Kamailio-facing FreeSWITCH Sofia profile separates request-source
authorization (`apply-inbound-acl=kamailio`) from media handling. Endpoint ICE
candidates never reach this profile: the public RTPEngine removes ICE, DTLS
and SDES from the independent internal RTP/AVP leg. This does not change the
SIP source allowlist. See [registered-client call troubleshooting](docs/SIP-CLIENT-CALL-FAILURES.md)
for the observed `INCOMPATIBLE_DESTINATION` failures and live verification.

YXL's and YVR's `internal` and `carrier` Kamailio instances are configured
for a mutual-TLS SIPS transport through the existing Envoy Gateway. YVR's
FreeSWITCH outbound proxy uses the three-replica `internal-ha` service;
the separate `internal-websocket` service remains the client registration and
WebSocket ingress path. The
client identities use each site's existing Vault backed `core-tls-vault`
ClusterIssuer. On YVR `internal-ha`, the outbound peer's private TLS listener
on `5062` binds the pod IP so its strict client-certificate profile is selected
when FreeSWITCH omits SNI. FreeSWITCH's Flowroute profile presents its Vault
certificate and verifies Kamailio on that leg. The separate owner listener on
`5063` retains its existing TLS behavior. The
desired YVR configuration enables Asterisk SIP Core account
`7101` to place full `+1` plus ten digit calls through the managed extension
route. AVoIP Admin supplies that extension's caller ID and eligible provider;
the provider's `caller_ids` policy must authorize it. Optional provider egress
prefixes are applied once by carrier Kamailio on the final upstream hop, while
the internal call path retains the full `+1` plus ten digit destination.
YXL PSTN call origination remains disabled. YXL's direct public SIP
Service remains disabled, so public TCP SIP is disabled there while the
outbound SIPS TLSRoute stays enabled. Inbound DID destinations are managed in
AVoIP Admin, including Audio Endpoints. YXL uses the existing authenticated
carrier inter-site link for that handoff. Admin can select a FreeSWITCH IVR or
another configured destination. See the [outbound runbook](docs/OUTBOUND-PILOT.md)
for the managed FreeSWITCH-to-Kamailio carrier path, dynamic provider selection, trust
boundaries, canonical number format and quotas, and the
[inter-site voice guide](docs/INTERSITE-VOICE.md) for transfer and rollout
verification. The [Flowroute teardown runbook](docs/avoip/runbooks/outbound-flowroute-teardown.md)
covers the internal Kamailio BYE route, replica-safe TOPOS restoration,
render regression and live SIP/media acceptance.
The [SIP route debugging runbook](docs/avoip/runbooks/sip-route-debugging.md)
maps each logged next hop and wire destination to its Service, EndpointSlice and
backing pod, and describes how to verify dialog teardown and replica health.
The [SIP dialog lifecycle guide](docs/SIP-DIALOG-LIFECYCLE.md) documents the
replica-safe quota release, FreeSWITCH-owned teardown, and restored-hop TLS SNI
behavior.
AVoIP Admin's **Limit Profiles** screen configures rate, concurrency and call
duration limits for DID/inbound and extension/outbound routing, with direct,
tenant-default and site-default profiles. Quota counters are currently local
to each telephony site's Dragonfly database; tenant profiles therefore apply
the same ceiling independently at each site. See the [Admin profile behavior
and precedence](docs/ADMIN.md#call-limit-profiles).
The Admin Extensions screen also provides an outbound route preview against
the current authorization catalog, and DID cards can preview inbound provider
eligibility and destination without placing a call. Live provider health and DID
failover targets are not represented in these previews yet. The managed
Asterisk BYE-return diagnostics and preview APIs are documented in
[Admin operations](docs/ADMIN.md).
Confirm the deployed catalog and snapshots before changing an inbound route.

## Deployment ownership

Optional interface profiles for every enabled workload and the named YAML
`functions` array are documented in [NETWORKING.md](docs/NETWORKING.md).
They support Multus/CNI configuration, placement, DNS, and NIC init containers.

The owner is the [AVoIP ApplicationSet in CoRE-Backplane](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml).
Its current desired state uses a merged generator for three production
clusters: `core-dc1-talos-prod`, `core-home1-talos-prod`, and
`dc1-k3s-node1`. It deploys the `AVoIP` path from the
[CoRE-Business source repository](https://slop.writemy.codes/CoRE/CoRE-Business), targets
`core-prod`, and renders through the
[Argo CD Lovely plugin](https://github.com/crumbhole/argocd-lovely-plugin).

The [owning ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
uses `targetRevision: HEAD`, enables `CreateNamespace=true` and
`ServerSideApply=true`, and injects the following Helm merge values:

- `env`, `datacenter`, `region`, and `cluster` identity/type/domain metadata.
- `asterisk.enabled`, `kamailio.instances`, `freeswitch.enabled`,
  `rtpengine.enabled`, and public exposure settings per cluster. RTPEngine is
  independently deployable; media integration is conditional on the relevant
  SIP workloads also being enabled.
- `livekit.enabled` and the per-site LiveKit public media Service provider.
  LiveKit is enabled for Home1/YVR; DC1/YXL and `dc1-k3s-node1` stay
  disabled. LiveKit uses pod networking; its UDP and TCP media ports are
  exposed only through the site media LoadBalancer.
- `hub` metadata for spoke clusters.
- `gateway.name`, `gateway.namespace`, and `gateway.sectionName`.
- `jitsi.domain` and `jitsi.tls.secretName`.

The component selection in the ApplicationSet's Git desired state is:

| Cluster | Role | Asterisk | FreeSWITCH | LiveKit |
| --- | --- | --- | --- | --- |
| `core-dc1-talos-prod` | Hub | Enabled | Enabled | Enabled |
| `core-home1-talos-prod` | Spoke | Enabled | Enabled | Enabled |
| `dc1-k3s-node1` | Spoke | Disabled | Disabled | Disabled |

The chart’s top-level `values.yaml` supplies standalone defaults. The
ApplicationSet's Lovely-injected values select each site's actual components,
hostnames, media addresses, and DIDs. Inspect both layers before changing a
site deployment.

The ordinary `internal` private-SBC remains limited to one replica. The separate
`internal-wss` instance can opt into three StatefulSet replicas with owner Path
routing, while Asterisk retains registration and authentication authority.
Kamailio processes do not share live WebSocket connections or transaction
state. Kubernetes client-IP affinity cannot identify the owner because Envoy
and Asterisk are different clients. See the
[WSS edge rollout guide](docs/SIP-STATEFUL-HA.md#implemented-wss-edge-mode)
before enabling the additional instance. Inbound fan-out uses Asterisk's
per-contact dial list; the HA edge accepts an initial INVITE without a usable
Path Route only when its Contact Request-URI names the exact receiving owner
pod, then resolves the local WebSocket alias. Requests for another owner and
other owner-routed methods still require a valid Path Route.

SIP Core media destinations are managed Audio Endpoints. Asterisk has no audio
playback extensions, callback greetings, endpoint dialing or carrier call
routes; it provides voicemail only. See the
[SIP Core configuration and behavior](docs/SIPCORE-HASS.md).

Routr Connect 2.13.6 is integrated as optional workloads in this chart's
BJW-S common-library render, based on the [upstream Connect chart](https://github.com/fonoster/routr/tree/v2.13.6/ops/charts/connect)
and [Routr documentation](https://routr.io/docs/2.11.5/connect/concepts/). It is
disabled by default; Asterisk remains the active registrar and authentication
authority. Routr uses the shared site PostgreSQL service and Dragonfly logical
databases 155 (Location) and 156 (Registry). Location and Registry require
patched images built from the pinned Routr source to select those databases.
See [Routr pilot notes](docs/ROUTR.md) before enabling it.

The Admin catalog selects each DID destination, including a managed Audio
Endpoint or the configured FreeSWITCH IVR. Managed inbound calls preserve the
post-answer fax detector
when the DID's **Detect fax after answer** switch and the site-wide fax settings
are enabled. Detected faxes enter the existing `fax-receive` path. SpanDSP
color fax negotiation remains enabled through `freeswitch.fax.colour.enabled`. See the
[current inbound call path](docs/PHONE-TREE.md).

The legacy static FreeSWITCH IVR has been removed. AVoIP Admin is the source of
truth for IVR definitions, shared-library greetings, and validated digit routes.
FreeSWITCH obtains the selected IVR and each digit destination through its
authenticated XML-curl runtime lookup; an empty legacy IVR DID destination uses
the site's `main` IVR when present (or the only site IVR). See the
[managed IVR migration](docs/IVR-ADMIN-MANAGED.md).

When an IVR digit selects a registered SIP extension, FreeSWITCH sends the call
to the SIP Core registrar and keeps the registered endpoint ringing for the
configurable `freeswitch.ivr.registeredExtensionRingTimeoutSeconds` window
(30 seconds by default). Only after that bridge times out does the configured
voicemail or inbound-audio fallback run. Audio Endpoint routes resolve through
the managed XML-curl catalog and carry their own playback behavior.

Inter-site voice uses the carrier Service on TLS/5061 and its public TLS
listener, with a site-specific optional-client-certificate TLS profile. The
request is authorized by the configured peer CIDR, verified client certificate
SAN, and exact extension allowlist. The private Service on TLS/5062 remains for
same-site application traffic. See the [inter-site voice guide](docs/INTERSITE-VOICE.md)
for listener, network policy, trust and dialog behavior, including the
2026-10-17 CANCEL and FreeSWITCH dialplan findings. An answered inter-site
call remains to be verified after rollout.

Codec preferences are configurable under the top-level `codecs` values. Opus
is enabled by default on the Asterisk-to-FreeSWITCH peer, SIP Core endpoints,
and the FreeSWITCH-to-Asterisk profile; FreeSWITCH global preferences already
include Opus. These lists are independent for Asterisk's FreeSWITCH peer,
SIP Core endpoints, FreeSWITCH global inbound/outbound negotiation, and the
dedicated FreeSWITCH-to-Asterisk profile. For example, set
`codecs.freeswitch.outbound: ['G722', 'PCMU']` in a Helm values layer to
change the global outbound preference order. A site can provide these keys in
the `LOVELY_HELM_MERGE` values of the owning
[AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml).
Use Asterisk's lowercase codec names and FreeSWITCH's uppercase names. The
fax receive dialplan keeps its separately scoped G.711 selection because fax
modem audio and T.38 negotiation have different requirements.

Administrators can declare each carrier's supported codec set and set its
ordered preference in the AVoIP Admin provider form. A DID can override that
order; the override must be included in every authorized provider's declared
supported set. Choices are OPUS, G722, PCMU and PCMA, and telephone-event
remains enabled for DTMF. Empty provider preferences leave negotiation
unchanged. The versioned
Kamailio snapshot carries the preferences to RTPEngine, which filters only the
managed call offer; the fax receive path and other calls keep their existing
codec policy. See the [Kamailio RTPengine module documentation](https://www.kamailio.org/docs/modules/6.1.x/modules/rtpengine.html)
and [RTPEngine NG protocol documentation](https://github.com/sipwise/rtpengine/blob/master/docs/ng_protocol.md).

## Components and security

Generated application pods disable Kubernetes service-account token mounts by
default; the services communicate through their declared SIP, HTTP, database,
and cache endpoints rather than the Kubernetes API.

The complete current DID flow, SIP messaging path, registration behavior, and
operational caveats are documented in [docs/PHONE-TREE.md](docs/PHONE-TREE.md).
The optional direct-extension voicemail path, including voicemail-only sites
without SIP Core, its shared external PIN secret, changeable PostgreSQL-backed
mailbox PIN, PostgreSQL audio storage, retained legacy audio volume, image
prerequisites, and verification steps are documented in
[docs/VOICEMAIL.md](docs/VOICEMAIL.md).
Inbound external SIP is restricted by the Flowroute signaling CIDRs configured
under `flowroute.signalingCIDRs`; the public DID route does not
accept arbitrary Internet SIP sources.
The [SIP security probes](tests/README.md#authorization-and-outbound-call-probes)
exercise denied sources, registration, unmatched outbound destinations, and
bad private-peer credentials on an isolated deployment. Carrier DID calls use
the source ACL rather than SIP digest authentication.
FreeSWITCH public inbound DID routing is selected by Admin through Kamailio.
Outbound PSTN calls use the FreeSWITCH/AVoIP Admin route into internal
Kamailio; Asterisk does not originate calls. The Admin database maps each
permitted extension to its caller ID and provider route. Carrier Kamailio
rechecks the extension, selected provider, verified caller ID, and limit
profile against the Admin snapshot before admission. The identity header is
removed before the provider hop.
YXL keeps PSTN origination disabled. The optional FreeSWITCH registration to
the regional Flowroute SIP endpoint uses the existing Vault record
`AVoIP/SIP/FlowRoute` (`Username` and `Password`) for its separate inbound
role. The managed DID catalog supports IVR and direct extension destinations
for each number; see the [Admin configuration steps](docs/ADMIN.md#configure-the-current-inbound-numbers-in-admin).
YXL uses the US-East-VA PoP and YVR uses US-West-OR. The carrier path and
RTPEngine handle signaling and media. The Flowroute gateway profile remains
transport configuration for provider routes selected by the dynamic Admin
catalog. Flowroute SIP-REG registration is disabled for the active-active
FreeSWITCH deployment to avoid duplicate carrier contacts; inbound delivery
that depends on that registration is unavailable until singleton registration
ownership is implemented. The `sip.siteHost` advertised identity
is used in the public TLS route and provider-facing Record-Route. Voice numbers
stay in full `+1` plus ten digit form from FreeSWITCH through carrier Kamailio;
no number rewriting, provider prefix, or destination allow/block list is
applied.

The Extensions editor authorizes verified caller IDs and upstream providers
in preference order. The first eligible provider is selected; live health-based
failover is not implemented. Route preview reports the policy revision,
selected provider and effective codec order. It does not apply per-destination
lists or number rewriting. The optional assigned Authentik user is Admin
metadata and does not change an extension's SIP credential. Managed Asterisk
outbound dialogs pin their return route to the private SIP Core listener. See
the [managed BYE return runbook](docs/avoip/runbooks/asterisk-managed-bye-return.md).
YVR also provisions the `twilio-west` FreeSWITCH gateway for
[Twilio Elastic SIP Trunking](https://www.twilio.com/docs/sip-trunking) using
IP ACL authentication and no registration. The Admin provider and extension
assignment determine whether a call uses it; see the
[upstream configuration](docs/ADMIN.md).
The ApplicationSet enables two FreeSWITCH replicas at both sites and disables
the direct SIP Service. The configured Asterisk SIP Core caller remains YVR extension `7101`; YXL has no SIP Core caller configured. This provides
new-call availability after a pod failure;
an active FreeSWITCH call is not replicated to another pod. The existing fax
spool claim remains retained; the HA workload uses a separate RWX claim, and
the old fax data is not copied automatically.
For carrier dialogs, Kamailio routes established requests to the FreeSWITCH
pod IP and Flowroute Sofia TLS port (5081) restored from the TOPOS record. The
Flowroute profile advertises that pod-local listener; port 5061 belongs to the
separate Kamailio-facing FreeSWITCH profile. New calls still use the shared
Service; using that round-robin Service for an established dialog can send its
BYE to a replica that does not own the call. TOPOS hides the pod address from
Flowroute.
The legacy FreeSWITCH SMS module configuration still follows
`freeswitch.sms.enabled`, but the deployed image contains `mod_sms` and lacks
`mod_sms_flowroute.so`; it does not provide a working Flowroute SMS service.
The standalone `flowrouteSMS` receiver described in the
[SMS guide](docs/FLOWROUTE-SMS.md) is independent of this legacy FreeSWITCH
configuration and is disabled until its callback inputs are provisioned.

The Asterisk and FreeSWITCH Deployments and Services are rendered through the
pinned [BJW-S common library chart](https://bjw-s-labs.github.io/helm-charts/docs/common-library/)
`5.0.1`, following the workload pattern used by the repository's AI stack.
The chart keeps the existing AVoIP resource names and selectors so the
migration does not create a second telephony stack. ConfigMaps, External
Secrets, SSO `User` claims, Cilium egress policy, and Gateway API routes remain
local templates because they are application-specific or operator-specific
resources not provided by the common chart.

Both voice controllers use surge-first `RollingUpdate` settings with one extra
pod allowed and zero unavailable replicas. Asterisk uses its local CLI uptime
check for startup, readiness, and liveness; FreeSWITCH uses a non-network
process/configuration check because its event socket is not enabled. Each
controller must pass startup and readiness before the old replica is removed.
Asterisk uses `asterisk.timeZone` (Home1/YVR: `America/Vancouver`) for local
time. A startup init container copies that zoneinfo file from the pinned
Asterisk image to an ephemeral volume mounted read-only at `/etc/localtime`;
this is the timezone file Asterisk 20 loads for its local-time functions
([upstream implementation](https://github.com/asterisk/asterisk/blob/20/main/stdtime/localtime.c)).
The container also receives the matching `TZ` value for its utilities. Set
`asterisk.timeZone` in the site values layer when deploying Asterisk in another
timezone.

Component behavior is controlled by chart values and the ApplicationSet merge:

| Component | Current role | More detail |
| --- | --- | --- |
| Asterisk | Voicemail service and CDRs in site-local PostgreSQL. FreeSWITCH reaches its voicemail applications through a private SIP peer. | [Voicemail](docs/VOICEMAIL.md), [call path](docs/PHONE-TREE.md), [internal TLS check](#internal-asterisk-sip-identity) |
| Kamailio | Public carrier SIP border and private TLS relay with TOPOS. | [Values](docs/KAMAILIO-VALUES.md), [SIP identity](docs/SIP-IDENTITY.md) |
| FreeSWITCH | Private call control, voice DID, fax `rxfax`, and Secret-backed configuration. | [Call path](docs/PHONE-TREE.md), [fax verification](docs/SIP-IDENTITY.md) |
| RTPEngine | Public media anchor with private NG control and Valkey recovery state. | [RTPEngine HA](docs/avoip/rtpengine-ha.md) |
| Homer 11 | Internal HEP capture and Authentik-protected UI where enabled; the same hostname also serves the shared Asterisk/FreeSWITCH prompt editor. | [Homer](docs/HOMER.md), [call recordings](docs/HOMER-AUDIO.md), [shared sound library](docs/avoip/sound-library.md) |
| LiveKit | Independent WebRTC signaling and media stack on Home1/YVR. | [LiveKit deployment](docs/LIVEKIT.md) |
| Speech | External dependency from the AI stack; no local Vosk or Mycroft workload. | [Speech architecture](#speech-architecture-and-todos) |
| Jitsi Meet | Pinned dependency, disabled by default. | [Upstream chart](https://github.com/jitsi-contrib/jitsi-helm) |

The Asterisk and FreeSWITCH `User` claims set `spec.name`, `spec.groups`,
`spec.serviceAccount`, and `spec.writeConnectionSecretToRef`. Review the
[User XRD](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserResourceDef.yaml)
and [Composition](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/templates/User/UserComposition.yaml)
together before changing identity or database behavior; this chart also uses
the supported PostgreSQL claim fields.

The application `User` claims remain responsible for their existing
application identity and database connection needs. FreeSWITCH SIP peer Digest
credentials use a separate random External Secrets generated password, mounted
as a Secret to Asterisk and FreeSWITCH; it is not sourced from a User resource,
ConfigMap, or Helm value. FreeSWITCH keeps Flowroute inbound traffic on its
separate source-ACL-protected external profile, so carrier ingress does not
bypass application authentication. See [PHONE-TREE.md](docs/PHONE-TREE.md)
for the call paths and verification checks. The LDAP-backed FreeSWITCH
directory is temporarily disabled by default with `freeswitch.ldap.enabled`;
dynamic directory users are unavailable until it is re-enabled after the
authentication lookup failure is resolved.

The Asterisk `freeswitch` endpoint is identified by its SIP username and
authenticates inbound requests with SIP Digest. An External Secrets Password
generator creates a random peer password in an immutable, retained Secret
referenced by both Asterisk and FreeSWITCH; no internal pod IP or cluster CIDR
is used as identity. Asterisk only authenticates FreeSWITCH's incoming private
voicemail handoff. Raw SIP packet traces are suppressed on that peer path so Digest
Authorization headers are not written to logs. See
[SIPCORE-HASS.md](docs/SIPCORE-HASS.md) for endpoint identification and the
WebSocket transport boundary.

## SIP signaling and media

The deployed FreeSWITCH image comes from the site-local
[Core-Docker image definition](https://forge.core-dc1-talos-prod.dc1.yxl.writemy.codes/CoRE/Core-Docker/src/branch/main/Images/FreeSwitch)
and is pinned to an immutable Forgejo build tag. The carrier border uses the
[Kamailio SIP server](https://www.kamailio.org/) from its
[official container images](https://github.com/kamailio/kamailio-docker).
The active [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
sets the site identity, carrier transport exposure, and media address.

Public TLS/5061 passes through Envoy Gateway to Kamailio's native TLS socket;
Envoy adds PROXY protocol v2 so Kamailio can enforce the Flowroute source ACL.
Home1 also exposes direct UDP/5060 through kube-vip. DC1 exposes direct
UDP/5060 and TCP/5060 through PureLB. The direct Service preserves the source
address with `externalTrafficPolicy: Local`. Kamailio's private listener is
TLS/5062; it sends accepted calls to FreeSWITCH over TLS/5061 and uses TOPOS
state in Dragonfly database `51`. Its carrier-facing Contact and route set retain
the original public transport; the private backend address is hidden.
The local HAProxy TLS bridge runs as a native sidecar init container, so
Kubernetes waits for its readiness probe before starting Kamailio's TOPOS
clients.
A 2xx ACK follows the restored dialog route, including when it reaches a
different Kamailio replica. This routing still needs live verification.

The public TLS gateway depends on the
[Ingress ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Network/Ingress.yaml).
Its SIPS fallback supports clients without SNI. New outbound carrier requests
use the site's VyOS NAT egress. See [SIP identity and call verification](docs/SIP-IDENTITY.md)
for the exact Contact, Record-Route, ACK, TLS, Gateway, and egress behavior.
The [Kamailio values reference](docs/KAMAILIO-VALUES.md) explains listener,
Service, TOPOS, and logging options. The
[boundary architecture](docs/avoip/architecture.md) separates current
site-local dialogs from proposed cross-site failover.

The [Sipwise RTPEngine](https://github.com/sipwise/rtpengine) anchors public
RTP independently of SIP signaling. Kamailio sends NG control over the private
UDP control Service; its explicit timeout/retry, short disable interval, and
periodic redetection settings recover the node after transient control errors.
Its media inactivity, muted-stream, unanswered-offer, and total-call timers are
explicitly set to 120, 3600, 120, and 300 seconds respectively, limiting each
call to five minutes in RTPEngine.
UDP remains Kamailio's primary RTPEngine control path, while the chart also
exposes a private secondary RTPEngine WebSocket control listener on TCP/22223
for validation and controlled migration. Kamailio's WebSocket control client
uses the built `lwsc` module and `rtpengine.so` when the WebSocket transport is
selected. Its
[RTPEngine configuration](https://github.com/sipwise/rtpengine/blob/master/docs/rtpengine.md)
uses the site-specific media address and UDP range supplied by the owning
ApplicationSet. Kamailio fails closed if RTPEngine cannot handle a media-bearing
request or SDP reply; it does not expose private FreeSWITCH SDP as a fallback.
The public media LoadBalancer exposes the configured UDP range and uses the
site's provider settings under
`serviceOptions`. FreeSWITCH's own public RTP Service is omitted when both
Kamailio and RTPEngine are enabled. The chart's one-shard Valkey store and
primary-aware HAProxy endpoint support RTPEngine state recovery, but live
switchover and existing-call media continuity remain unverified. See
[RTPEngine HA and recovery](docs/avoip/rtpengine-ha.md) and the
[reply regression scenarios](tests/README.md).

The opt-in [K8GB](https://www.k8gb.io/) mode uses a global TLSRoute for
`sip.resolvemy.host` to select a site for new calls. It is disabled until
Backplane's public DNS delegation and authoritative provider path are ready.
Established dialogs keep the accepting site's Contact and route set; UDP/TCP
signaling continues through the site's direct Service.

FreeSWITCH requests PostgreSQL credentials through its `User` claim. The current
[CoRE-Backplane PostgreSQL ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Storage/PSQL.yaml)
provisions the service-account role and database; the chart uses the generated
Secret's username and password through
[mod_cdr_pg_csv](https://developer.signalwire.com/freeswitch/module-reference/event-handlers/mod_cdr_pg_csv/)
for call-detail records. The PostgreSQL client init container creates the CDR
table before FreeSWITCH starts. FreeSWITCH runs in the foreground with
`-nf -nc`; its console logger stays at INFO and operational logs go to
stdout through `mod_logfile` for Loki. The AVoIP Admin debug control raises the
core threshold on connected replicas without enabling console debug or SIP
packet tracing. `-nc` and `-nf` remain part of the FreeSWITCH startup command.
See the [FreeSWITCH logging reference](https://developer.signalwire.com/freeswitch/configuration/core-settings/).

The User claim derives the site-local Terraform and Crossplane SQL provider
names as `psql-<datacenter>-<region>`, and FreeSWITCH connects to
`psql-local.<cluster>.<datacenter>.<region>.mylogin.space`. The init container is
limited to application-table creation because the pinned SQL provider manages
PostgreSQL roles, databases, and schemas, not tables.

When the AVoIP Admin telephony viewer is enabled, its CDR reader uses the
existing Asterisk and FreeSWITCH `User` connection Secrets (`psqlURI`) by
default, provided each PBX's CDR writer is enabled. This only adds read-side
references to the Admin Deployment; it does not change either PBX's CDR
configuration, credentials, or writes. Admin marks its PostgreSQL sessions
read-only and queries at most 50 recent rows from each existing `cdr` table.
The Asterisk and FreeSWITCH CDR writers, optional Asterisk voicemail ODBC
connection, Kamailio registrar and schema migration, Admin PostgreSQL clients,
and Flowroute SMS clients allow up to 60 seconds to establish connections.
Set `avoipAdmin.telephony.asterisk.cdrConnectionSecret` or
`avoipAdmin.telephony.freeswitch.cdrConnectionSecret` to override either
reference with a database-enforced read-only connection. The PBX roles retain
their existing database grants, so use those overrides when credential-level
read-only access is required.

When `flowrouteSMS.enabled` is true, the chart creates a
`User.mylogin.space/v1alpha1` claim named `core-voice-<cluster>-<region>` with
`spec.name: CoRE-Voice` and no fixed username. The current Backplane User
Composition generates that service identity and provisions it through the
global PostgreSQL providers `psql` and `psql-main`; its connection Secret is
used by the standalone SMS persistence service. The same claim is retained
while the legacy `freeswitch.sms.enabled` path remains active.
The YXL overlay uses its existing site-specific claim and publishes the local
PGPool hostname through `flowrouteSMS.databaseHost`; this changes only the
connection URI, not the global PostgreSQL provider or database identity.

The [Flowroute SMS messaging stack](docs/FLOWROUTE-SMS.md) runs separate
web, API, and webhook Deployments and Services in `core-prod` on YVR. The
YXL ApplicationSet overlay now selects a second, separately named stack;
its live reconciliation and database readiness still need verification. The
web route serves the responsive conversation UI, the API
checks Authentik number entitlements for reads and sends, and YVR's public
`/flowroute/` route remains callback-token protected. The YVR API receives Flowroute
send keys from an ExternalSecret backed by the existing SMS Vault record.
The database startup connection and ping timeout is configurable through
`flowrouteSMS.databaseConnectTimeoutSeconds` and defaults to 60 seconds.
The current worktree adds a site-local standby read pool for inbox messages,
with writes continuing through the site's PGPool connection. It also adds
GraphQL/GORM message reads and incremental browser caching; the Admin browser
sends one catalog record per GraphQL mutation. Repository functions now handle
the owned service's routine database access. The pinned SMS image digests
predate this source change, and other browser screens still use their existing
HTTP paths. See the [SMS operations guide](docs/FLOWROUTE-SMS.md#validation-and-rollout)
for the build and rollout boundary.
Twilio provider accounts can also send MMS from the inbox using uploaded image
files. Files are stored in the site-local S3 bucket and exposed to Twilio only
through short-lived signed media-proxy URLs. Signed inbound Twilio MMS
callbacks download and store image attachments in the same S3 bucket under the
same size cap as the Flowroute inbox; video and other non-image media are
rejected. The chat UI renders images inline, opens them in an accessible dialog,
and provides Download under the attachment three-dot menu.
See the [SMS provider and MMS guide](docs/FLOWROUTE-SMS.md#groups-administrative-access-and-providers)
for provider limits and the current inbound MMS support boundary.
The web response allows framing only by `https://office.mylogin.space` and
itself; configure `flowrouteSMS.inbox.frameAncestor` for another trusted
Nextcloud origin. The [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
injects the YVR site values.

FreeSWITCH SIP debug and tracing are controlled at runtime from the Admin
Telephony tab through the authenticated Event Socket. The control is applied to
each resolved FreeSWITCH replica and should be disabled after a controlled
capture because SIP tracing can expose credentials and SDP. There is no
Helm-managed FreeSWITCH SIP debug setting.

Failed inbound Asterisk handoffs in FreeSWITCH answer the caller, play
the existing GG asset, and hang up normally by default; see the
[inbound failure policy](docs/PHONE-TREE.md#configured-did).

Each Kamailio-enabled cluster can deploy the internal [Homer 11 SIP monitoring](docs/HOMER.md)
stack. Kamailio forwards HEPv3 signaling directly to the Homer 11 ingest
listener, while RTPEngine forwards RTCP/NG diagnostics. The Homer UI is
protected by Authentik OIDC and Gateway Forward Auth; its HEP ports are not
publicly exposed.

Cross-dialog call linking preserves each SIP Call-ID and uses the originating
SIP Core dialog Call-ID as the shared Homer HEP correlation ID. Homer 11's
seeded `1_call` correlation script still requires one-time activation in
Settings → Scripts; see [Homer correlation](docs/HOMER.md#capture-and-access).

Kamailio's default SIP listeners and RTPEngine's control listeners bind to each
pod's Downward API address so locally emitted HEP traces identify the source pod.
Received SIP traces retain their peer addresses; see [Homer capture verification](docs/HOMER.md#verification).

Answered calls can be recorded by FreeSWITCH and played in a Homer dashboard
Iframe panel; see [Homer call audio playback](docs/HOMER-AUDIO.md) for access,
retention, and verification.

Homer uses a dedicated two-replica Longhorn RWX claim on the hub and Home1
clusters; the old RWO claims are retained without copying their traces. See
[Homer storage](docs/HOMER-STORAGE.md) for rollout and recovery details.

The mirrored `gateway` and `jitsi` values document the current merge contract.
The existing SIP routes still use their dedicated SIP Gateway sections, and
the chart’s Jitsi dependency still receives its detailed settings under
`jitsi-meet`; neither path should be assumed to consume the generic merge
metadata until its templates are changed.

## Named Kamailio instances

The [Kamailio values reference](docs/KAMAILIO-VALUES.md) lists every supported
option, default, role constraint, and site override. The active
[AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
provides a complete `kamailio.instances` array at each site. The three
sites retain the named `carrier` instance with three replicas. This is the
current public SIP service and provides same-site Kamailio pod redundancy;
Home1's carrier Deployment currently reports three desired and three ready
replicas. Public SIP traffic attaches to this carrier instance. YVR also
enables one `internal` instance with the `private-sbc` role. YXL's desired
values now add the same private role for the Vault-backed mTLS transport; its
certificate rollout is pending reconciliation. The internal instance
handles private application signaling such as Asterisk/SIP Core and is
separate from public carrier SIP.
An instance receives `defaults`, then its role defaults, then its own
overrides. Site Helm values replace the entire instances array.

Three carrier replicas provide same-site availability for new SIP requests
when a pod fails. They do not move an active WebSocket/TLS connection or
in-flight transaction to another pod, and they do not establish cross-site
active-call failover. See [SIP availability options](docs/SIP-HA-OPTIONS.md)
for the tested and unverified failure boundaries.

The `carrier-sbc` role preserves the existing public SIP border and private
TLS backend. An opt-in `private-sbc` instance now has its own TLS/5062 Service,
Deployment, certificate, TOPOS Secret, Cilium policy, and routing script. It
requires a verified client certificate and an explicitly listed peer address
and certificate DNS SAN. Exact extension rules select probed dispatcher
destinations; unmatched requests and, by default, `REGISTER` fail closed. It does not load
RTPEngine or forward to Flowroute. Unlike the carrier role, direct private
connections do not require an Envoy PROXY header. The ordinary `internal`
private-SBC remains one replica; SIP Core HA uses the distinct `internal-wss`
instance and Path-based ownership described in the [Kamailio values](docs/KAMAILIO-VALUES.md).

The [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
now enables one `private-sbc` instance in YVR beside the existing carrier
instance; the operator reports that the first pieces are live. Its rollout and
SIP behavior have not yet been independently verified here. The carrier's
existing private listener still uses its current CIDR guard for dialog
traffic; new calls from that listener receive 403. The existing Home Assistant
SIP Core route uses `internal`; HA adds a separate `internal-wss` instance for
staged route and Asterisk Path cutover. An
[outbound service-peer route](docs/OUTBOUND-PILOT.md) uses Vault mTLS
over the existing SIPS Gateway path and site SNI between internal and carrier
Kamailio. It reuses the current Flowroute trunk and adds no Gateway route,
SNI, or Service. YVR enables account `7101` for full `+1` plus ten digit calls with
the configured Asterisk DID as caller ID, carrier-owned RTPEngine media
anchoring, and shared rate/concurrency quotas. YXL call origination remains disabled. No live carrier
call has been made. The chart does not
enable the Kamailio registrar pilot or an OIDC webphone; its current SIP Core
path uses Asterisk's PJSIP registrar
and the existing Envoy WSS route.

The [internal registrar integration contract](docs/INTERNAL-REGISTRAR.md)
records an opt-in private registrar implementation: a dedicated PostgreSQL
`User` claim and migration Job, Digest-checked REGISTER and initial INVITE,
and exact pilot AoR policy. The database filters expired/disabled verifiers
and purges contacts on revocation or HA1 rotation. It has passed render,
isolated database and Kamailio syntax checks, not live registration.
Credential issuance and Authentik-driven revocation, NAT/WSS connection
ownership, and the browser phone are still pending. The registrar remains
disabled in the YVR configuration. Enabling the private SBC does not enable
registration, create SIP subscribers, or prove that its database claim has
been provisioned.

The chart also includes a disabled-by-default SIP Core WebRTC path for the
[SIP Core Home Assistant integration](https://github.com/TECH7Fox/sipcore-hass-integration).
The currently running Home Assistant integration version is **v5.1.2**
(operator-confirmed on 2026-10-18).
It provisions static PJSIP extensions from External Secrets, serves WSS through
Envoy to a separate named Kamailio WSS instance, and allows only exact
configured internal destinations. Carrier and FreeSWITCH fax signaling stays
on the separate carrier instance. The WSS instance relays signaling to
Asterisk over TLS and controls the existing RTPEngine for the Home Assistant
media leg, separately from the ordinary `internal` private-SBC instance. The
YVR currently runs three `internal-websocket` replicas behind its WSS Service
while retaining the one-replica `internal` return instance. Home Assistant has
confirmed that the extension rings and plays audio, and that its registration
and WSS connection now remain live over time. The Gateway still imposes a
3600-second maximum connection duration. Inspect the owning ApplicationSet
before changing its rollout values. See
[SIPCORE-HASS.md](docs/SIPCORE-HASS.md) and the
[three-replica WSS edge guide](docs/SIP-STATEFUL-HA.md#implemented-wss-edge-mode).

The HA mode keeps Asterisk as registrar and Digest authority. SIP Path targets
the exact StatefulSet replica with the registered WebSocket, and a separate
headless owner Service provides private TLS addressing. The WSS Service selects
only the edge instance on port 8088; YVR's live HTTPRoute targets that Service.
When ingress and legacy return instances differ, Asterisk must route by each
contact's stored Path and must not retain the shared legacy proxy for OPTIONS.
If an owner no longer has the contact's WebSocket, Kamailio returns `430 Flow
Failed`; Asterisk treats non-2xx OPTIONS results as unavailable and prioritizes
unavailable contacts when replacing registrations at the configured contact
limit. A disconnected contact otherwise remains until expiry or replacement.
This is signaling availability only: an unexpected owner loss interrupts that
connection's dialogs and media until Home Assistant reconnects and registers.
The CoRE-Backplane Gateway policy still imposes a one-hour maximum connection
duration and needs a separate future policy change for longer sessions.
Current YVR route idle/duration policies do not explain a reported 30-second
disconnect; SIP Core flow and WebSocket-close markers help correlate the next
disconnect without logging SIP bodies or Digest credentials.

The AVoIP test suite is currently disabled pending the repository owner's
manual rewrite; see [test notes](tests/README.md). Do not run the existing
scripts as verification. Review the rendered carrier selector,
public Contact, source ACL, and private target before scoped Argo CD
reconciliation. For live acceptance, correlate one Call-ID across both Kamailio legs and FreeSWITCH:
require the 2xx ACK at FreeSWITCH, a call lasting beyond 60 seconds, and
BYE/200 completion. Check fax completion separately. Roll back both the chart
and owning ApplicationSet values if a site instance change must be reverted.

## LiveKit Server

The active [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
enables LiveKit for Home1/YVR. It has its own HTTPS signaling route and
public UDP/TCP media Service; it does not share Kamailio or RTPEngine media.
The rendered configuration uses site-local TLS Dragonfly, Secret-backed API
keys, and a separate public address. External media reachability still needs
verification after reconciliation. See [LiveKit deployment, prerequisites,
verification, and recovery](docs/LIVEKIT.md).

## Asterisk WebRTC media relay candidates

The [Asterisk RTP/ICE configuration](https://docs.asterisk.org/Configuration/Miscellaneous/Interactive-Connectivity-Establishment-ICE-in-Asterisk/)
loads `res_rtp_asterisk.so` and uses configurable
`asterisk.rtp.stunAddress` (default `nat.mylogin.space:3478`) for STUN address
discovery independently of TURN. The Asterisk image build verifies that RTP
module is present, and `modules.conf` requires it at startup. Optional TURN
relay candidates use the existing [CoTURN](https://github.com/coturn/coturn)
service. Its
[REST shared secret](https://github.com/coturn/coturn/blob/master/README.turnserver)
is mounted directly from the existing `matrix-turn-auth` Secret created by
Social/Matrix. Asterisk derives a time-limited TURN username/password at
startup and stores the generated include only in its runtime `/tmp`; no
credential is rendered into a ConfigMap or Helm values. The Asterisk runtime
image includes the OpenSSL CLI needed for HMAC derivation. The chart pins the
newly built image digest and enables TURN for sites where Asterisk SIP Core is
enabled; verify the Matrix-managed Secret is Ready before rollout. The
credential lifetime is configurable up to one year, so restart Asterisk
before the expiry.

Asterisk's `stunaddr` is a single server setting, not a multi-server list. The
operator confirms that both `nat-home1.mylogin.space` and `nat.mylogin.space`
work as STUN endpoints. The chart selects the site-local endpoint by region:
Home1/YVR uses `nat-home1.mylogin.space:3478`, while DC1/YXL uses
`nat.mylogin.space:3478`. Home1/YVR CoTURN is enabled; see the [site and TURN
notes](docs/SIP-STATEFUL-HA.md#existing-turn-dependency-and-consumer-integration).

This provides server-reflexive ICE candidates for Asterisk's media socket;
STUN does not provide a TURN relay. The Home Assistant
signaling path remains WSS through Envoy and Kamailio, and browser media remains
relayed through the existing RTPEngine. CoTURN does not replace RTPEngine or
provide credentials to the browser. See
[the SIP Core media notes](docs/SIPCORE-HASS.md#media-reachability) before
diagnosing two-way audio.

The server-side SIP/RTP call path is configured IPv4-only: Asterisk PJSIP
endpoints disable IPv6 RTP, Kamailio resolves SIP destinations using IPv4 DNS,
and its RTPEngine SDP operations request `IP4`. FreeSWITCH's SIP/RTP profiles
bind to `local_ip_v4`, with the image's IPv6 profiles disabled. This controls
the server-side call path; it does not prevent browsers from gathering IPv6
host candidates locally.

## Nextcloud Talk high performance backend

The chart runs the versioned
[Nextcloud AIO Talk image](https://github.com/nextcloud/all-in-one/tree/main/Containers/talk)
on `core-home1-talos-prod`, alongside the Office deployment. The image bundles
the standalone [Talk signaling server](https://github.com/strukturag/nextcloud-spreed-signaling),
[Janus](https://github.com/meetecho/janus-gateway), NATS and eturnal. The
public signaling endpoint is `https://talk.mylogin.space` through the
Home1 Gateway. `talk-media.mylogin.space:3478` is a separate public
`kube-vip` LoadBalancer for TCP/UDP TURN media. The latter resolves before the
pod starts so the bundled media services can advertise the public address;
TLS TURN on port 5349 is not exposed.

The backend reads the existing site TURN REST secret from the
[NATPuncher Vault path](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Network/NATPuncher.yaml).
ESO generates stable signaling and internal secrets in the `avoip-talk-hpb-bootstrap`
Secret; the TURN secret is mirrored into `avoip-talk-hpb-turn`. The credentials
are never rendered into manifests. The Nextcloud Talk admin settings still
need the signaling URL and `SIGNALING_SECRET`, plus TURN at
`talk-media.mylogin.space:3478` over UDP and TCP with shared-secret
authentication using `TURN_SECRET` and the TURN-only mode. Configure
`office.mylogin.space` as the
backend's Nextcloud host. Retrieve secret values through the approved secret
handling workflow; do not print them into logs or shell history.

The signaling and internal credentials are pushed to the Vault key
`AVoIP/Talk/YVR/Home1/Creds` and remain there when the AVoIP release is
removed. Delete or rotate them only after updating the Nextcloud Talk settings;
rotation restarts HPB and ends active calls.

After the [AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
reconciles, verify both public DNS records, the Home1 Gateway route, the media
LoadBalancer address, ExternalSecret readiness, and the HPB health check. In
Nextcloud, confirm the HPB check is green and test a multi-participant call from
outside the Home1 network. A rollout restarts signaling, Janus and eturnal and
will end active calls. Roll back by disabling `talkHpb.enabled`; remove the
Nextcloud Talk configuration separately only if the backend is being retired.

## Internal Asterisk SIP identity

The SIP Core Kamailio routes handle WebRTC trickle ICE fragments separately
from session SDP. A fragment with content type
`application/trickle-ice-sdpfrag` is accepted only on SIP INFO and updates
RTPEngine through `rtpengine_info()`; incomplete `application/sdp` bodies are
rejected before they reach RTPEngine. This prevents fragment or empty SDP
bodies from being processed as a new media offer and restarting the relay.
When the trickle handler fails, Kamailio logs only the parsed Content-Type and
body length in addition to the dialog correlation ID; it does not log the
fragment body. RTPEngine parser failures are distinct from NG-control timeout
and redetection events.
See the [Kamailio RTPengine module documentation](https://www.kamailio.org/docs/modules/6.1.x/modules/rtpengine.html)
and the [RTPEngine NG protocol documentation](https://github.com/sipwise/rtpengine/blob/master/docs/ng_protocol.md).

The internal Asterisk PJSIP TLS transport sets the generated Asterisk Service
FQDN from `avoip.sip.serviceHost` as
[`external_signaling_address`](https://docs.asterisk.org/Latest_API/API_Documentation/Module_Configuration/res_pjsip/);
its cert-manager Certificate uses the same hostname as a DNS SAN. FreeSWITCH
continues to target that Service identity on TLS/5061. The pod template hashes the rendered PJSIP ConfigMap and
also watches it with Stakater Reloader so transport changes restart Asterisk,
which is required to apply PJSIP transport options. The transport does not set
`local_net`: Asterisk otherwise classifies the FreeSWITCH pod as local and
skips external signaling Contact rewriting for that peer. No external media
address is configured, so this identity change does not rewrite SDP.

For a deployed call-path check, inspect Asterisk's version and effective
transport, then verify the certificate from the FreeSWITCH pod's `netshoot`
container (replace the example site name as appropriate):

```sh
kubectl -n core-prod exec deploy/<asterisk-deployment> -c asterisk -- \
  asterisk -rx 'core show version'
kubectl -n core-prod exec deploy/<asterisk-deployment> -c asterisk -- \
  asterisk -rx 'pjsip show transport transport-tls'
kubectl -n core-prod exec deploy/<freeswitch-deployment> -c netshoot -- \
  openssl s_client \
    -connect 'core-dc1-talos-prod-business-avoip-prod-avoip-asterisk.core-prod.svc.k3s.dc1.resolvemy.host:5061' \
    -servername 'core-dc1-talos-prod-business-avoip-prod-avoip-asterisk.core-prod.svc.k3s.dc1.resolvemy.host' \
    -verify_return_error
```

With Asterisk PJSIP and FreeSWITCH Sofia SIP tracing enabled for one controlled
internal test call, verify FreeSWITCH's INVITE is followed by Asterisk's 200 OK
with the Asterisk Service FQDN in Contact, then a FreeSWITCH ACK. Repeated 200
OK retransmissions and an approximately 32-second ACK timeout indicate the
dialog still is not established; pod readiness alone is not acceptance.
The chart-level identity assertions can be run with
`bash tests/asterisk-tls-identity.sh`.

## Speech architecture and TODOs

The replacement speech path is the deployed AI stack:

- The [AI ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/AI.yaml)
  renders the shared AI services, including Wyoming, GPUStack, and Speaches.
- Wyoming is the protocol adapter on TCP `10300`. Its TTS OpenAI-compatible
  endpoint is GPUStack at `https://gpustack.mylogin.space/v1`, using
  `CoRE-AI-TTS`.
- Wyoming’s STT OpenAI-compatible endpoint is
  `https://stt.int.mylogin.space/v1`, backed by Speaches with
  `Systran/faster-whisper-small`. Speaches has CPU and CUDA backends in the AI
  chart; AVoIP must not create another Vosk or TTS deployment.
- The [AI chart documentation](https://github.com/K-FOSS/CoRE-Business/blob/main/AI/README.md)
  describes the current GPUStack, Speaches, Gateway, and Wyoming deployment.

The silent DTMF extension collector remains available as an Admin-selected
IVR destination; it does not use the shared prompt library or a speech bridge.
If voice TTS/STT is needed later, the
existing Wyoming endpoint or an OpenAI-compatible speech bridge can be
integrated without recreating Vosk or Mycroft resources.

### Bridged-call speech cache

Bridged-call confirmation audio is generated by the dedicated `tts-cache`
service. It calls the existing GPUStack OpenAI-compatible TTS endpoint, caches
the resulting WAV in the shared audio-library volume under `tts-cache-*`, and
returns the local FreeSWITCH path. The audio-library browser filters these
files from its normal sound list. FreeSWITCH therefore plays a carrier-safe
local WAV and does not need language packs or a direct AI connection.

The service uses the same Vault-backed GPUStack inference token as Wyoming:
`CORE0_SITE1/data/AI/GPUStack#Token`. Lovely resolves this reference during
deployment; the token is not sent to the browser or written to service logs.

TODO: add a separate Speaches-backed STT cache/service for future spoken
commands and transcription. Speaches remains STT-only; it is not used for
callback confirmation TTS.

## Historical `dc1-k3s` state

A 2026-06-11 inventory showed scaled-to-zero Vosk and Mycroft resources from
an older [legacy AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Legacy/AVoIP.yaml).
That inventory predates the active multi-cluster
[AVoIP ApplicationSet](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/AVoIP.yaml)
and must not be treated as current controller state. The current chart does not
render those speech workloads; check Argo CD before making deletion or
recovery decisions about any remnants.

## Verification and activation

The chart is deployed. The Admin catalog currently sends the voice and other
DIDs to YVR extensions `67` and `66`, respectively. The
five-second audio relay interruption is also reported resolved after the
FreeSWITCH SIP profile RTP timer changes. Call-correlated traces and the
end-to-end failover paths still need live verification; see
[SIP identity and call verification](docs/SIP-IDENTITY.md):

1. Confirm an inbound Flowroute INVITE receives an ACK at FreeSWITCH and stays
   up for at least 60 seconds. The prior approximately 32-second `ACK Timeout`
   is reported resolved; one [operator-correlated 129-second call](docs/SIP-IDENTITY.md)
   had a complete recording. Retain a Call-ID-correlated ACK and clean BYE/200
   trace as acceptance evidence. See [SIP identity and call verification](docs/SIP-IDENTITY.md).
2. Verify each DID reaches its Admin destination at both sites. Where a DID is
   configured for the IVR, verify its allowed DTMF choices. Verify fax detection
   and `fax-receive` on a DID with its switch enabled; confirm a disabled DID
   skips detection.
3. Exercise site failover and the RTPEngine/Valkey recovery path before treating
   either as production verified.

Changes flow through Git and Argo CD; Reloader restarts workloads when their
watched configuration changes.

Run `helm dependency build .` to resolve the pinned local dependency, then run
`helm lint .`. For representative standalone checks, render once with the
`dc1-k3s-node1` defaults and once with the injected `cluster`, `hub`,
`gateway`, and `jitsi` values. Before activating Jitsi, render through the
same Lovely pipeline used by the owning ApplicationSet.

Before enabling Asterisk or FreeSWITCH, inspect the chart’s External Secret
references and the cluster’s SecretStore configuration. Asterisk's static
PJSIP configuration is a ConfigMap; only its generated `User` connection
Secret contains runtime credentials. Do not put credentials or generated
Secret data in this repository. Verify the resulting `User`, its `XUser`, the
claim connection Secret key names, and downstream provider conditions. The
current SSO platform documentation is the authoritative guide
for this workflow: [User platform APIs](https://slop.writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Operations/SSO/User/README.md).

## Upstream projects

- [Asterisk](https://www.asterisk.org/) and its
  [documentation](https://docs.asterisk.org/)
- The chart-local [Asterisk image build](image/asterisk/Containerfile) extends
  the pinned-version upstream
  [andrius/asterisk image](https://hub.docker.com/r/andrius/asterisk) and adds
  the Asterisk PostgreSQL and ODBC modules, unixODBC, and the PostgreSQL ODBC
  driver required for voicemail. It retains the existing ALSA, English sounds,
  music-on-hold, Speex, and SRTP modules. The
  [Forgejo workflow](../.forgejo/workflows/asterisk.yaml) publishes the
  `linux/amd64` image only to this repository's Forgejo registry. Asterisk uses
  PJSIP's compatible `external_signaling_address` option;
  `external_signaling_hostname` is introduced in
  [Asterisk 20.21.0](https://downloads.asterisk.org/pub/telephony/asterisk/ChangeLog-20.21.0.html).
  Backups are maintained at
  [GitHub](https://github.com/K-FOSS/Core-Docker) and
  [slop.writemy.codes](https://slop.writemy.codes/CoRE/Core-Docker).

- [FreeSWITCH](https://signalwire.com/freeswitch) and its
  [source repository](https://github.com/signalwire/freeswitch)
- [Sipwise RTPEngine](https://github.com/sipwise/rtpengine) and its
  [configuration documentation](https://github.com/sipwise/rtpengine/blob/master/docs/rtpengine.md)
- [Wyoming OpenAI adapter](https://github.com/roryeckel/wyoming_openai)
- [GPUStack website](https://gpustack.ai/) and
  [documentation](https://docs.gpustack.ai/)
- [Speaches website and documentation](https://speaches.ai/) and
  [source repository](https://github.com/speaches-ai/speaches)
- [Jitsi Meet](https://jitsi.org/) and the
  [Jitsi Helm chart](https://github.com/jitsi-contrib/jitsi-helm)
- [Nextcloud AIO Talk image and deployment](https://github.com/nextcloud/all-in-one/tree/main/Containers/talk)
  and [Nextcloud Talk quick install and administration settings](https://nextcloud-talk.readthedocs.io/en/latest/quick-install/)

AVoIP administration is enabled by the Backplane owner on YVR and YXL, with
SMS running in YVR and selected for YXL rollout, and managed SIP routing
enabled. DNS-only admin aliases use the existing site HTTPS gateway names;
the routes require Authentik. See
[deployment and rollback](docs/ADMIN.md).
