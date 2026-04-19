package featureflag

import "context"

type IFeatureFlag interface {
	SetFeatureFlagStatus(ctx context.Context, name string, status bool)
	GetFeatureFlagStatus(ctx context.Context, name string) bool
}
