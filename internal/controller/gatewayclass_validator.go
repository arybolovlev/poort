package controller

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func (gc *GatewayClassInstance) Validate() metav1.Condition {
	condition := metav1.Condition{
		Type:               string(gatewayv1.GatewayClassConditionStatusAccepted),
		Status:             metav1.ConditionTrue,
		ObservedGeneration: gc.instance.Generation,
		Reason:             string(gatewayv1.GatewayClassReasonAccepted),
		Message:            "GatewayClass is accepted",
	}

	if gc.instance.Spec.ParametersRef != nil {
		condition.Status = metav1.ConditionFalse
		condition.Reason = string(gatewayv1.GatewayClassReasonInvalidParameters)
		condition.Message = "This implementation does not support spec.parametersRef"
	}

	gc.valid = condition.Status == metav1.ConditionTrue

	return condition
}
