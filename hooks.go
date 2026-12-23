// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Hooks are what types.yaml cannot say about a kind.
var Hooks = map[string][]reconciler.Hook{
	"Connector":        {connectorConfig},
	"UsmConnector":     {connectorConfig},
	"KafkaClusterLink": {linkConfigs},
}

// connectorConfig sends a connector's settings as the API takes them: one
// bare map of spec.config and what spec.secret_config holds. It reads back
// each secret one as asterisks, which says nothing of its value: one that is
// in spec.config is taken as unchanged, or the connector would be written,
// and restarted, at every sync.
func connectorConfig(_ context.Context, api *rest.Client, _ *descriptor.Kind, params map[string]string, body map[string]any) error {
	config, _ := body["config"].(map[string]any)
	if config == nil {
		config = map[string]any{}
		body["config"] = config
	}
	// Write-only in types.yaml, and always there: a changed spec is then
	// written even where nothing differs, so a setting taken out of it goes.
	if _, ok := config["name"]; !ok {
		config["name"] = params["connector_name"]
	}
	whole := map[string]any{}
	for k, v := range config {
		whole[k] = v
	}
	var secret []string
	if err := addSecrets(body, "secret_config", func(name, value string) error {
		if _, twice := config[name]; twice {
			return fmt.Errorf("%s is in spec.config too", name)
		}
		whole[name] = value
		secret = append(secret, name)
		return nil
	}); err != nil {
		return err
	}
	through(api, func(*http.Request) (any, error) { return whole, nil }, func(answer map[string]any) {
		read, _ := answer["config"].(map[string]any)
		// The API hides those it knows to be secret. A custom connector's
		// plugin says which are, and can have left one out.
		for _, name := range secret {
			if _, ok := read[name]; ok {
				read[name] = "****"
			}
		}
		for k := range config {
			// Compared as it is read, and never the other way: the answer
			// goes in the status.
			if s, _ := read[k].(string); s != "" && strings.Trim(s, "*") == "" {
				config[k] = s
			}
		}
	})
	return nil
}

// linkConfigs sends a cluster link's settings, those of spec.secret_configs
// among them: with the link when it is made, and alone to change them.
func linkConfigs(_ context.Context, api *rest.Client, _ *descriptor.Kind, _ map[string]string, body map[string]any) error {
	configs, _ := body["configs"].([]any)
	all := slices.Clone(configs)
	if err := addSecrets(body, "secret_configs", func(name, value string) error {
		if slices.ContainsFunc(configs, func(c any) bool { m, _ := c.(map[string]any); return m["name"] == name }) {
			return fmt.Errorf("%s is in spec.configs too", name)
		}
		all = append(all, map[string]any{"name": name, "value": value})
		return nil
	}); err != nil {
		return err
	}
	if len(all) == 0 {
		// Nothing to alter, and the API refuses a change of no settings.
		delete(body, "configs")
		delete(body, "secret_configs")
	}
	link := map[string]any{}
	for k, v := range body {
		if k != "configs" && k != "secret_configs" {
			link[k] = v
		}
	}
	if len(all) > 0 {
		link["configs"] = all
	}
	var now map[string]any
	through(api, func(r *http.Request) (any, error) {
		if r.Method == http.MethodPost {
			return link, nil
		}
		for _, f := range []string{"source_cluster_id", "destination_cluster_id", "remote_cluster_id"} {
			if want, ok := body[f]; ok && now[f] != want {
				return nil, fmt.Errorf("spec.%s differs from the API, and is fixed: delete the object and make another", f)
			}
		}
		return map[string]any{"data": all}, nil
	}, func(answer map[string]any) { now = answer })
	return nil
}

// addSecrets gives add each setting of body's field, the text of a JSON
// object of strings that came from a Secret.
func addSecrets(body map[string]any, field string, add func(name, value string) error) error {
	text, _ := body[field].(string)
	if text == "" {
		return nil
	}
	var secrets map[string]string
	if json.Unmarshal([]byte(text), &secrets) != nil {
		// Not the decoder's error, which can quote the value.
		return fmt.Errorf("spec.%s is not a JSON object of strings", field)
	}
	for name, value := range secrets {
		if err := add(name, value); err != nil {
			return fmt.Errorf("spec.%s: %w", field, err)
		}
	}
	return nil
}

// through makes a sync's writes send what send gives, and its reads answer
// what answer makes of them. A hook is given a client of its own each time.
func through(api *rest.Client, send func(*http.Request) (any, error), answer func(map[string]any)) {
	client := *api.HTTP
	next := client.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	client.Transport = &rewriter{next: next, send: send, answer: answer, max: api.Policy.MaxResponse()}
	api.HTTP = &client
}

type rewriter struct {
	next   http.RoundTripper
	send   func(*http.Request) (any, error)
	answer func(map[string]any)
	max    int64
}

func (t *rewriter) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPost || req.Method == http.MethodPut {
		body, err := t.send(req)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		if req.Body != nil {
			_ = req.Body.Close()
		}
		req = req.Clone(req.Context())
		req.Body = io.NopCloser(bytes.NewReader(data))
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil }
		req.ContentLength = int64(len(data))
		req.Header.Del("Content-Length")
	}
	resp, err := t.next.RoundTrip(req)
	if err != nil || t.answer == nil || req.Method == http.MethodDelete || resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, t.max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > t.max {
		return nil, rest.ErrResponseTooLarge
	}
	if len(bytes.TrimSpace(data)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		var object map[string]any
		if dec.Decode(&object) != nil || object == nil {
			return nil, errors.New("the API's answer is not a JSON object")
		}
		t.answer(object)
		if data, err = json.Marshal(object); err != nil {
			return nil, err
		}
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	resp.ContentLength = int64(len(data))
	resp.Header.Del("Content-Length")
	return resp, nil
}
