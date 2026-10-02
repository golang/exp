#!/usr/bin/env bash
# Copyright 2026 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# verify.sh runs the Dafny verifier on the Dafny model of the heap package.
#
# Usage: verify.sh [file.dfy ...]
#
# With no arguments, it verifies every .dfy file in this script's directory.
# Additional options can be passed to "dafny verify" via the DAFNY_FLAGS
# environment variable. Set DAFNY to use a particular dafny binary.
#
# The exit status is zero only if every file verifies.

set -euo pipefail

dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

dafny=${DAFNY:-}
if [[ -z $dafny ]]; then
  if command -v dafny >/dev/null; then
    dafny=dafny
  elif [[ -x $HOME/.local/bin/dafny ]]; then
    dafny=$HOME/.local/bin/dafny
  else
    echo "verify.sh: dafny not found; install it or set DAFNY" >&2
    exit 2
  fi
fi

files=("$@")
if [[ ${#files[@]} -eq 0 ]]; then
  shopt -s nullglob
  files=("$dir"/*.dfy)
  if [[ ${#files[@]} -eq 0 ]]; then
    echo "verify.sh: no .dfy files in $dir" >&2
    exit 2
  fi
fi

# shellcheck disable=SC2086 # DAFNY_FLAGS is intentionally word-split.
exec "$dafny" verify ${DAFNY_FLAGS:-} "${files[@]}"
