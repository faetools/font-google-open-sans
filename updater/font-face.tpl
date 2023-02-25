{{- $family := .Font.Family -}}
{{- $unicodeRange := .UnicodeRange -}}
{{- $name := printf "%s-%s-%s-%s" .Font.ID .Font.Version .Font.StoreID .Variant.ID -}}
/* {{ .Font.ID }}-{{ .Variant.ID }} - {{ .Font.StoreID }} */
{{ with .Variant -}}
@font-face {
	font-family: {{ .FontFamily }};
	font-style: {{ .FontStyle }};
	font-weight: {{ .FontWeight }};
	src: url('../fonts/{{ $name }}.eot'); /* IE9 Compat Modes */
	src: url('../fonts/{{ $name }}.eot?#iefix') format('embedded-opentype'), /* IE6-IE8 */
		url('../fonts/{{ $name }}.woff2') format('woff2'), /* Super Modern Browsers */
		url('../fonts/{{ $name }}.woff') format('woff'), /* Modern Browsers */
		url('../fonts/{{ $name }}.ttf') format('truetype'), /* Safari, Android, iOS */
		url('../fonts/{{ $name }}.svg#{{ $family }}') format('svg'); /* Legacy iOS */
	unicode-range: {{ $unicodeRange }};
}
{{ end }}
