#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Download the vendor's OpenAPI specs at the commits vendor.yaml pins.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p specs
[ -s specs/confluent.yaml ] || curl -fsSL -o specs/confluent.yaml "https://docs.confluent.io/cloud/current/openapi.yaml"
echo "4d79d073584e150898b619c6503f29735a4afd81acc02712681acc33f4b604b3  specs/confluent.yaml" | sha256sum -c --quiet - || { echo "specs/confluent.yaml changed upstream: review, regenerate, and update sha256 in vendor.yaml" >&2; exit 1; }
