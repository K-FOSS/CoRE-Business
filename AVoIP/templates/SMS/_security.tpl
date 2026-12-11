{{- define "avoip.sms.inbox.securityFilters" -}}
{{- $allowedOrigins := join " " .Values.flowrouteSMS.inbox.cors.allowedOrigins -}}
- type: 'ResponseHeaderModifier'
  responseHeaderModifier:
    set:
      - name: 'content-security-policy'
        value: "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'self' {{ $allowedOrigins }}"
{{- end -}}
