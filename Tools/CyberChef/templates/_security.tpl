{{- define "cyberchef.routeSecurityFilters" -}}
{{- $cspHashes := splitList " " .Values.cyberchef.csp.inlineScriptHashes -}}
- type: RequestHeaderModifier
  requestHeaderModifier:
    remove:
      - 'Cookie'
- type: ResponseHeaderModifier
  responseHeaderModifier:
    remove:
      - 'Set-Cookie'
    set:
      - name: 'Content-Security-Policy'
        value: "default-src 'self'; base-uri 'self'; object-src 'self' data:; script-src 'self' 'wasm-unsafe-eval'{{ range $hash := $cspHashes }} '{{ $hash }}'{{ end }}; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self'; worker-src 'self' blob:; connect-src 'self'; frame-src 'self' data: blob:; frame-ancestors 'self'"
{{- end -}}
