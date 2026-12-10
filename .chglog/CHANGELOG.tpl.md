{{- define "commit" -}}
{{- $c := .c -}}
{{- $ref := $c.Hash.Short -}}
{{- if .url }}{{ $ref = printf "[%s](%s/commit/%s)" $c.Hash.Short .url $c.Hash.Long }}{{ end -}}
- {{ if and $c.Scope (ne $c.Scope "*") }}**{{ $c.Scope }}:** {{ end }}{{ $c.Subject }} ({{ $ref }})
{{ end -}}
{{- define "groups" -}}
{{- $url := .url -}}
{{- range .version.CommitGroups }}
### {{ .Title }}

{{ range .Commits }}{{ template "commit" (dict "c" . "url" $url) }}{{ end -}}
{{- end -}}
{{- if .version.NoteGroups -}}
{{- range .version.NoteGroups }}
### {{ .Title }}

{{ range .Notes }}- {{ .Body }}
{{ end }}{{ end -}}
{{- end -}}
{{- end -}}
{{- define "version" -}}
{{ if .sep }}
{{ end }}## {{ .title }} ({{ datetime "2006-01-02" (index .version.Commits 0).Author.Date }})
{{ template "groups" . }}{{ end -}}
{{- $url := .Info.RepositoryURL -}}
{{- $sep := false -}}
{{- if .Unreleased -}}
{{- with .Unreleased -}}
{{- if .CommitGroups -}}
{{ template "version" (dict "version" . "url" $url "sep" $sep "title" "Unreleased") }}{{ $sep = true -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- range .Versions -}}
{{- if .CommitGroups -}}
{{ template "version" (dict "version" . "url" $url "sep" $sep "title" .Tag.Name) }}{{ $sep = true -}}
{{- end -}}
{{- end -}}
