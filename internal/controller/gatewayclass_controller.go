package controller

import (
	"context"
	"slices"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/meta"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

type GatewayClassReconciler struct {
	client.Client
}

type GatewayClassInstance struct {
	instance gatewayv1.GatewayClass
	valid    bool
	log      logr.Logger
}

func (r *GatewayClassReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	gc := GatewayClassInstance{}
	gc.log = log.FromContext(ctx)

	// LOADING
	if err := r.Get(ctx, req.NamespacedName, &gc.instance); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	// SET SUPPORTED FEATURES
	gc.instance.Status.SupportedFeatures = slices.Clone(supportedFeatures)

	gc.log.Info("Reconciling GatewayClass",
		"name", gc.instance.Name,
		"controllerName", gc.instance.Spec.ControllerName,
	)

	// VALIDATION
	condition := gc.Validate()
	meta.SetStatusCondition(&gc.instance.Status.Conditions, condition)

	if !gc.valid {
		if err := r.Status().Update(ctx, &gc.instance); err != nil {
			gc.log.Error(err, "Failed to update GatewayClass status")
			return ctrl.Result{}, err
		}

		gc.log.Info("GatewayClass configuration is not valid")
		// Wait for the user to correct the configuration.
		return ctrl.Result{}, nil
	}

	// Continue reconciliation for valid GatewayClasses here.

	if err := r.Status().Update(ctx, &gc.instance); err != nil {
		gc.log.Error(err, "Failed to update GatewayClass status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *GatewayClassReconciler) SetupWithManager(
	mgr ctrl.Manager,
) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gatewayv1.GatewayClass{}).
		WithEventFilter(predicate.Or(gatewayClassPredicates())).
		Complete(r)
}
