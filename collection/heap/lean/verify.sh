#!/usr/bin/env bash
# Copyright 2026 The Go Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# verify.sh checks the Lean 4 model of the heap package by building the
# Lake project in this script's directory.
#
# Usage: verify.sh [lake build arguments ...]
#
# Warnings are treated as errors, so a proof containing "sorry" fails.
# Set LAKE to use a particular lake binary. The Lean version this project
# was developed with is recorded in the lean-toolchain file.
#
# The exit status is zero only if every file checks.

set -euo pipefail

dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

lake=${LAKE:-}
if [[ -z $lake ]]; then
  if command -v lake >/dev/null; then
    lake=lake
  elif [[ -x $HOME/.local/bin/lake ]]; then
    lake=$HOME/.local/bin/lake
  else
    echo "verify.sh: lake not found; install Lean 4 or set LAKE" >&2
    exit 2
  fi
fi

cd "$dir"
exec "$lake" build --wfail "$@"
