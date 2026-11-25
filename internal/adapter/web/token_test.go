package web

import (
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
)

const withSlot = `<!doctype html><html><head><meta name="ometsuke-token" content="" /></head><body><div id="root"></div></body></html>`

func slotted() fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(withSlot)}, "theme-boot.js": {Data: []byte("/* boot */")}}
}

func TestTheIndexCarriesTheToken(t *testing.T) {
	h := handler(slotted(), "Q2VYHBRK7TZ3M5XWJ4DNPAFLC6")
	want := strings.Replace(withSlot, `content=""`, `content="Q2VYHBRK7TZ3M5XWJ4DNPAFLC6"`, 1)
	for _, target := range []string{"/", "/index.html", "/policies/x/enforce"} {
		if got := body(t, serve(t, h, http.MethodGet, target)); got != want {
			t.Errorf("GET %s = %q, want %q", target, got, want)
		}
	}
	if got := body(t, serve(t, h, http.MethodGet, "/theme-boot.js")); strings.Contains(got, "Q2VY") {
		t.Errorf("another file carries the token: %q", got)
	}
	// A new run has a new token, so its index has a new ETag and a browser
	// that kept the old page fetches the new one.
	other := handler(slotted(), "AAAAAAAAAAAAAAAAAAAAAAAAAA")
	if a, b := serve(t, h, http.MethodGet, "/").Header.Get("ETag"), serve(t, other, http.MethodGet, "/").Header.Get("ETag"); a == b {
		t.Errorf("two tokens give the same ETag %s", a)
	}
}

func TestWithoutATokenTheIndexIsUnchanged(t *testing.T) {
	if got := body(t, serve(t, handler(slotted(), ""), http.MethodGet, "/")); got != withSlot {
		t.Errorf("GET / = %q, want the index as built", got)
	}
}

func TestATokenNeedsItsSlotAndASafeSpelling(t *testing.T) {
	for name, tc := range map[string]struct {
		fsys  fstest.MapFS
		token string
	}{
		"no slot":       {build, "Q2VYHBRK7TZ3M5XWJ4DNPAFLC6"},
		"two slots":     {fstest.MapFS{"index.html": {Data: []byte(withSlot + withSlot)}}, "Q2VYHBRK7TZ3M5XWJ4DNPAFLC6"},
		"a quote":       {slotted(), `Q2VYHBRK7TZ3M5"><script>`},
		"too short":     {slotted(), "Q2VY"},
		"a space":       {slotted(), "Q2VYHBRK7TZ3M5 XWJ4DNPAFLC6"},
		"not ASCII":     {slotted(), "Q2VYHBRK7TZ3M5XWJ4DNPAFLCé"},
		"a line break":  {slotted(), "Q2VYHBRK7TZ3M5XWJ4DNPAFL\n6"},
		"an ampersand":  {slotted(), "Q2VYHBRK7TZ3M5XWJ4DNPAF&amp;"},
		"another slash": {slotted(), "Q2VYHBRK7TZ3M5XWJ4DNPAF/../"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("handler accepted it")
				}
			}()
			handler(tc.fsys, tc.token)
		})
	}
}

func TestTheEmbeddedIndexHasOneTokenSlot(t *testing.T) {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		t.Fatal(err)
	}
	page, err := fs.ReadFile(sub, indexName)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(page), tokenSlot); n != 1 {
		t.Fatalf("the embedded index.html holds %q %d times, want once", tokenSlot, n)
	}
	h := Handler("Q2VYHBRK7TZ3M5XWJ4DNPAFLC6")
	if got := body(t, serve(t, h, http.MethodGet, "/")); !strings.Contains(got, `<meta name="ometsuke-token" content="Q2VYHBRK7TZ3M5XWJ4DNPAFLC6"`) {
		t.Errorf("the embedded index does not carry the token:\n%s", got)
	}
}
