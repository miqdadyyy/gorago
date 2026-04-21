package implementation

import (
	"context"
	"fmt"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"gorm.io/gorm"
)

type SpaceDocumentRepository struct {
	*repository.BaseRepository
}

func (r *SpaceDocumentRepository) GetSpaceDocuments(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentPayload,
) (spaceDocuments []*spacerpm.SpaceDocument, err error) {
	dbInstance := r.GetDatabaseInstance()

	dbInstance.Preload("asd")

	if payload.SpaceID.Valid {
		dbInstance = dbInstance.Where("space_id = ?", payload.SpaceID.Int64)
	}

	if payload.IngestionStatus.Valid {
		dbInstance = dbInstance.Where("ingestion_status = ?", payload.IngestionStatus.Int64)
	}

	if len(payload.SpaceDocumentIDs) > 0 {
		dbInstance = dbInstance.Where("id IN ?", payload.SpaceDocumentIDs)
	}

	if err = dbInstance.
		Table("space_documents").
		Find(&spaceDocuments).Error; err != nil {
		return nil, err
	}

	return spaceDocuments, nil
}

func (r *SpaceDocumentRepository) CreateSpaceDocument(
	ctx context.Context,
	spaceDocument *spacerpm.SpaceDocument,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...).Table("space_documents")

	if err = dbInstance.
		Create(&spaceDocument).
		Error; err != nil {
		return err
	}

	return nil
}

func (r *SpaceDocumentRepository) GetSpaceDocumentByID(
	ctx context.Context,
	id int64,
) (spaceDocument *spacerpm.SpaceDocument, err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentByID, id)
	if err = r.GetCacheInstance().Get(ctx, cacheKey).Unmarshal(&spaceDocument); err == nil {
		return spaceDocument, nil
	}

	if err = r.GetDatabaseInstance().
		Table("space_documents").
		First(&spaceDocument, "id = ?", id).
		Error; err != nil {
		return nil, err
	}

	r.GetCacheInstance().SetStruct(ctx, cacheKey, spaceDocument)

	return spaceDocument, nil
}

func (r *SpaceDocumentRepository) UpdateSpaceDocument(
	ctx context.Context,
	spaceDocument *spacerpm.SpaceDocument,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentByID, spaceDocument.ID)

	if err = r.GetDatabaseInstance(tx...).Table("space_documents").
		Where("id = ?", spaceDocument.ID).
		Save(&spaceDocument).
		Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func (r *SpaceDocumentRepository) DeleteSpaceDocument(
	ctx context.Context,
	id int64,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentByID, id)

	if err = r.GetDatabaseInstance(tx...).Table("space_documents").
		Where("id = ?", id).
		Delete(&spacerpm.SpaceDocument{}).
		Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func (r *SpaceDocumentRepository) DeleteSpaceDocumentsBySpaceID(
	ctx context.Context,
	spaceID int64,
	tx ...*gorm.DB,
) (err error) {
	if err = r.GetDatabaseInstance(tx...).Table("space_documents").
		Where("space_id = ?", spaceID).
		Delete(&spacerpm.SpaceDocument{}).
		Error; err != nil {
		return err
	}

	return nil
}

func NewSpaceDocumentRepository(
	baseRepository *repository.BaseRepository,
) spacerp.ISpaceDocumentRepository {
	return &SpaceDocumentRepository{
		BaseRepository: baseRepository,
	}
}
