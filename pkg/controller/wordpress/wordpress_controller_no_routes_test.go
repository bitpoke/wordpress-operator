/*
Copyright 2018 Pressinfra SRL.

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

package wordpress

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	wordpressv1alpha1 "github.com/bitpoke/wordpress-operator/pkg/apis/wordpress/v1alpha1"
)

func TestReconcileSkipsAndCleansIngressWhenNoRoutes(t *testing.T) {
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{
		corev1.AddToScheme,
		appsv1.AddToScheme,
		batchv1.AddToScheme,
		netv1.AddToScheme,
		wordpressv1alpha1.AddToScheme,
	} {
		if err := add(scheme); err != nil {
			t.Fatalf("failed to add scheme: %v", err)
		}
	}

	wp := &wordpressv1alpha1.Wordpress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "no-routes-site",
			Namespace: "default",
		},
		Spec: wordpressv1alpha1.WordpressSpec{},
	}

	staleIng := &netv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      wp.Name,
			Namespace: wp.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: wordpressv1alpha1.SchemeGroupVersion.String(),
					Kind:       "Wordpress",
					Name:       wp.Name,
				},
			},
		},
	}

	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(wp, staleIng).Build()
	r := &ReconcileWordpress{
		Client:   c,
		scheme:   scheme,
		recorder: record.NewFakeRecorder(10),
	}

	_, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: wp.Name, Namespace: wp.Namespace},
	})
	if err != nil {
		t.Fatalf("unexpected reconcile error with empty routes: %v", err)
	}

	var ing netv1.Ingress
	getErr := c.Get(context.Background(), types.NamespacedName{Name: wp.Name, Namespace: wp.Namespace}, &ing)
	if !apierrors.IsNotFound(getErr) {
		t.Fatalf("expected owned Ingress to be absent when spec.routes is empty, got err=%v", getErr)
	}
}
