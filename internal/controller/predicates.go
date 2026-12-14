package controller

import (
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func gatewayClassPredicates() predicate.Predicate {
	return predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			return HasControllerName(e.Object)
		},
		DeleteFunc: func(e event.DeleteEvent) bool {
			return HasControllerName(e.Object)
		},
		UpdateFunc: func(e event.UpdateEvent) bool {
			return HasControllerName(e.ObjectNew)
		},
		GenericFunc: func(e event.GenericEvent) bool {
			return HasControllerName(e.Object)
		},
	}
}

func HasControllerName(o client.Object) bool {
	gc, ok := o.(*gatewayv1.GatewayClass)
	if !ok {
		return false
	}

	return gc.Spec.ControllerName == ControllerName
}
