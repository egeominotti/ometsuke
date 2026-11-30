package httpapi

import (
	"bytes"
	"crypto/subtle"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

const (
	// TokenHeader carries the mutation token on a request that changes
	// something.
	TokenHeader = "Ometsuke-Token"
	// maxBody is the largest body a request that changes something may send.
	maxBody = 1 << 20
)

// crossOrigin refuses a browser's request that Sec-Fetch-Site or Origin
// marks as coming from another origin. It trusts no origin and has no
// bypass.
var crossOrigin = http.NewCrossOriginProtection()

// guarded refuses a request that changes something (any method but GET,
// HEAD and OPTIONS) unless it comes from this run's console: it must name
// its own loopback origin in Origin, carry the run's token in TokenHeader,
// and send JSON of at most 1 MiB. A request without Origin is refused too,
// so that a script or an agent with a shell, which sends none, cannot act
// as the operator; the token, which no page or answer carries and only the
// operator link for this run holds, keeps out a local program that
// forges Origin. The body is read here, so that a handler behind never sees
// more than the limit, and kept in the request's context for exactBody.
// Reads pass untouched.
func (s *server) guarded(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/fleet/") {
			next.ServeHTTP(w, r)
			return
		}
		if s.auth != nil {
			if crossOrigin.Check(r) != nil {
				s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenOrigin, "Cross-origin request refused",
					"A request that changes something must come from the console's own origin.")
				return
			}
		} else {
			if crossOrigin.Check(r) != nil || !ownOrigin(r) {
				s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenOrigin, "Cross-origin request refused",
					"A request that changes something must come from the console's own page.")
				return
			}
			if !s.tokenMatches(r.Header.Values(TokenHeader)) {
				s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenToken, "Console token refused",
					"Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.")
				return
			}
		}
		if !isJSON(r.Header.Values("Content-Type")) {
			s.refuse(w, r, http.StatusUnsupportedMediaType, apitypes.ProblemCodeNotJSON, "JSON only",
				"The body must be sent as application/json.")
			return
		}
		body, err := readBody(w, r)
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				s.refuse(w, r, http.StatusRequestEntityTooLarge, apitypes.ProblemCodeTooLarge, "Request too large",
					"The body must be at most 1 MiB.")
				return
			}
			s.log.DebugContext(r.Context(), "read the body", "method", r.Method, "path", r.URL.Path, "err", err)
			s.refuse(w, r, http.StatusBadRequest, apitypes.ProblemCodeInvalid, "Invalid request", "The body could not be read.")
			return
		}
		ctx := withBody(r.Context(), body)
		ctx = withFourEyesHeader(ctx, r.Header.Get(FourEyesHeader))
		r = r.WithContext(ctx)
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

// ownOrigin reports whether r carries exactly one Origin, and it is the
// origin of r itself: http and the loopback Host it was sent to, with
// nothing else.
func ownOrigin(r *http.Request) bool {
	values := r.Header.Values("Origin")
	if len(values) != 1 || !loopbackHost(r.Host) {
		return false
	}
	u, err := url.Parse(values[0])
	return err == nil && u.Scheme == "http" && u.User == nil && u.Opaque == "" &&
		u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !u.ForceQuery &&
		strings.EqualFold(u.Host, r.Host)
}

// isJSON reports whether values is exactly one media type, application/json
// with any parameters.
func isJSON(values []string) bool {
	if len(values) != 1 {
		return false
	}
	mt, _, err := mime.ParseMediaType(values[0])
	return err == nil && mt == "application/json"
}

// tokenMatches reports whether values is exactly this run's token, compared
// in constant time. A server without a token accepts none.
func (s *server) tokenMatches(values []string) bool {
	if s.token == "" || len(values) != 1 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(values[0]), []byte(s.token)) == 1
}

// readBody reads r's body, failing with *http.MaxBytesError past maxBody.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if r.ContentLength > maxBody {
		return nil, &http.MaxBytesError{Limit: maxBody}
	}
	return io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
}

// refuse answers the problem of a request the guard turned away, and logs
// it, at most once per code per second with the count held back since: a
// refused origin or token can be a page or a program trying to act as the
// operator. No header is logged, so no token is.
func (s *server) refuse(w http.ResponseWriter, r *http.Request, status int, code apitypes.ProblemCode, title, detail string) {
	if log, held := s.refusals.note(code); log {
		s.log.WarnContext(r.Context(), "request refused", "method", r.Method, "path", r.URL.Path,
			"status", status, "code", string(code), "unlogged_since", held)
	}
	s.writeProblem(w, r, apitypes.Problem{Status: status, Code: &code, Title: title, Detail: &detail})
}
