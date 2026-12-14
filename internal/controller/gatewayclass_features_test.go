package controller

import (
	"cmp"
	"slices"
	"testing"

	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func TestSupportedFeaturesSorted(t *testing.T) {
	if !slices.IsSortedFunc(supportedFeatures,
		func(a, b gatewayv1.SupportedFeature) int {
			return cmp.Compare(a.Name, b.Name)
		},
	) {
		t.Fatal("supportedFeatures must be sorted alphabetically by Name")
	}
}
