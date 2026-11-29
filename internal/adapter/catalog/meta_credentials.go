package catalog

var metaCredentials = map[string]policyInfo{
	"cloud-credentials-read":   {"Cloud & CLI credentials", "credentials", "Observes reads of AWS, GCP, kubeconfig, Docker and .netrc credential files across user directories."},
	"cred-browser-wallets":     {"Browser credential stores and wallets", "credentials", "Observes reads of browser password databases, cookies and local cryptocurrency wallet files."},
	"cred-ci-runner-secrets":   {"CI/CD runner secret stores", "credentials", "Observes reads of GitHub CLI, Jenkins, GitLab Runner and CI worker secret directories."},
	"cred-database-configs":    {"Database password and auth files", "credentials", "Observes reads of .pgpass, .my.cnf, pg_hba.conf, redis.conf and mongod.conf."},
	"cred-dotenv-files":        {"Application .env secret files", "credentials", "Observes reads of .env, .env.production, .env.local and .env.staging environment secret files."},
	"cred-env-proc-read":       {"Process environment harvesting (/proc/*/environ)", "credentials", "Observes reads of /proc/<pid>/environ files used to harvest API keys and tokens from sibling processes."},
	"cred-etcd-pki-access":     {"Kubernetes PKI and etcd data", "credentials", "Observes reads of /etc/kubernetes/pki, /var/lib/etcd and /etc/etcd containing cluster root secrets."},
	"cred-git-credentials":     {"Developer registry and Git tokens", "credentials", "Observes reads of .git-credentials, .npmrc, .pypirc and RubyGems credential files."},
	"cred-gnupg-keyring":       {"GnuPG private keyring access", "credentials", "Observes reads of GPG private keyrings and trust databases (secring.gpg, pubring.kbx, trustdb.gpg)."},
	"cred-pam-passwd-read":     {"Kerberos, LDAP and Samba auth files", "credentials", "Observes reads of /etc/krb5.keytab, /etc/security/opasswd, /etc/openldap/slapd.conf and /etc/samba/smb.conf."},
	"cred-shell-history-read":  {"Shell and database history reconnaissance", "credentials", "Observes reads of bash, zsh, MySQL and PostgreSQL command history files for leaked credentials."},
	"cred-ssh-private-keys":    {"SSH private key harvesting", "credentials", "Observes opens of SSH private keys (id_rsa, id_ed25519, id_ecdsa, id_dsa) across any user home directory."},
	"cred-tls-private-keys":    {"TLS server private key access", "credentials", "Observes opens under /etc/ssl/private, /etc/letsencrypt/live and /etc/pki/tls/private."},
	"cred-vault-consul-tokens": {"Vault and Consul secret tokens", "credentials", "Observes reads of .vault-token, vault.hcl, consul.hcl, secrets.yaml and secrets.json."},
	"credential-theft":         {"Credential file access", "credentials", "Observes reads of /etc/shadow, /etc/gshadow, root SSH keys and Kubernetes service account tokens."},
	"proc-memory-access":       {"Process ptrace attachment", "credentials", "Observes security_ptrace_access_check attach attempts used for memory injection and credential dumping."},
}
