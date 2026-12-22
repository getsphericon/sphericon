{{- define "sphericon.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "sphericon.analyticsStore.fullname" -}}
{{- printf "%s-analytics-store" (include "sphericon.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* A name of its own: the app's Service and PodDisruptionBudget select by the app's name and instance, and must never reach the store's pod. */}}
{{- define "sphericon.analyticsStore.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}-analytics-store
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "sphericon.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "sphericon.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "sphericon.image" -}}
{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}
{{- end -}}

{{/* Shared container environment: plain settings (secrets come from envFrom). */}}
{{- define "sphericon.env" -}}
- name: SPHERICON_ENV
  value: production
- name: PORT
  value: {{ .Values.containerPort | quote }}
- name: SPHERICON_DB_AUTO_MIGRATE
  value: "false"
{{- with .Values.appUrl }}
- name: SPHERICON_APP_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.blobUrl }}
- name: SPHERICON_BLOB_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.mediaUrl }}
- name: SPHERICON_MEDIA_URL
  value: {{ . | quote }}
{{- end }}
{{- if .Values.analyticsStore.enabled }}
- name: SPHERICON_ANALYTICS_STORE_URL
  value: {{ printf "http://%s:%d" (include "sphericon.analyticsStore.fullname" .) (int .Values.analyticsStore.port) | quote }}
- name: SPHERICON_ANALYTICS_STORE_LAG
  value: {{ .Values.analyticsStore.lag | quote }}
{{- end }}
{{- if .Values.metrics.enabled }}
- name: SPHERICON_METRICS_ADDR
  value: {{ printf "0.0.0.0:%d" (int .Values.metrics.port) | quote }}
{{- end }}
{{- with .Values.extraEnv }}
{{ toYaml . }}
{{- end }}
{{- end -}}

{{- define "sphericon.envFrom" -}}
- secretRef:
    name: {{ required "existingSecret is required" .Values.existingSecret }}
{{- end -}}
