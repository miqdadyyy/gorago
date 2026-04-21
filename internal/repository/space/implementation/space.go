package implementation

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"gorm.io/gorm"
)

type SpaceRepository struct {
	*repository.BaseRepository
}

func (r *SpaceRepository) GetSpaceList(ctx context.Context) (spaces []*spacerpm.Space, err error) {
	dbInstance := r.GetDatabaseInstance().Table("spaces")

	if err = dbInstance.Find(&spaces).Error; err != nil {
		return nil, err
	}

	return spaces, nil
}

func (r *SpaceRepository) CreateSpace(
	ctx context.Context,
	space *spacerpm.Space,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...).Table("spaces")

	if err = dbInstance.Create(&space).Error; err != nil {
		return err
	}

	return nil
}

func (r *SpaceRepository) UpdateSpace(
	ctx context.Context,
	space *spacerpm.Space,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceByID, space.ID)

	if err = r.GetDatabaseInstance(tx...).Table("spaces").
		Where("id = ?", space.ID).
		Updates(&space).
		Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func (r *SpaceRepository) GetSpaceByID(
	ctx context.Context,
	id int64,
) (space *spacerpm.Space, err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceByID, id)
	if err = r.GetCacheInstance().Get(ctx, cacheKey).Unmarshal(&space); err == nil {
		return space, nil
	}

	if err = r.GetDatabaseInstance().
		Table("spaces").
		First(&space, "id = ?", id).Error; err != nil {
		return nil, err
	}

	r.GetCacheInstance().SetStruct(ctx, cacheKey, space)

	return space, nil
}

func (r *SpaceRepository) DeleteSpace(
	ctx context.Context,
	id int64,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceByID, id)

	if err = r.GetDatabaseInstance(tx...).Table("spaces").
		Where("id = ?", id).
		Delete(&spacerpm.Space{}).
		Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func NewSpaceRepository(
	baseRepository *repository.BaseRepository,
) spacerp.ISpaceRepository {
	return &SpaceRepository{
		BaseRepository: baseRepository,
	}
}
