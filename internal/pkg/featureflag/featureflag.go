package featureflag

import (
	"context"
	"fmt"

	"github.com/Aincrads/go-project-template/internal/pkg/cache"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

type FeatureFlagRedisProvider struct {
	redisClient cache.ICache
}

func (f *FeatureFlagRedisProvider) SetFeatureFlagStatus(
	ctx context.Context,
	name string,
	status bool,
) {
	cacheKey := fmt.Sprintf("feature_flag:%s", name)
	err := f.redisClient.SetNoExpire(ctx, cacheKey, status).Error()
	if err != nil {
		log.WithContext(ctx).Errorf("failed to set feature flag [%s] status: %v", name, err)
	}
}

func (f *FeatureFlagRedisProvider) GetFeatureFlagStatus(ctx context.Context, name string) bool {
	cacheKey := fmt.Sprintf("feature_flag:%s", name)
	status, err := f.redisClient.Get(ctx, cacheKey).Bool()
	if err != nil {
		log.WithContext(ctx).Errorf("failed to get feature flag [%s] status: %v", name, err)
		return false
	}
	return status
}

func NewFeatureFlagRedisProvider(redisClient cache.ICache) IFeatureFlag {
	return &FeatureFlagRedisProvider{redisClient: redisClient}
}
