{{- define "icp-multi-node.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "icp-multi-node.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name (include "icp-multi-node.name" .) | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}

{{- define "icp-multi-node.labels" -}}
app.kubernetes.io/name: {{ include "icp-multi-node.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
{{- end }}

{{- define "icp-multi-node.selectorLabels" -}}
app.kubernetes.io/name: {{ include "icp-multi-node.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "icp-multi-node.icpName" -}}
{{ include "icp-multi-node.fullname" . }}-icp
{{- end }}

{{- define "icp-multi-node.broadcasterName" -}}
{{ include "icp-multi-node.fullname" . }}-broadcaster
{{- end }}
