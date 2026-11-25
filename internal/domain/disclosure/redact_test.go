package disclosure_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

func TestRedacts(t *testing.T) {
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"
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
		{"a private key over three lines", "key=-x\n-----BEGIN RSA PRIVATE KEY-----\nMIIEow\n-----END RSA PRIVATE KEY-----\ntail", "key=-x\n[redacted]\ntail", 1},
		{"a private key that never ends", "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1r", "[redacted]", 1},
		{"two secrets count 2", "u --password=a --token b", "u --password=[redacted] --token [redacted]", 2},
		{"a flag joined by = alone", "--token=abc", "--token=[redacted]", 1},
		{"a text of only a secret", "ghp_" + strings.Repeat("z", 40), "[redacted]", 1},
		{"a secret inside another value", "mount -o username=bob,password=hunter2 //srv/x /mnt", "mount -o username=bob,password=[redacted] //srv/x /mnt", 1},
		{"a secret inside a quoted value", `env OPTS="a b API_KEY=k1" run`, `env OPTS="a b API_KEY=[redacted]" run`, 1},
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
