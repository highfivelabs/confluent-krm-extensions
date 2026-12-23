#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Regenerate types.yaml, config/crds and zz_generated.report.md from the
# pinned specs. RUNTIME is a krm-rest-runtime checkout (default: ../krm-rest-runtime).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd) root=$(cd "$here/../.." && pwd)
"$here/fetch-specs.sh"
runtime=${RUNTIME:-$root/../krm-rest-runtime}
# Keep the API-only selection patch local until the shared generator supports it.
# Patch a temporary copy so regeneration never modifies the runtime checkout.
generator=$(mktemp -d)
trap 'rm -rf "$generator"' EXIT
cp -R "$runtime/gen" "$generator/gen"
patch --batch --fuzz=0 -s -d "$generator" -p1 < "$here/api-resources.patch"
python3 "$generator/gen/krmgen.py" "$here/vendor.yaml" "$root"
python3 "$runtime/gen/examples.py" "$root"
python3 "$here/rbac.py" "$root"
