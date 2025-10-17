{{- define "catalyst.prefix" -}}
{{- $name := . -}}
{{- if eq $name "sdp-core" }}SDP_{{ else if eq $name "umh-core" }}UMH_{{ else if eq $name "firewall-service" }}FIREWALL_{{ else if eq $name "interactive-gateway" }}INTERACTIVE_{{ else if eq $name "compliance-service" }}COMPLIANCE_{{ else }}UNKNOWN_{{ end -}}
{{- end -}}
