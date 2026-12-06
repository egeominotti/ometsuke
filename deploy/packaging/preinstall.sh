#!/usr/bin/env sh
set -eu
if ! getent group ometsuke >/dev/null 2>&1; then
  groupadd --system ometsuke 2>/dev/null || \
    addgroup --system ometsuke 2>/dev/null || true
fi
if ! id -u ometsuke >/dev/null 2>&1; then
  useradd --system --gid ometsuke --home-dir /var/lib/ometsuke --shell /usr/sbin/nologin ometsuke 2>/dev/null || \
    adduser --system --ingroup ometsuke --home /var/lib/ometsuke --shell /sbin/nologin ometsuke 2>/dev/null || true
fi
