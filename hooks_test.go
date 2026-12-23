// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// What a connector's or a link's write sends, after a read answered now.
func TestSettingsAreSentWithTheSecretOnes(t *testing.T) {
	for _, c := range []struct{ name, kind, method, spec, now, sent, fails string }{
		{"a connector's, as one map", "Connector", http.MethodPut,
			`{"config":{"connector.class":"GcsSink"},"secret_config":"{\"kafka.api.secret\":\"s\"}"}`, `{}`,
			`{"name":"orders","connector.class":"GcsSink","kafka.api.secret":"s"}`, ""},
		{"a connector's own name for its class", "UsmConnector", http.MethodPut,
			`{"config":{"connector.class":"X","name":"other"}}`, `{}`, `{"name":"other","connector.class":"X"}`, ""},
		{"a setting given twice", "Connector", http.MethodPut,
			`{"config":{"kafka.api.key":"a"},"secret_config":"{\"kafka.api.key\":\"b\"}"}`, `{}`, "", "kafka.api.key is in spec.config too"},
		{"a secret that is not a map", "Connector", http.MethodPut,
			`{"config":{},"secret_config":"hunter2"}`, `{}`, "", "spec.secret_config is not a JSON object of strings"},
		{"a secret that holds a number", "KafkaClusterLink", http.MethodPut,
			`{"secret_configs":"{\"pin\":4711}"}`, `{}`, "", "spec.secret_configs is not a JSON object of strings"},
		{"a new link, with its settings", "KafkaClusterLink", http.MethodPost,
			`{"source_cluster_id":"lkc-1","configs":[{"name":"a","value":"1"}],"secret_configs":"{\"sasl.jaas.config\":\"s\"}"}`, `{}`,
			`{"source_cluster_id":"lkc-1","configs":[{"name":"a","value":"1"},{"name":"sasl.jaas.config","value":"s"}]}`, ""},
		{"a new link with none", "KafkaClusterLink", http.MethodPost, `{"source_cluster_id":"lkc-1"}`, `{}`, `{"source_cluster_id":"lkc-1"}`, ""},
		{"a link's changed settings", "KafkaClusterLink", http.MethodPut,
			`{"source_cluster_id":"lkc-1","configs":[{"name":"a","value":"2"}]}`, `{"source_cluster_id":"lkc-1"}`,
			`{"data":[{"name":"a","value":"2"}]}`, ""},
		{"a link to another cluster", "KafkaClusterLink", http.MethodPut,
			`{"source_cluster_id":"lkc-2","configs":[{"name":"a","value":"2"}]}`, `{"source_cluster_id":"lkc-1"}`, "", "spec.source_cluster_id differs from the API, and is fixed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var sent map[string]any
			_, err := exchanged(t, c.kind, decode(t, c.spec), c.method, c.now, &sent)
			if c.fails != "" {
				if err == nil || !strings.Contains(err.Error(), c.fails) {
					t.Fatalf("error %v, want %q", err, c.fails)
				}
				if strings.Contains(err.Error(), "hunter2") || strings.Contains(err.Error(), "4711") {
					t.Errorf("the error shows the secret: %v", err)
				}
				if sent != nil {
					t.Errorf("sent %v", sent)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := decode(t, c.sent); !reflect.DeepEqual(sent, want) {
				t.Errorf("sent %v, want %v", sent, want)
			}
		})
	}
}

// A masked secret is not a difference; any other setting is.
func TestConnectorAnswers(t *testing.T) {
	const answer = `{"name":"orders","type":"sink","tasks":[],"config":{"cloud.provider":"aws","connector.class":"GcsSink","tasks.max":"1","kafka.api.secret":"****************"}}`
	for spec, drift := range map[string]string{
		`{"config":{"connector.class":"GcsSink","tasks.max":"1"}}`:                 "",
		`{"config":{"connector.class":"GcsSink","kafka.api.secret":"s"}}`:          "",
		`{"config":{"connector.class":"GcsSink","tasks.max":"2"}}`:                 "config.tasks.max",
		`{"config":{"connector.class":"GcsSink","topics":"orders"}}`:               "config.topics",
		`{"config":{"connector.class":"GcsSink"},"secret_config":"{\"a\":\"b\"}"}`: "",
	} {
		body := decode(t, spec)
		got, err := exchanged(t, "Connector", body, http.MethodGet, answer, nil)
		if err != nil {
			t.Fatal(err)
		}
		skip := func(f string) bool { return f == "secret_config" }
		if text, _ := json.Marshal(got); strings.Contains(string(text), `"s"`) {
			t.Errorf("the answer, which goes in the status, shows the secret: %s", text)
		}
		if d := reconciler.Drift(body, got, skip); d != drift {
			t.Errorf("%s: drift %q, want %q", spec, d, drift)
		}
	}
}

// exchanged is what a kind's hooks make of a read that is answered now and,
// for another method, of the write of spec after it.
func exchanged(t *testing.T, kind string, spec map[string]any, method, now string, sent *map[string]any) (map[string]any, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if len(data) > 0 {
			*sent = decode(t, string(data))
		}
		_, _ = io.WriteString(w, now)
	}))
	defer srv.Close()
	api := rest.New(Vendor, srv.URL, map[string]string{"apiKey": "k", "apiSecret": "s"})
	for _, hook := range Hooks[kind] {
		if err := hook(t.Context(), api, &descriptor.Kind{Kind: kind}, map[string]string{"connector_name": "orders"}, spec); err != nil {
			return nil, err
		}
	}
	resp, err := api.Do(t.Context(), http.MethodGet, "/object", nil)
	if err == nil && method != http.MethodGet {
		resp, err = api.Do(t.Context(), method, "/object", spec)
	}
	got, _ := resp.(map[string]any)
	return got, err
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("%s: %v", s, err)
	}
	return m
}
