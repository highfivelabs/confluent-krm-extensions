#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Download the vendor's OpenAPI specs at the commits vendor.yaml pins.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p specs
[ -s specs/confluent.yaml ] || curl -fsSL -o specs/confluent.yaml "https://docs.confluent.io/cloud/current/openapi.yaml"
echo "57b21a7c19cecf30cc7d267369a14a112c866f1eaaf178ca4e0e1ead6bfba422  specs/confluent.yaml" | sha256sum -c --quiet - || { echo "specs/confluent.yaml changed upstream: review, regenerate, and update sha256 in vendor.yaml" >&2; exit 1; }
