# CoRE CyberChef

This chart deploys CyberChef through the bjw-s common library. It runs two
replicas behind a ClusterIP Service and exposes each hostname in
`cyberchef.domains` through one Gateway API HTTPRoute carrying public and
private network-policy labels. The route is annotated for discovery by the
`core` Forecastle instance and carries `mylogin.space/filter: anubis` to opt in
to the shared [Backplane Security Filtering](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Security/Filtering/README.md)
policy. Both the primary and K8GB routes carry the filter label.

The chart also creates one `k8gb.io/v1beta1` `Gslb` for each hostname in each
CyberChef cluster. Every resource references the generated HTTPRoute and uses
round-robin DNS with a 30-second TTL across the production bare-metal
infrastructure clusters selected by the owning ApplicationSet. This requires
the K8GB controller's configured zones and DNS provider to cover every hostname,
with the necessary DNS delegation already in place. This chart does not create
a `ZoneDelegation`, so it does not change parent-zone delegation records. See the
[K8GB resource reference documentation](https://www.k8gb.io/latest/resource_ref/)
and [dynamic zone documentation](https://www.k8gb.io/latest/dynamic_zones/).

Both HTTPRoutes remove incoming `Cookie` headers before forwarding requests and
remove upstream `Set-Cookie` response headers. They also set a route-scoped
Content Security Policy that permits network assets, media, scripts, workers and
connections only from the CyberChef origin. `data:` and `blob:` remain allowed
only for browser-local image/font and worker behavior required by the client;
third-party network origins are not allowed. Browser-local frames are explicitly
allowed for CyberChef’s empty-source frame behavior. The one required inline bootstrap
script is allowed by its exact SHA-256 CSP hash rather than enabling arbitrary
inline scripts. After a CyberChef image update, developers should refresh that
hash from the new pinned image with:

```sh
Tools/CyberChef/update-csp-hash.sh
```

The script reads the current pinned image from `values.yaml`, extracts every
inline script in the built `index.html`, and updates the values-driven CSP
hashes. An image reference may be supplied explicitly when needed. It uses
Podman by default (`CONTAINER_CLI=docker` is also supported) and requires Perl
and OpenSSL.

[The Cyberchef ApplicationSet](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/Tools/Cyberchef.yaml) selects YVR bare-metal
infrastructure clusters and deploys to `core-prod` without Lovely-injected
values. Site-specific gateway, domain, replica, image and resource settings are
kept in `values.yaml`; the rendered workload configuration lives in
`templates/common.yaml`. The image uses the digest-qualified `11.7.0` release
`sha256:a9a35401a497fa2319d920e06b9e9bfeecb19b99fc9331ce21a5eefc61256c87`;
the Renovate Docker hint beside the value should be preserved when updating it.
The chart replaces the image's main nginx configuration with a managed config
that keeps exactly two nginx worker processes, preserves the unprivileged
`/tmp` PID and temporary paths, and provides the `conf.d` server configuration
with a lightweight `/healthz` endpoint. Kubernetes startup,
readiness and liveness probes use that endpoint instead of downloading the
CyberChef HTML document. The chart creates a dedicated
ServiceAccount but does not mount its token. The pod and container use a
non-root, RuntimeDefault seccomp profile with privilege escalation and Linux
capabilities disabled. HTTP startup, readiness and liveness probes check the
web server directly on port 8000. Resource requests and limits protect node
capacity, and rolling updates retain both available replicas while a new pod
starts. A soft hostname topology-spread constraint prefers separate nodes
without preventing scheduling on a single-node site. Because the container is
a static web server and requires no runtime network access, an egress
NetworkPolicy denies all outbound connections from its pods.

The route-targeted Envoy `BackendTrafficPolicy` uses least-request endpoint
selection and allows up to 1024 active and 1024 pending upstream requests per
backend reference. This accommodates normal browser asset bursts without
turning the nginx worker count into an artificial concurrency limit. Envoy
Gateway circuit-breaker counters are maintained by the proxy and backend
reference, so these are route caps rather than separately synchronized per-pod
counters.

The pinned bjw-s common chart 5.0.1 requires Kubernetes 1.31 or newer and Helm
3.18 or newer in the deployment renderer; see the upstream
[v4-to-v5 upgrade guide](https://bjw-s-labs.github.io/helm-charts/docs/app-template/upgrades/4-to-5/).

```sh
helm dependency build Tools/CyberChef
helm lint Tools/CyberChef
helm template core-business-cyberchef Tools/CyberChef --namespace core-prod --values Tools/CyberChef/values.yaml >/tmp/core-business-cyberchef.yaml
```

Review the upstream [CyberChef project](https://github.com/gchq/CyberChef) and
[bjw-s common chart](https://github.com/bjw-s-labs/helm-charts/tree/main/charts/library/common).
Review the [K8GB project](https://github.com/k8gb-io/k8gb) before changing
global DNS behavior.
Validate the gateway parent/listener, service target port, probes, replica
distribution and disruption behavior after deployment. Test browser loading,
web workers, uploads, downloads and representative recipes while the egress
policy is enforced.

## Upstream projects

- [CyberChef website](https://gchq.github.io/CyberChef/) and [source/documentation](https://github.com/gchq/CyberChef)
- [bjw-s common chart documentation](https://bjw-s-labs.github.io/helm-charts/docs/common-library/)
- [Kubernetes Gateway API documentation](https://gateway-api.sigs.k8s.io/)
