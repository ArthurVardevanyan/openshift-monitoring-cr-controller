/*
Copyright 2023.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controllers

import (
	"testing"

	monitoringv1beta1 "github.com/ArthurVardevanyan/openshift-monitoring-cr-controller/api/v1beta1"
	"sigs.k8s.io/yaml"
)

// TestUserSpecNamespacesWithoutLabelEnforcement ensures the new
// namespacesWithoutLabelEnforcement field is serialized into the
// user-workload-monitoring-config config.yaml produced by the reconciler.
func TestUserSpecNamespacesWithoutLabelEnforcement(t *testing.T) {
	spec := monitoringv1beta1.UserSpec{
		NamespacesWithoutLabelEnforcement: []string{"kubevirt-hyperconverged", "rook-ceph"},
	}

	out, err := yaml.Marshal(&spec)
	if err != nil {
		t.Fatalf("unable to marshal UserSpec: %v", err)
	}

	var parsed map[string]interface{}
	if err := yaml.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unable to unmarshal marshaled UserSpec: %v", err)
	}

	value, ok := parsed["namespacesWithoutLabelEnforcement"]
	if !ok {
		t.Fatalf("namespacesWithoutLabelEnforcement missing from marshaled YAML: %s", out)
	}

	namespaces, ok := value.([]interface{})
	if !ok {
		t.Fatalf("namespacesWithoutLabelEnforcement is not a list: %v", value)
	}

	if len(namespaces) != 2 || namespaces[0] != "kubevirt-hyperconverged" || namespaces[1] != "rook-ceph" {
		t.Fatalf("unexpected namespacesWithoutLabelEnforcement value: %v", namespaces)
	}
}

// TestUserSpecNamespacesWithoutLabelEnforcementOmitted ensures the field is
// omitted from the config.yaml when unset, preserving existing behavior.
func TestUserSpecNamespacesWithoutLabelEnforcementOmitted(t *testing.T) {
	spec := monitoringv1beta1.UserSpec{}

	out, err := yaml.Marshal(&spec)
	if err != nil {
		t.Fatalf("unable to marshal UserSpec: %v", err)
	}

	var parsed map[string]interface{}
	if err := yaml.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("unable to unmarshal marshaled UserSpec: %v", err)
	}

	if _, ok := parsed["namespacesWithoutLabelEnforcement"]; ok {
		t.Fatalf("namespacesWithoutLabelEnforcement should be omitted when unset: %s", out)
	}
}
