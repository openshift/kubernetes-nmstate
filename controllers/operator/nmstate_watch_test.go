/*
Copyright The Kubernetes NMState Authors.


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

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"

	"github.com/nmstate/kubernetes-nmstate/api/shared"
	nmstatev1 "github.com/nmstate/kubernetes-nmstate/api/v1"
)

func TestNMStateUpdateRequiresReconcile(t *testing.T) {
	before := &nmstatev1.NMState{
		ObjectMeta: metav1.ObjectMeta{Generation: 1, ResourceVersion: "10"},
	}
	before.Status.Conditions.Set(shared.NmstateConditionAvailable, corev1.ConditionTrue,
		shared.NmstateSuccessfullyDeployed, "All components are ready")

	tests := []struct {
		name   string
		update func(*nmstatev1.NMState)
		want   bool
	}{
		{"heartbeat only", func(obj *nmstatev1.NMState) {
			obj.Status.Conditions[0].LastHeartbeatTime = metav1.NewTime(
				obj.Status.Conditions[0].LastHeartbeatTime.AddDate(0, 0, 1))
		}, false},
		{"new generation", func(obj *nmstatev1.NMState) { obj.Generation++ }, true},
		{"annotation change", func(obj *nmstatev1.NMState) {
			obj.Annotations = map[string]string{"test": "changed"}
		}, true},
		{"label change", func(obj *nmstatev1.NMState) {
			obj.Labels = map[string]string{"test": "changed"}
		}, true},
		{"deletion begins", func(obj *nmstatev1.NMState) {
			now := metav1.Now()
			obj.DeletionTimestamp = &now
		}, true},
		{"finalizer change", func(obj *nmstatev1.NMState) {
			obj.Finalizers = []string{"example.com/test"}
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			after := before.DeepCopy()
			after.ResourceVersion = "11"
			tt.update(after)
			if got := nmstateUpdateRequiresReconcile(event.UpdateEvent{ObjectOld: before, ObjectNew: after}); got != tt.want {
				t.Errorf("update enqueues reconcile = %t, want %t", got, tt.want)
			}
		})
	}
}
