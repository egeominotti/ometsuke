#!/usr/bin/env sh
set -eu
if ! id -u ometsuke >/dev/null 2>&1; then
  useradd --system --home-dir /var/lib/ometsuke --shell /usr/sbin/nologin ometsuke 2>/dev/null || \
    adduser --system --home /var/lib/ometsuke --shell /sbin/nologin --group ometsuke 2>/dev/null || true
fi
