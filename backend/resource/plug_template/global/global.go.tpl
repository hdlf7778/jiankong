package global

{{- if .HasGlobal }}

import "www.offcn.com/caiji/plugin/{{ .Snake}}/config"

var GlobalConfig = new(config.{{ .PlugName}})
{{ end -}}