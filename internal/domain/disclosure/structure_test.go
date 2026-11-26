package disclosure_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestStructuredCredentials(t *testing.T) {
	for _, input := range []string{
		`app "--password=correct horse CANARY" keep`,
		`env -e "MYSQL_ROOT_PASSWORD=correct horse CANARY" keep`,
		`app --password="not closed CANARY`,
		`app --password=a"b CANARY"d next`,
		`curl -H "Authorization: Digest username="u", realm="My Realm", nonce="CANARY"" next`,
		`-d {\"password\":\"head\\\"tailCANARY\"}`,
		`sh -c "curl -u "me:some words CANARY" localhost"`,
		`sh -c "mysql -passCANARY db"`,
		`(mysql -pCANARY db)`, `true;curl -ume:CANARY local`, `true&&curl -ume:CANARY local`,
		`mysql -pCANARYpassword=foo db`,
		`"' openssl enc -pass pass:CANARY '"`,
		`--secret= --password CANARY`,
		`-d {\"password\":\"headCANARY\\\"`,
		`--password=CANARY-Authorization: Basic abc`, `--password=CANARY-Authorization: Bearer`,
		`Authorization: Digest username="u", realm="My Realm", nonce="N", response="CANARY"`,
		`curl -H "Proxy-Authorization: Digest username=u, realm='My Realm', nonce=CANARY" keep`,
		`Authorization: Odd first second CANARY`,
		`/bin/sh -c "mysql -uroot -pCANARY db"`,
		`/bin/bash -c "(mysqldump -pCANARY db) | cat"`,
		`dash -c "echo hi;curl -u 'me:two words CANARY' localhost"`,
		`sh -c "echo hi&&curl -ume:CANARY localhost"`,
		`sh -c "true|curl --user=me:CANARY localhost"`,
		`redis-cli -a CANARY`, `sshpass -p CANARY`, `curl -ume:CANARY`,
		`openssl enc -pass "pass:some words CANARY"`, `mysql "-ptwo words CANARY"`,
		`gpg --passphrase CANARY`, `keytool -storepass CANARY`, `app -password CANARY`,
		`MYSQL_PWD=CANARY`, `ALTER ROLE app WITH PASSWORD 'CANARY'`,
		`Cookie: session=good; another=CANARY`, `{"password": ["first",{"nested":"CANARY"}]}`,
		`{'password': 'CANARY'}`, `--api_key CANARY`, `--access_key CANARY`, `--private_key CANARY`,
		`--password = CANARY`, `PASSWORD = CANARY`,
		`mongodb://u:first@CANARY@h/db`, `postgres://u:first/CANARY@h/db`,
	} {
		t.Run(input, func(t *testing.T) {
			got, count := disclosure.Redact(input)
			if strings.Contains(got, "CANARY") || count == 0 {
				t.Fatalf("credential survived in %q", got)
			}
			if again, n := disclosure.Redact(got); again != got || n != 0 {
				t.Fatalf("second redaction of %q = %q (%d more)", got, again, n)
			}
		})
	}
}

func TestQuotedArgumentBoundary(t *testing.T) {
	for in, want := range map[string]string{
		`app "--password=correct horse" keep`:                                  `app "--password=[redacted]" keep`,
		`curl -H "Authorization: Custom abc def" keep`:                         `curl -H "Authorization: [redacted]" keep`,
		"Authorization: Digest user=x, realm=\"Test Realm\", response=q\nnext": "Authorization: Digest [redacted]\nnext",
		`sh -c "mysql -ptest db; mkdir -pv /tmp"`:                              `sh -c "mysql -p[redacted] db; mkdir -pv /tmp"`,
	} {
		if got, _ := disclosure.Redact(in); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestCapInsideQuotedCredential(t *testing.T) {
	args := "--token=" + strings.Repeat("x", 3990) + ` --password "correct horse CANARY ` + strings.Repeat("word ", 100) + `" keep`
	d := disclosure.NewDocument("lab", web, []ledger.Entry{exec(t, 0, "/bin/app", args)}, disclosure.Default, never)
	if strings.Contains(d.Text(), "CANARY") || !strings.HasSuffix(d.Lines[0].Text, "…[cut]") {
		t.Errorf("capped line = %q", d.Lines[0].Text)
	}
}

func TestSkippedSecretNamesAreLinear(t *testing.T) {
	for _, prefix := range []string{"PASSWORD_FILE=", ",password_file:", "a,token_file="} {
		input := strings.Repeat(prefix, 6000) + "password=CANARY"
		start := time.Now()
		got, _ := disclosure.Redact(input)
		if strings.Contains(got, "CANARY") || time.Since(start) > 3*time.Second {
			t.Errorf("repeated %q took %s, redacted=%t", prefix, time.Since(start), !strings.Contains(got, "CANARY"))
		}
	}
}
