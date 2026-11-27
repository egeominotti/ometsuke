package main

import (
	"html/template"
	"net/http"
	"slices"
)

func serveGatewayInbox(w http.ResponseWriter, r *http.Request, endpoint string) {
	gatewayHeaders(w)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Use GET.", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodHead {
		return
	}
	var rows []inboxEntry
	if err := exchange(r.Context(), http.MethodGet, endpoint, nil, &rows, ""); err != nil {
		gatewayError(w, "The simulation inbox is unavailable.", http.StatusBadGateway)
		return
	}
	slices.Reverse(rows)
	_ = gatewayInboxHTML.Execute(w, rows)
}

var gatewayInboxHTML = template.Must(template.New("inbox").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Simulation inbox · Ometsuke</title>
<link rel="stylesheet" href="/__dev/inbox.css"></head>
<body><main><nav aria-label="Console"><a href="/alerts">Return to Alert</a></nav>
<h1>Simulation inbox</h1>
{{if .}}<table><caption>Received notifications, newest first</caption>
<thead><tr><th scope="col">Channel</th><th scope="col">Time (UTC)</th><th scope="col">Message</th></tr></thead>
<tbody>{{range .}}<tr><td>{{.Channel}}</td><td><time datetime="{{.ReceivedAt.UTC.Format "2006-01-02T15:04:05Z"}}">{{.ReceivedAt.UTC.Format "2006-01-02 15:04:05"}}</time></td>
<td><pre>{{.Text}}</pre></td></tr>{{end}}</tbody></table>
{{else}}<p>No notifications received yet.</p>{{end}}
</main></body></html>`))

const gatewayInboxCSS = `
:root { color-scheme: light dark; font: 1rem/1.5 system-ui, sans-serif; }
body { margin: 0; }
main { max-width: 80rem; padding: clamp(1rem, 4vw, 3.5rem); margin: auto; }
h1 { font-size: 2rem; font-weight: 650; letter-spacing: -.035em; }
a { color: LinkText; text-underline-offset: .18em; }
table { width: 100%; border-collapse: collapse; }
caption, th, td { text-align: left; vertical-align: top; }
caption { padding-bottom: .75rem; }
th, td { border-bottom: 1px solid GrayText; padding: .625rem .5rem; }
pre, time { font: .875rem/1.45 ui-monospace, monospace; }
pre { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; }
time { white-space: nowrap; }
@media (max-width: 42rem) { th, td { padding-inline: .25rem; } time { white-space: normal; } }
`
