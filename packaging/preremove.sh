#!/bin/sh
# Runs before a removal (deb: `remove`, rpm: 0) and before an upgrade, which must not stop the
# service. The settings, the data directory and the user stay.
set -e
case "$1" in
  remove | 0)
    if [ -d /run/systemd/system ]; then
      systemctl disable --now sphericon.service
    fi
    ;;
esac
