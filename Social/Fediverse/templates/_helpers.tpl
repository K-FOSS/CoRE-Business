{{- define "fediverse.podDisruptionBudget" -}}
podDisruptionBudget:
  maxUnavailable: 1
{{- end -}}

{{- define "mastodon.sidekiqDedicatedController" -}}
annotations:
  argocd.argoproj.io/sync-wave: '20'
minReadySeconds: 30
replicas: {{ index .root.Values.mastodon.replicas.sidekiqDedicated .worker.queue }}
{{- if gt (int (index .root.Values.mastodon.replicas.sidekiqDedicated .worker.queue)) 1 }}
{{ include "fediverse.podDisruptionBudget" . }}
{{- end }}
{{- if eq .worker.queue "scheduler" }}
strategy: 'Recreate'
{{- else }}
strategy: 'RollingUpdate'
rollingUpdate:
  unavailable: 1
  surge: 1
{{- end }}
pod:
  annotations:
    kubectl.kubernetes.io/default-container: 'sidekiq'
    secret.reloader.stakater.com/reload: {{ .root.Values.mastodon.user.s3CredentialsSecretName | quote }}
  topologySpreadConstraints:
    - maxSkew: 1
      topologyKey: {{ .root.Values.mastodon.scheduling.topologyKey | quote }}
      whenUnsatisfiable: {{ .root.Values.mastodon.scheduling.whenUnsatisfiable | quote }}
      labelSelector:
        matchLabels:
          app.kubernetes.io/controller: {{ .name | quote }}
          app.kubernetes.io/instance: {{ .root.Release.Name | quote }}
          app.kubernetes.io/name: {{ .root.Release.Name | quote }}
serviceAccount:
  identifier: {{ .root.Release.Name | quote }}
initContainers:
  tmp-permissions:
    image:
      {{- toYaml .root.Values.mastodon.image | nindent 6 }}
    command: ['chmod', '1777', '/tmp']
    securityContext:
      runAsNonRoot: false
      runAsUser: 0
      runAsGroup: 0
      allowPrivilegeEscalation: false
      capabilities:
        drop: ['ALL']
containers:
  sidekiq:
    image:
      {{- toYaml .root.Values.mastodon.image | nindent 6 }}
    args: ['bundle', 'exec', 'sidekiq', '-c', {{ index .root.Values.mastodon.concurrency.sidekiqDedicated .worker.queue | quote }}, '-q', {{ .worker.queue | quote }}]
    env:
      {{- include "mastodon.runtimeEnv" .root | nindent 6 }}
      MASTODON_PROMETHEUS_EXPORTER_ENABLED: {{ .root.Values.mastodon.monitoring.enabled | quote }}
      MASTODON_PROMETHEUS_EXPORTER_LOCAL: 'false'
      MASTODON_PROMETHEUS_EXPORTER_SIDEKIQ_DETAILED_METRICS: {{ .root.Values.mastodon.monitoring.sidekiqDetailedMetrics | quote }}
      PROMETHEUS_EXPORTER_HOST: '127.0.0.1'
      PROMETHEUS_EXPORTER_PORT: {{ .root.Values.mastodon.monitoring.port | quote }}
      OTEL_EXPORTER_OTLP_ENDPOINT: {{ printf "http://%s.%s.svc.%s:%d" .root.Values.mastodon.tracing.endpointService .root.Values.mastodon.tracing.endpointNamespace .root.Values.cluster.domain (int .root.Values.mastodon.tracing.endpointPort) | quote }}
      OTEL_EXPORTER_OTLP_PROTOCOL: 'http/protobuf'
      OTEL_TRACES_EXPORTER: 'otlp'
      OTEL_TRACES_SAMPLER: {{ .root.Values.mastodon.tracing.sampler | quote }}
      OTEL_TRACES_SAMPLER_ARG: {{ .root.Values.mastodon.tracing.samplerArgument | quote }}
      OTEL_PROPAGATORS: 'tracecontext,baggage'
      OTEL_SERVICE_NAME_PREFIX: {{ printf "%s-%s" .root.Values.mastodon.tracing.serviceNamePrefix .worker.queue | quote }}
      OTEL_SERVICE_NAME_SEPARATOR: {{ .root.Values.mastodon.tracing.serviceNameSeparator | quote }}
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: false
      capabilities:
        drop: ['ALL']
    probes:
      startup:
        enabled: true
        custom: true
        spec:
          exec:
            command: ['sh', '-c', "ps aux | grep -q '[s]idekiq'"]
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 60
      readiness:
        enabled: true
        custom: true
        spec:
          exec:
            command: ['sh', '-c', "ps aux | grep -q '[s]idekiq'"]
          periodSeconds: 10
          timeoutSeconds: 5
      liveness:
        enabled: true
        custom: true
        spec:
          exec:
            command: ['sh', '-c', "ps aux | grep -q '[s]idekiq'"]
          initialDelaySeconds: 30
          periodSeconds: 30
          timeoutSeconds: 5
          failureThreshold: 5
    resources:
      {{- toYaml (index .root.Values.mastodon.resources.sidekiqDedicated .worker.queue) | nindent 6 }}
  {{- if .root.Values.mastodon.monitoring.enabled }}
  prometheus-exporter:
    image:
      {{- toYaml .root.Values.mastodon.image | nindent 6 }}
    args: ['./bin/prometheus_exporter', '-b', {{ .root.Values.mastodon.monitoring.exporter.bindAddress | quote }}, '-p', {{ .root.Values.mastodon.monitoring.port | quote }}]
    ports:
      - name: metrics
        containerPort: {{ .root.Values.mastodon.monitoring.port }}
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop: ['ALL']
    probes:
      readiness:
        enabled: true
        type: 'HTTP'
        path: '/ping'
        port: metrics
      liveness:
        enabled: true
        type: 'HTTP'
        path: '/ping'
        port: metrics
    resources:
      {{- toYaml .root.Values.mastodon.monitoring.exporter.resources | nindent 6 }}
  {{- end }}
{{- end -}}
