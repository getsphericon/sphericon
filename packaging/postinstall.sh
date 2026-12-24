#!/bin/sh
# Runs after an install and after an upgrade of the package, on deb and on rpm.
set -e
systemd-sysusers sphericon.conf
# The settings can hold a password: root writes them, the service's user reads them.
chown root:sphericon /etc/sphericon/env
chmod 640 /etc/sphericon/env
# Not in a container or an image build, where no systemd runs.
if [ -d /run/systemd/system ]; then
  systemctl daemon-reload
  # Restarts it when it runs, so an upgrade takes effect; a first install is started by the operator.
  systemctl try-restart sphericon.service
fi
