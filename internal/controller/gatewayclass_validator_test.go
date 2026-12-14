package controller

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func TestGatewayClassInstanceValidate(t *testing.T) {
	tests := []struct {
		name          string
		parametersRef *gatewayv1.ParametersReference
		wantValid     bool
		wantStatus    metav1.ConditionStatus
		wantReason    gatewayv1.GatewayClassConditionReason
	}{
		{
			name:       "accepts a class without parameters",
			wantValid:  true,
			wantStatus: metav1.ConditionTrue,
			wantReason: gatewayv1.GatewayClassReasonAccepted,
		},
		{
			name: "rejects unsupported parameters",
			parametersRef: &gatewayv1.ParametersReference{
				Group: "example.com",
				Kind:  "GatewayClassConfig",
				Name:  "config",
			},
			wantValid:  false,
			wantStatus: metav1.ConditionFalse,
			wantReason: gatewayv1.GatewayClassReasonInvalidParameters,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gc := GatewayClassInstance{
				instance: gatewayv1.GatewayClass{
					ObjectMeta: metav1.ObjectMeta{Generation: 7},
					Spec: gatewayv1.GatewayClassSpec{
						ControllerName: ControllerName,
						ParametersRef:  tt.parametersRef,
					},
				},
				// Validate must replace any previous validity result.
				valid: !tt.wantValid,
			}

			condition := gc.Validate()

			if gc.valid != tt.wantValid {
				t.Errorf("valid = %t, want %t", gc.valid, tt.wantValid)
			}
			if condition.Type != string(gatewayv1.GatewayClassConditionStatusAccepted) {
				t.Errorf("condition type = %q, want Accepted", condition.Type)
			}
			if condition.Status != tt.wantStatus {
				t.Errorf("condition status = %q, want %q", condition.Status, tt.wantStatus)
			}
			if condition.Reason != string(tt.wantReason) {
				t.Errorf("condition reason = %q, want %q", condition.Reason, tt.wantReason)
			}
			if condition.ObservedGeneration != gc.instance.Generation {
				t.Errorf("observed generation = %d, want %d", condition.ObservedGeneration, gc.instance.Generation)
			}
		})
	}
}
