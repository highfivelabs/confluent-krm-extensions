// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	apifake "github.com/highfivelabs/krm-rest-runtime/fake"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
)

// Confluent returns only target.kind for a webhook. A URL change must be
// applied once and tracked by its digest (HFL-675).
func TestWebhookIntegrationWriteOnlyURL(t *testing.T) {
	f, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	var k *descriptor.Kind
	for i := range f.Kinds {
		if f.Kinds[i].Kind == "NotificationsIntegration" {
			k = &f.Kinds[i]
		}
	}
	if k == nil {
		t.Fatal("NotificationsIntegration not in types.yaml")
	}
	// The fake omits target.url even if generation drops the override.
	apiKind := *k
	apiKind.WriteOnly = []string{"target.url"}
	api := apifake.New(&descriptor.File{Kinds: []descriptor.Kind{apiKind}})
	srv := httptest.NewServer(api)
	defer srv.Close()

	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(k.GVK(), meta.RESTScopeNamespace)
	mapper.Add(f.ConnectionGVK(), meta.RESTScopeNamespace)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("Secret"), meta.RESTScopeNamespace)
	creds := map[string][]byte{}
	for _, key := range Vendor.CredentialKeys {
		creds[key] = []byte("test")
	}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "team-a", Name: "creds"}, Data: creds}
	conn := &unstructured.Unstructured{}
	conn.SetGroupVersionKind(f.ConnectionGVK())
	conn.SetNamespace("team-a")
	conn.SetName("default")
	_ = unstructured.SetNestedField(conn.Object, srv.URL, "spec", "baseURL")
	_ = unstructured.SetNestedField(conn.Object, "creds", "spec", "secretRef", "name")
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(k.GVK())
	obj.SetNamespace("team-a")
	obj.SetName("hook")
	const originalURL = "https://example.com/hook"
	const updatedURL = "https://example.com/new-hook"
	obj.Object["spec"] = map[string]any{"display_name": "hook", "target": map[string]any{"kind": "Webhook", "url": originalURL}}
	c := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(secret, conn, obj).WithStatusSubresource(obj).Build()
	r := &reconciler.Reconciler{Client: c, Kind: k, Vendor: Vendor, Connection: f.ConnectionGVK(), Kinds: reconciler.KindsByName(f)}
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "team-a", Name: "hook"}}

	ctx := context.Background()
	reconcile := func(wantReason, wantURL string) (*unstructured.Unstructured, string) {
		t.Helper()
		if _, err := r.Reconcile(ctx, req); err != nil {
			t.Fatalf("reconcile for %s: %v", wantReason, err)
		}
		got := &unstructured.Unstructured{}
		got.SetGroupVersionKind(k.GVK())
		if err := c.Get(ctx, req.NamespacedName, got); err != nil {
			t.Fatal(err)
		}
		conds, _, _ := unstructured.NestedSlice(got.Object, "status", "conditions")
		if len(conds) == 0 {
			t.Fatal("no status conditions")
		}
		cond, _ := conds[0].(map[string]any)
		if cond["status"] != "True" || cond["reason"] != wantReason {
			t.Fatalf("Ready %v %v (%v), want True %s", cond["status"], cond["reason"], cond["message"], wantReason)
		}
		if _, found, err := unstructured.NestedFieldNoCopy(got.Object, "status", "atProvider", "target", "url"); err != nil || found {
			t.Fatalf("unexpected status.atProvider.target.url: found=%v, err=%v", found, err)
		}
		hash, _, _ := unstructured.NestedString(got.Object, "status", "appliedHash")
		if hash == "" {
			t.Fatal("status.appliedHash is empty")
		}
		id, _, _ := unstructured.NestedString(got.Object, "status", "id")
		stored, _ := api.Get(strings.Replace(k.Read.Path, "{id}", id, 1))
		url, _, _ := unstructured.NestedString(stored, "target", "url")
		if url != wantURL {
			t.Fatalf("fake API stored URL %q, want %q", url, wantURL)
		}
		return got, hash
	}

	_, createdHash := reconcile("Created", originalURL)
	current, unchangedHash := reconcile("Unchanged", originalURL)
	if unchangedHash != createdHash {
		t.Fatal("applied hash changed on the first unchanged reconcile")
	}
	if err := unstructured.SetNestedField(current.Object, updatedURL, "spec", "target", "url"); err != nil {
		t.Fatal(err)
	}
	if err := c.Update(ctx, current); err != nil {
		t.Fatal(err)
	}
	_, updatedHash := reconcile("Updated", updatedURL)
	if updatedHash == createdHash {
		t.Fatal("applied hash stayed the same after changing the URL")
	}
	if _, unchangedHash := reconcile("Unchanged", updatedURL); unchangedHash != updatedHash {
		t.Fatal("applied hash changed on an unchanged reconcile after the update")
	}

	srv.Close() // Wait for all handlers before inspecting the fake API's call counts.
	callsByMethod := map[string]int{}
	for call, count := range api.Calls {
		method, _, _ := strings.Cut(call, " ")
		callsByMethod[method] += count
	}
	for _, method := range []string{k.Create.Method, k.Update.Method} {
		if n := callsByMethod[method]; n != 1 {
			t.Fatalf("%s called %d times, want 1", method, n)
		}
	}
}
