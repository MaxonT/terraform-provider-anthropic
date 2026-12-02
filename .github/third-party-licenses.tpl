# Third-party licenses

This file lists the licenses of the third-party Go modules compiled into this provider.
{{ range . }}
## {{ .Name }}

- Version: {{ .Version }}
- License: [{{ .LicenseName }}]({{ .LicenseURL }})

```text
{{ .LicenseText }}
```
{{ end }}
