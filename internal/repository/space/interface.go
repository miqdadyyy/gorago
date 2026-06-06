package space

import (
	"context"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	"gorm.io/gorm"
)

type ISpaceRepository interface {
	GetSpaceList(ctx context.Context) (spaces []*spacerpm.Space, err error)
	CreateSpace(ctx context.Context, space *spacerpm.Space, tx ...*gorm.DB) (err error)
	UpdateSpace(ctx context.Context, space *spacerpm.Space, tx ...*gorm.DB) (err error)
	GetSpaceByID(ctx context.Context, id int64) (space *spacerpm.Space, err error)
	DeleteSpace(ctx context.Context, id int64, tx ...*gorm.DB) (err error)
}

type ISpaceDocumentRepository interface {
	GetSpaceDocuments(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentPayload,
	) (spaceDocuments []*spacerpm.SpaceDocument, err error)
	GetSpaceDocumentByID(
		ctx context.Context,
		id int64,
	) (spaceDocument *spacerpm.SpaceDocument, err error)
	CreateSpaceDocument(
		ctx context.Context,
		spaceDocument *spacerpm.SpaceDocument,
		tx ...*gorm.DB,
	) (err error)
	UpdateSpaceDocument(
		ctx context.Context,
		spaceDocument *spacerpm.SpaceDocument,
		tx ...*gorm.DB,
	) (err error)
	DeleteSpaceDocument(
		ctx context.Context,
		id int64,
		tx ...*gorm.DB,
	) (err error)
	DeleteSpaceDocumentsBySpaceID(
		ctx context.Context,
		spaceID int64,
		tx ...*gorm.DB,
	) (err error)
}

type ISpaceDocumentIngestionRepository interface {
	GetSpaceDocumentIngestion(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentIngestionPayload,
	) (spaceDocumentIngestion []*spacerpm.SpaceDocumentIngestion, err error)
	GetSpaceDocumentIngestionCount(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentIngestionPayload,
	) (total int64, err error)
	GetSpaceDocumentIngestionByID(
		ctx context.Context,
		id int64,
	) (spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion, err error)
	CreateSpaceDocumentIngestion(
		ctx context.Context,
		spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion,
		tx ...*gorm.DB,
	) (err error)
	UpdateSpaceDocumentIngestion(
		ctx context.Context,
		spaceDocumentIngestion *spacerpm.SpaceDocumentIngestion,
		tx ...*gorm.DB,
	) (err error)
}

type ISpaceDocumentChunkRepository interface {
	GetSpaceDocumentChunks(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentChunkPayload,
	) (spaceDocumentChunks []*spacerpm.SpaceDocumentChunk, err error)
	GetSpaceDocumentChunksCount(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentChunkPayload,
	) (total int64, err error)
	GetSpaceDocumentChunkByVector(
		ctx context.Context,
		payload spacerpm.GetSpaceDocumentByVectorPayload,
	) (spaceDocumentChunks []*spacerpm.SpaceDocumentChunk, err error)
	GetSpaceDocumentChunkByID(
		ctx context.Context,
		id int64,
	) (spaceDocumentChunk *spacerpm.SpaceDocumentChunk, err error)
	CreateSpaceDocumentChunk(
		ctx context.Context,
		spaceDocumentChunk *spacerpm.SpaceDocumentChunk,
		tx ...*gorm.DB,
	) (err error)
	UpdateSpaceDocumentChunk(
		ctx context.Context,
		spaceDocumentChunk *spacerpm.SpaceDocumentChunk,
		tx ...*gorm.DB,
	) (err error)
}
