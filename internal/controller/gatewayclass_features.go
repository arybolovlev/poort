package controller

import (
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
	"sigs.k8s.io/gateway-api/pkg/features"
)

var supportedFeatures = []gatewayv1.SupportedFeature{
	{Name: gatewayv1.FeatureName(features.SupportGateway)},
}
