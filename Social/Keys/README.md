# CoRE-Business Social/Keys

This chart prepares the self-hosted [Keyoxide](https://keyoxide.org/) web
interface at `ky.snd.fyi`, rendered with the
[BJW-S Common library chart](https://bjw-s-labs.github.io/helm-charts/docs/common-library/).
It uses the upstream Keyoxide web image at release `5.1.0` and keeps the
optional verifier proxy module disabled.

## Ownership and activation

`Social/Keys` has no active CoRE Backplane ApplicationSet owner. A future
owner under [CoRE Backplane Apps/Business](https://writemy.codes/CoRE/CoRE-Backplane/src/branch/main/Apps/Business/)
must select this path, use the Lovely Helm renderer, target `core-prod` on one
cluster, and inject `cluster.name`, `datacenter`, `region`, and
`keyoxide.hostname`. The current Home1 Gateway serves the `snd.fyi` certificate
on its `https-myloginspace` listener; public DNS must point `ky.snd.fyi` at the
site ingress. The included `examples/site.yaml` is a render fixture, not live
deployment configuration.

## Runtime and access

Keyoxide serves its web interface on port 3000. The chart is stateless: it has
no database, credentials, or persistent volume. The public Gateway API route
uses the configured hostname and is exposed in the `core` Forecastle instance
under the `Social` group. TLS terminates at the Gateway.

The web client performs supported identity checks in the visitor's browser.
Some checks, including DNS checks, require a verifier proxy because browsers
cannot perform them directly. This chart does not deploy that optional module;
those checks may be unavailable until a separately configured proxy is added.
Do not put verifier account credentials in this chart. Keyoxide documents the
proxy as a separate instance with service-specific credentials and key
material.

## Validation and operations

From this directory:

```sh
helm dependency build .
helm lint . -f examples/site.yaml
helm template keyoxide . --namespace core-prod -f examples/site.yaml \
  --api-versions gateway.networking.k8s.io/v1/HTTPRoute
git diff --check
```

Review the rendered image, route hostname, Gateway parent reference, public
DNS label, Forecastle annotations, container security context and absence of
literal credentials. After an owner is added and Argo CD reconciles, verify the
Deployment, Service and HTTPRoute `Accepted`/`ResolvedRefs`, then check the
site at `https://ky.snd.fyi` and confirm browser-based claim verification.

## Upstream projects

- [Keyoxide website](https://keyoxide.org/)
- [Keyoxide self-hosting guide](https://docs.keyoxide.org/advanced/self-hosting/)
- [Keyoxide web source and releases](https://codeberg.org/keyoxide/keyoxide-web)
- [BJW-S Common documentation](https://bjw-s-labs.github.io/helm-charts/docs/common-library/)
- [Kubernetes Gateway API](https://gateway-api.sigs.k8s.io/)
