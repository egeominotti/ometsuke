package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/bootstrap"
)

const gatewayMutationHeader = "Ometsuke-Token"

var gatewayLink = regexp.MustCompile(`^http://127\.0\.0\.1:7070/#k=([A-Za-z0-9]{26,128})\n?$`)

// serveGateway protects the console in its isolated network namespace. Only
// the separate ingress container can reach this private Unix socket.
func serveGateway(ctx context.Context, linkFile string) error {
	ln, clean, err := listenGatewaySocket(gatewaySocketPath)
	if err != nil {
		return err
	}
	defer clean()
	to := &url.URL{Scheme: "http", Host: "127.0.0.1:7070"}
	return serveLabHTTP(ctx, ln, newLabGateway(linkFile, to, mockURL+"/inbox"))
}

func newLabGateway(linkFile string, to *url.URL, inboxURL string) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(to)
			pr.Out.Host = to.Host
			pr.Out.Header.Del("Cookie")
			if len(pr.In.Header.Values("Origin")) > 0 {
				pr.Out.Header.Set("Origin", to.Scheme+"://"+to.Host)
			}
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			gatewayError(w, "The console is starting. Try again shortly.", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !gatewayLoopbackHost(r.Host) || !gatewayOriginAllowed(r) {
			gatewayError(w, "Request origin refused.", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/__dev/open", "/__dev/open.js":
			serveGatewayPage(w, r)
			return
		}
		if r.Method == http.MethodConnect || r.Method == http.MethodTrace {
			gatewayError(w, "Method refused.", http.StatusMethodNotAllowed)
			return
		}
		key := currentGatewayKey(linkFile)
		if key == "" {
			gatewayError(w, "The console is starting. Once ready, run "+gatewayLinkCommand+".", http.StatusServiceUnavailable)
			return
		}
		authority := strings.ToLower(r.Host)
		// Browser cookies are shared across ports of a host. Keep a distinct
		// name for each published stack as well as binding its MAC to it.
		cookieName := "ometsuke_dev_session_" + base64.RawURLEncoding.EncodeToString([]byte(authority))
		session := gatewaySession(key, authority)
		if r.URL.Path == "/__dev/session" {
			gatewayHeaders(w)
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				http.Error(w, "Use POST.", http.StatusMethodNotAllowed)
				return
			}
			keys := r.Header.Values(gatewayMutationHeader)
			if len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(key)) != 1 {
				http.Error(w, "Run "+gatewayLinkCommand+" and open the printed URL.", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			w.WriteHeader(http.StatusNoContent)
			return
		}
		cookies := r.CookiesNamed(cookieName)
		if len(cookies) != 1 || subtle.ConstantTimeCompare([]byte(cookies[0].Value), []byte(session)) != 1 {
			gatewayError(w, "Run "+gatewayLinkCommand+" and open the printed URL.", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/__dev/inbox":
			serveGatewayInbox(w, r, inboxURL)
		case "/__dev/inbox.css":
			serveGatewayPage(w, r)
		default:
			proxy.ServeHTTP(w, r)
		}
	})
}

// The private operator link is atomically replaced on restart. Reading it for
// each request invalidates previous browser sessions as soon as it changes.
func currentGatewayKey(path string) string {
	mode, data, err := bootstrap.ReadLocalFile(path)
	if err != nil || !mode.IsRegular() || mode.Perm() != 0600 {
		return ""
	}
	match := gatewayLink.FindSubmatch(data)
	if len(match) != 2 {
		return ""
	}
	return string(match[1])
}

func gatewaySession(key, host string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("Ometsuke development session\x00" + host))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func gatewayLoopbackHost(authority string) bool {
	host, port, err := net.SplitHostPort(authority)
	if err != nil {
		// A mapping on host port 80 need not carry a port in Host.
		host = strings.TrimSuffix(strings.TrimPrefix(authority, "["), "]")
		if host != authority && authority != "["+host+"]" {
			return false
		}
	} else if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return authority == host || !strings.HasPrefix(authority, "[")
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Zone() == "" && ip.IsLoopback()
}

func gatewayOriginAllowed(r *http.Request) bool {
	switch strings.ToLower(r.Header.Get("Sec-Fetch-Site")) {
	case "", "none", "same-origin":
	default:
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
	}
	return len(origins) == 1 && strings.EqualFold(origins[0], "http://"+r.Host)
}
