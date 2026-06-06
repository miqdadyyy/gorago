package implementation

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"gorm.io/gorm"
)

type SpaceDocumentIngestionRepository struct {
	*repository.BaseRepository
}

func (r *SpaceDocumentIngestionRepository) GetSpaceDocumentIngestion(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentIngestionPayload,
) (spaceDocumentIngestion []*spacerpm.SpaceDocumentIngestion, err error) {
	dbInstance := r.GetDatabaseInstance()

	if payload.SpaceID.Valid {
		dbInstance = dbInstance.Where("space_id = ?", payload.SpaceID.Int64)
	}

	if payload.SpaceDocumentID.Valid {
		dbInstance = dbInstance.Where("space_document_id = ?", payload.SpaceDocumentID.Int64)
	}

	if payload.Status.Valid {
		dbInstance = dbInstance.Where("ingestion_status = ?", payload.Status.Int64)
	}

	if err = dbInstance.Find(&spaceDocumentIngestion).Error; err != nil {
		return nil, err
	}

	return spaceDocumentIngestion, nil
}

func (r *SpaceDocumentIngestionRepository) GetSpaceDocumentIngestionCount(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentIngestionPayload,
) (total int64, err error) {
	dbInstance := r.GetDatabaseInstance().Table("space_document_ingestions")

	if payload.SpaceID.Valid {
		dbInstance = dbInstance.Where("space_id = ?", payload.SpaceID.Int64)
	}

	if payload.SpaceDocumentID.Valid {
		dbInstance = dbInstance.Where("space_document_id = ?", payload.SpaceDocumentID.Int64)
	}

	if payload.Status.Valid {
		dbInstance = dbInstance.Where("ingestion_status = ?", payload.Status.Int64)
	}

	if err = dbInstance.Count(&total).Error; err != nil {
		return total, err
	}

	return total, nil
}

func (r *SpaceDocumentIngestionRepository) GetSpaceDocumentIngestionByID(
	ctx context.Context,
	id int64,
) (spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion, err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentIngestionByID, id)
	if err = r.GetCacheInstance().Get(ctx, cacheKey).Unmarshal(&spaceDocumentIngestion); err == nil {
		return spaceDocumentIngestion, nil
	}

	if err = r.GetDatabaseInstance().
		Table("space_document_ingestions").
		First(&spaceDocumentIngestion, "id = ?", id).Error; err != nil {
		return nil, err
	}

	r.GetCacheInstance().SetStruct(ctx, cacheKey, spaceDocumentIngestion)

	return spaceDocumentIngestion, nil
}

func (r *SpaceDocumentIngestionRepository) CreateSpaceDocumentIngestion(
	ctx context.Context,
	spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...)

	return dbInstance.WithContext(ctx).Create(spaceDocumentIngestion).Error
}

func (r *SpaceDocumentIngestionRepository) UpdateSpaceDocumentIngestion(
	ctx context.Context,
	spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(
		spacerp.CacheKeyGetSpaceDocumentIngestionByID,
		spaceDocumentIngestion.ID,
	)
	dbInstance := r.GetDatabaseInstance(tx...)

	if err = dbInstance.WithContext(ctx).Save(spaceDocumentIngestion).Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func NewSpaceDocumentIngestionRepository(
	baseRepository *repository.BaseRepository,
) spacerp.ISpaceDocumentIngestionRepository {
	return &SpaceDocumentIngestionRepository{
		BaseRepository: baseRepository,
	}
}
