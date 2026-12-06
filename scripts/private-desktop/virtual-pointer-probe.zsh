#!/usr/bin/env zsh
set -euo pipefail

ROOT=${0:A:h:h:h}
tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/omagen-virtual-pointer.XXXXXXXX")
trap 'rm -rf -- "$tmpdir"' EXIT
cc -std=c11 -Wall -Wextra -Werror \
  "$ROOT/scripts/private-desktop/virtual_pointer_probe.c" \
  $(pkg-config --cflags --libs wayland-client) \
  -o "$tmpdir/virtual-pointer-probe"
"$tmpdir/virtual-pointer-probe" "$@"
