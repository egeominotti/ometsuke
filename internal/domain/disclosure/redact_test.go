package disclosure_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

func TestRedacts(t *testing.T) {
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"
	alertID := strings.Repeat("a", 64)
	tests := []struct {
		name, in, want string
		count          int
	}{
		{"a password flag joined by =", "mysql --password=hunter2 -u root", "mysql --password=[redacted] -u root", 1},
		{"a token flag joined by a space", "deploy --token abc123", "deploy --token [redacted]", 1},
		{"the other flags", "x --passwd p --secret s --api-key k --access-key a --auth u", "x --passwd [redacted] --secret [redacted] --api-key [redacted] --access-key [redacted] --auth [redacted]", 5},
		{"an environment variable keeps its name", "AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY ./run", "AWS_SECRET_ACCESS_KEY=[redacted] ./run", 1},
		{"a name in any case", "db_Password=x github_token=y", "db_Password=[redacted] github_token=[redacted]", 2},
		{"a quoted value keeps its quotes", `PGPASSWORD="hunter 2" psql`, `PGPASSWORD="[redacted]" psql`, 1},
		{"NAME: value, a hyphen read as an underscore", "X-Api-Key: 12345 Credential: abc", "X-Api-Key: [redacted] Credential: [redacted]", 2},
		{"a name without a keyword keeps its value", "Content-Type: text/plain USER=root", "Content-Type: text/plain USER=root", 0},
		{"a bearer token", `curl -H "Authorization: Bearer ` + jwt + `" https://x`, `curl -H "Authorization: Bearer [redacted]" https://x`, 1},
		{"a basic credential without a space", "curl -H authorization:Basic dXNlcjpwYXNz", "curl -H authorization:Basic [redacted]", 1},
		{"a URL password", "git clone https://deploy:s3cr3t@git.example/x.git", "git clone https://deploy:[redacted]@git.example/x.git", 1},
		{"an AWS access key", "AKIAIOSFODNN7EXAMPLE", "[redacted]", 1},
		{"a GitHub token", "echo ghp_" + strings.Repeat("a1B2", 9) + " done", "echo [redacted] done", 1},
		{"a Slack token", "notify xoxb-1234-5678-abcdEFGH", "notify [redacted]", 1},
		{"an sk- key", "llm sk-ant-api03-abcdefghijklmnopqrstu", "llm [redacted]", 1},
		{"a TypeSafe key", "jev ts_0123456789abcdef", "jev [redacted]", 1},
		{"a bare JWT", "check " + jwt, "check [redacted]", 1},
		{"a local alert Message-ID", "check <" + alertID + "@ometsuke.localhost> in the relay", "check [redacted] in the relay", 1},
		{"other mailbox references", "<operator@ometsuke.localhost> <" + alertID + "@relay.example>", "<operator@ometsuke.localhost> <" + alertID + "@relay.example>", 0},
		{"a private key over three lines", "key=-x\n-----BEGIN RSA PRIVATE KEY-----\nMIIEow\n-----END RSA PRIVATE KEY-----\ntail", "key=-x\n[redacted]\ntail", 1},
		{"a private key that never ends", "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1r", "[redacted]", 1},
		{"two secrets count 2", "u --password=a --token b", "u --password=[redacted] --token [redacted]", 2},
		{"a flag joined by = alone", "--token=abc", "--token=[redacted]", 1},
		{"a text of only a secret", "ghp_" + strings.Repeat("z", 40), "[redacted]", 1},
		{"a secret inside another value", "mount -o username=bob,password=hunter2 //srv/x /mnt", "mount -o username=bob,password=[redacted] //srv/x /mnt", 1},
		{"a secret inside a quoted value", `env OPTS="a b API_KEY=k1" run`, `env OPTS="a b API_KEY=[redacted] run`, 1},
		// Fix round 1: a quote inside or at the start of an unquoted value.
		{"a quote inside a flag's value", "x --password=it's-a-secret y", "x --password=[redacted] y", 1},
		{"a quote inside a NAME=value", `PASSWORD=ab"cdefgh y`, "PASSWORD=[redacted]", 1},
		{"an opening quote never closed", `x --password="unterminated secret`, "x --password=[redacted]", 1},
		{"a quoted flag value joined by a space", `x --token 'a b'`, `x --token '[redacted]'`, 1},
		// Authorization with any scheme.
		{"Authorization: Token", "curl -H Authorization: Token abc123def", "curl -H Authorization: Token [redacted]", 1},
		{"Authorization: Digest", `Authorization: Digest username="u", realm="r", response="6629fae49393a053"`, "Authorization: Digest [redacted]", 1},
		{"Authorization: ApiKey", "Authorization: ApiKey k-123", "Authorization: ApiKey [redacted]", 1},
		{"Authorization: SSWS", "Authorization: SSWS 00abcdef", "Authorization: SSWS [redacted]", 1},
		{"Authorization: Bot", "Authorization: Bot MTk4NjIy", "Authorization: Bot [redacted]", 1},
		{"Authorization: an unknown scheme is redacted too", "Authorization: Custom xyz789 next", "Authorization: [redacted]", 1},
		{"Authorization: a bare credential", "Authorization: xyz789", "Authorization: [redacted]", 1},
		{"Proxy-Authorization", "Proxy-Authorization: Basic dXNlcjpwYXNz", "Proxy-Authorization: Basic [redacted]", 1},
		{"Authorization=Bearer", "AUTHORIZATION=Bearer abc123", "AUTHORIZATION=Bearer [redacted]", 1},
		// A URL with an empty user.
		{"a URL with an empty user", "redis-cli -u redis://:s3cretpass@cache:6379", "redis-cli -u redis://:[redacted]@cache:6379", 1},
		// Compound flags joined by a space.
		{"--db-password", "app --db-password x1", "app --db-password [redacted]", 1},
		{"--client-secret", "app --client-secret x2", "app --client-secret [redacted]", 1},
		{"--auth-token", "app --auth-token x3", "app --auth-token [redacted]", 1},
		{"--access-token", "app --access-token x4", "app --access-token [redacted]", 1},
		{"--password-stdin is untouched", "docker login --password-stdin -u me", "docker login --password-stdin -u me", 0},
		{"--secret-path is untouched", "app --secret-path /run/s --token-env TOK", "app --secret-path /run/s --token-env TOK", 0},
		{"a skipped flag does not hide the next", "app --token-file --password x5", "app --token-file --password [redacted]", 1},
		// More shapes.
		{"an AWS temporary key", "ASIAIOSFODNN7EXAMPLE", "[redacted]", 1},
		{"a PGP private key block", "k -----BEGIN PGP PRIVATE KEY BLOCK-----\nlQdGBF\n-----END PGP PRIVATE KEY BLOCK----- t", "k [redacted] t", 1},
		{"curl -u user:pass", "curl -u admin:hunter2 https://x", "curl -u admin:[redacted] https://x", 1},
		{"curl --user user:pass", "curl --user=admin:hunter2 https://x", "curl --user=admin:[redacted] https://x", 1},
		{"mysql -pX", "/usr/bin/mysql -uroot -phunter2 db", "/usr/bin/mysql -uroot -p[redacted] db", 1},
		{"-pX outside mysql is untouched", "mkdir -pv /tmp/x; ssh -p22 h", "mkdir -pv /tmp/x; ssh -p22 h", 0},
		{"openssl -pass pass:X", "openssl enc -aes256 -pass pass:hunter2 -in f", "openssl enc -aes256 -pass pass:[redacted] -in f", 1},
		{"openssl -passin pass:X", "openssl pkcs12 -passin pass:a -passout pass:b", "openssl pkcs12 -passin pass:[redacted] -passout pass:[redacted]", 2},
		{"openssl -pass env:VAR is untouched", "openssl enc -pass env:PW", "openssl enc -pass env:PW", 0},
		{"password:x without a space", "login password:hunter2 user:bob", "login password:[redacted] user:bob", 1},
		{"JSON", `curl -d {"user":"bob","password":"hun\"ter2","api_key":"k"}`, `curl -d {"user":"bob","password":"[redacted]","api_key":"[redacted]"}`, 2},
		{"JSON with spaces and a number", `{"token" : 123456, "x": 1}`, `{"token" : [redacted], "x": 1}`, 1},
		{"JSON escaped in a shell argument", `-d {\"secret\":\"s3\"}`, `-d {\"secret\":\"[redacted]\"}`, 1},
		{"PATH is untouched", "PATH=/usr/bin env", "PATH=/usr/bin env", 0},
		{"/etc/passwd is untouched", "cat /etc/passwd", "cat /etc/passwd", 0},
		{"--pass-through is untouched", "rsync --pass-through x", "rsync --pass-through x", 0},
		{"--token-file is untouched", "kubectl --token-file /x", "kubectl --token-file /x", 0},
		{"a short sk- word is untouched", "task-runner sk-short", "task-runner sk-short", 0},
		{"empty", "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, n := disclosure.Redact(tt.in)
			if got != tt.want || n != tt.count {
				t.Errorf("Redact(%q) = %q, %d; want %q, %d", tt.in, got, n, tt.want, tt.count)
			}
		})
	}
}

func TestRedactIsStable(t *testing.T) {
	once, _ := disclosure.Redact("a --password=x b PASSWORD=y Authorization: Bearer z")
	twice, n := disclosure.Redact(once)
	if twice != once || n != 0 {
		t.Errorf("Redact of a redacted text = %q, %d; want it unchanged and 0", twice, n)
	}
}

// TestRedactIsLinear checks that a hostile argument of 100,000 characters,
// shaped to make a search start again and again, is redacted in linear
// time: about 40 ms each without the race detector, 0.5 s with it, where a
// quadratic search would take minutes. The bound is loose so that a slow
// runner does not fail it.
func TestRedactIsLinear(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("a=", 50_000),
		strings.Repeat("token=", 16_000),
		strings.Repeat("--token ", 12_000),
		strings.Repeat("x", 100_000),
	} {
		start := time.Now()
		disclosure.Redact(text)
		if d := time.Since(start); d > 10*time.Second {
			t.Errorf("Redact of %q… took %v", text[:12], d)
		}
	}
}

// plantings are the shapes Redact must catch, with {S} standing for the
// secret.
var plantings = []string{
	"--password={S}", "--password {S}", "--db-password {S}", "--auth-token={S}", "PASSWORD={S}", "db_token: {S}",
	"password:{S}", "Authorization: Bearer {S}", "Authorization: Token {S}", "Authorization: {S}",
	"https://u:{S}@host/x", "redis://:{S}@host", `{"api_key":"{S}"}`, `{\"secret\":\"{S}\"}`, "curl -u me:{S}",
	"mysql -p{S}", "openssl enc -pass pass:{S}", `PGPASSWORD="{S}"`, "--password='{S}'",
}

// FuzzRedactPlanted checks that a secret planted in any of the shapes
// Redact knows never survives, whatever text surrounds it.
func FuzzRedactPlanted(f *testing.F) {
	for i := range plantings {
		f.Add(uint8(i), "hunter2hunter2", "mysql -h db", "-u root")
		f.Add(uint8(i), "Zx9Qw8Er7Ty6", `"'`, "\"'`")
	}
	f.Fuzz(func(t *testing.T, which uint8, secret, before, after string) {
		if len(secret) < 8 || len(secret) > 64 || strings.Trim(secret, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") != "" {
			t.Skip("a secret is 8 to 64 letters and digits")
		}
		if strings.Contains(strings.ToLower(secret), "redacted") {
			t.Skip("the secret would be the redaction mark")
		}
		planted := strings.ReplaceAll(plantings[int(which)%len(plantings)], "{S}", secret)
		text := before + " " + planted + " " + after
		// The secret may also stand in the text around it, which need not
		// be a secret; the planted one must be gone.
		if got, _ := disclosure.Redact(text); strings.Count(got, secret) > strings.Count(before, secret)+strings.Count(after, secret) {
			t.Fatalf("Redact(%q) = %q: the planted secret survived", text, got)
		}
	})
}
