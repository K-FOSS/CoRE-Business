{{- define "cyberchef.routeSecurityFilters" -}}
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
        value: "default-src 'self'; base-uri 'self'; object-src 'self' data:; script-src 'self' 'wasm-unsafe-eval' '{{ .Values.cyberchef.csp.inlineScriptHash }}'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self'; worker-src 'self' blob:; connect-src 'self'; frame-ancestors 'self'"
{{- end -}}
