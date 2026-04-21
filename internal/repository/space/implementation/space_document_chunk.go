package implementation

import (
	"context"
	"fmt"
	"github.com/guregu/null/v5"
	"github.com/miqdadyyy/gorago/internal/pkg/repository"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type SpaceDocumentChunk struct {
	*repository.BaseRepository
}

func (r *SpaceDocumentChunk) GetSpaceDocumentChunks(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentChunkPayload,
) (spaceDocumentChunks []*spacerpm.SpaceDocumentChunk, err error) {
	dbInstance := r.GetDatabaseInstance().Table("space_document_chunks")

	if payload.SpaceID.Valid {
		dbInstance = dbInstance.Where("space_id = ?", payload.SpaceID.Int64)
	}

	if payload.SpaceDocumentID.Valid {
		dbInstance = dbInstance.Where("space_document_id = ?", payload.SpaceDocumentID.Int64)
	}

	if payload.SpaceDocumentIngestionID.Valid {
		dbInstance = dbInstance.Where(
			"space_document_ingestion_id = ?",
			payload.SpaceDocumentIngestionID.Int64,
		)
	}

	if payload.Status.Valid {
		dbInstance = dbInstance.Where("ingestion_status = ?", payload.Status.Int64)
	}

	if err = dbInstance.Find(&spaceDocumentChunks).Error; err != nil {
		return nil, err
	}

	return spaceDocumentChunks, nil
}

func (r *SpaceDocumentChunk) GetSpaceDocumentChunksCount(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentChunkPayload,
) (total int64, err error) {
	dbInstance := r.GetDatabaseInstance().Table("space_document_chunks")

	if payload.SpaceID.Valid {
		dbInstance = dbInstance.Where("space_id = ?", payload.SpaceID.Int64)
	}

	if payload.SpaceDocumentID.Valid {
		dbInstance = dbInstance.Where("space_document_id = ?", payload.SpaceDocumentID.Int64)
	}

	if payload.SpaceDocumentIngestionID.Valid {
		dbInstance = dbInstance.Where(
			"space_document_ingestion_id = ?",
			payload.SpaceDocumentIngestionID.Int64,
		)
	}

	if payload.Status.Valid {
		dbInstance = dbInstance.Where("ingestion_status = ?", payload.Status.Int64)
	}

	if err = dbInstance.Count(&total).Error; err != nil {
		return total, err
	}

	return total, nil
}

func (r *SpaceDocumentChunk) GetSpaceDocumentChunkByID(
	ctx context.Context,
	id int64,
) (spaceDocumentChunk *spacerpm.SpaceDocumentChunk, err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentChunkByID, id)
	if err = r.GetCacheInstance().Get(ctx, cacheKey).Unmarshal(&spaceDocumentChunk); err == nil {
		return spaceDocumentChunk, nil
	}

	dbInstance := r.GetDatabaseInstance()

	if err = dbInstance.Table("space_document_chunks").
		First(&spaceDocumentChunk, "id = ?", id).
		Error; err != nil {
		return nil, err
	}

	r.GetCacheInstance().SetStruct(ctx, cacheKey, spaceDocumentChunk)

	return spaceDocumentChunk, nil
}

func (r *SpaceDocumentChunk) CreateSpaceDocumentChunk(
	ctx context.Context,
	spaceDocumentChunk *spacerpm.SpaceDocumentChunk,
	tx ...*gorm.DB,
) (err error) {
	dbInstance := r.GetDatabaseInstance(tx...)

	return dbInstance.WithContext(ctx).Create(spaceDocumentChunk).Error
}

func (r *SpaceDocumentChunk) UpdateSpaceDocumentChunk(
	ctx context.Context,
	spaceDocumentChunk *spacerpm.SpaceDocumentChunk,
	tx ...*gorm.DB,
) (err error) {
	cacheKey := fmt.Sprintf(spacerp.CacheKeyGetSpaceDocumentChunkByID, spaceDocumentChunk.ID)
	dbInstance := r.GetDatabaseInstance(tx...)

	if err = dbInstance.
		Table("space_document_chunks").
		Save(&spaceDocumentChunk).
		Error; err != nil {
		return err
	}

	r.GetCacheInstance().Del(ctx, cacheKey)

	return nil
}

func (r *SpaceDocumentChunk) GetSpaceDocumentChunkByVector(
	ctx context.Context,
	payload spacerpm.GetSpaceDocumentByVectorPayload,
) (spaceDocumentChunks []*spacerpm.SpaceDocumentChunk, err error) {
	if !payload.Limit.Valid {
		payload.Limit = null.IntFrom(3)
	}

	vectorQuery := pgvector.NewVector(payload.Vector)

	if err = r.GetDatabaseInstance().
		WithContext(ctx).
		Raw(`
 		   SELECT
        	    id,
	            space_id,
    	        space_document_id,
        	    space_document_ingestion_id,
            	chunk_index,
	            page_number,
    	        content,
        	    token_count,
            	metadata,
	            distance
    	    FROM (
	            SELECT
                	id,
            	    space_id,
        	        space_document_id,
    	            space_document_ingestion_id,
	                chunk_index,
                	page_number,
            	    content,
        	        token_count,
    	            metadata,
	                embedding <=> ? AS distance
            	FROM space_document_chunks
        	    WHERE space_id = ?
    	    ) AS ranked
        	ORDER BY distance
    	    LIMIT ?
		`, vectorQuery, payload.SpaceID.Int64, payload.Limit.Int64).
		Scan(&spaceDocumentChunks).
		Error; err != nil {
		return nil, err
	}

	return spaceDocumentChunks, nil
}

func NewSpaceDocumentChunk(
	baseRepository *repository.BaseRepository,
) spacerp.ISpaceDocumentChunkRepository {
	return &SpaceDocumentChunk{
		BaseRepository: baseRepository,
	}
}
