// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"maps"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/kindtest"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
)

// Every kind, against the fake API built from types.yaml: create, update,
// drift repair, delete. It proves the descriptors and the controller agree;
// it does not prove Confluent Cloud's API behaves as the descriptors say.
func TestEveryKindOnFake(t *testing.T) {
	kindtest.EveryKind(t, Types, Vendor, fakeHooks)
}

// fakeHooks leaves out the hooks whose requests the fake API cannot answer
// as Confluent does: it keeps a body as the object, where a connector's bare
// settings are answered as config. hooks_test.go tests them.
var fakeHooks = func() map[string][]reconciler.Hook {
	hooks := maps.Clone(Hooks)
	for _, kind := range []string{"Connector", "UsmConnector", "KafkaClusterLink"} {
		delete(hooks, kind)
	}
	return hooks
}()
