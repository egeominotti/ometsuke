package main

import (
	"io"
	"net/http"
)

const gatewayLinkCommand = "docker compose -f compose.dev.yaml exec simulator /lab link"

func gatewayHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
}

func gatewayError(w http.ResponseWriter, message string, status int) {
	gatewayHeaders(w)
	http.Error(w, message, status)
}

func serveGatewayPage(w http.ResponseWriter, r *http.Request) {
	gatewayHeaders(w)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Use GET.", http.StatusMethodNotAllowed)
		return
	}
	content := gatewayOpenHTML
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	switch r.URL.Path {
	case "/__dev/inbox.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		content = gatewayInboxCSS
	case "/__dev/open.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		content = gatewayOpenJS
	}
	if r.Method == http.MethodGet {
		_, _ = io.WriteString(w, content)
	}
}

const gatewayOpenHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Open Ometsuke</title>
<script defer src="/__dev/open.js"></script></head>
<body><main><h1>Open Ometsuke</h1><p id="status" role="status">Opening your development session…</p>
<noscript>Enable JavaScript to open the operator link.</noscript></main></body></html>`

const gatewayOpenJS = `(async () => {
  const key = new URLSearchParams(location.hash.slice(1)).get("k");
  history.replaceState(null, "", location.pathname);
  const status = document.getElementById("status");
  if (!key) {
    status.textContent = "Run ` + gatewayLinkCommand + ` and open the printed URL.";
    return;
  }
  try {
    const response = await fetch("/__dev/session", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Ometsuke-Token": key },
    });
    if (!response.ok) throw new Error();
    location.replace("/alerts#k=" + encodeURIComponent(key));
  } catch {
    status.textContent = "Could not open the session. Run ` + gatewayLinkCommand + ` and open the new URL.";
  }
})();`
