package catalog

var metaPersistence = map[string]policyInfo{
	"ld-preload-tampering":     {"Dynamic linker hijacking", "persistence", "Observes writes to /etc/ld.so.preload and /etc/ld.so.conf* used to inject shared libraries into every process."},
	"pers-apt-dpkg-hooks":      {"Package manager hooks and repos", "persistence", "Observes writes to /etc/apt/apt.conf.d, /etc/apt/sources.list and /etc/yum.repos.d."},
	"pers-hosts-resolv-write":  {"DNS and /etc/hosts hijacking", "persistence", "Observes writes to /etc/hosts, /etc/resolv.conf and /etc/nsswitch.conf."},
	"pers-initd-rc-local":      {"SysV init and vendor systemd units", "persistence", "Observes writes to /etc/init.d, /etc/rc.local, /usr/lib/systemd/system and /lib/systemd/system."},
	"pers-log-tampering":       {"System and audit log tampering", "persistence", "Observes writes to auth.log, syslog, secure, wtmp, btmp and /var/log/audit."},
	"pers-log-unlink":          {"Audit and log file deletion", "persistence", "Observes security_inode_unlink deletions targeting /var/log, /etc/audit and /var/lib/ometsuke."},
	"pers-passwd-shadow-write": {"Local account and sudoers modification", "persistence", "Observes writes to /etc/passwd, /etc/shadow, /etc/group, /etc/gshadow and /etc/sudoers.d."},
	"pers-shell-rc-write":      {"Shell profile persistence writes", "persistence", "Observes writes to .bashrc, .zshrc, .profile, .bash_profile and /etc/bash.bashrc."},
	"pers-ssh-authorized-keys": {"SSH authorized_keys backdooring", "persistence", "Observes writes to authorized_keys, authorized_keys2 and sshd_config files."},
	"pers-udev-rules-write":    {"udev rule persistence", "persistence", "Observes writes to /etc/udev/rules.d and /lib/udev/rules.d used for device-event persistence."},
	"pers-user-cron-write":     {"Cron and anacron persistence", "persistence", "Observes writes to /var/spool/cron, /etc/crontab, /etc/cron.hourly, /etc/cron.daily and /etc/anacrontab."},
	"systemd-persistence":      {"Host persistence file writes", "persistence", "Observes writes to systemd units, cron.d, profile.d, sudoers, sshd_config and PAM configuration."},
}
