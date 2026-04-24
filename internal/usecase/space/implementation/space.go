package implementation

import (
	"context"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/guregu/null/v5"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"
	"github.com/miqdadyyy/gorago/internal/pkg/storage"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	spaceuc "github.com/miqdadyyy/gorago/internal/usecase/space"
	spaceucm "github.com/miqdadyyy/gorago/internal/usecase/space/models"
	"gorm.io/gorm"
	"time"
)

type SpaceUsecase struct {
	db                      *gorm.DB
	s3Client                storage.IStorage
	pubsubClient            pubsub.IPubSub
	spaceRepository         spacerp.ISpaceRepository
	spaceDocumentRepository spacerp.ISpaceDocumentRepository
}

func (u *SpaceUsecase) GetSpaceList(
	ctx context.Context,
) (response entity.GetSpaceListResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	spaces, err := u.spaceRepository.GetSpaceList(ctx)
	if err != nil {
		logger.Errorf("failed to get space list: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Spaces = make([]spaceucm.SpaceListItem, 0)
	for _, space := range spaces {
		response.Spaces = append(response.Spaces, spaceucm.SpaceListItem{
			ID:            space.ID,
			Name:          space.Name,
			Description:   space.Description,
			TotalDocument: space.TotalDocuments,
			CreatedAt:     space.CreatedAt,
			UpdatedAt:     space.UpdatedAt,
		})
	}

	return response, nil
}

func (u *SpaceUsecase) CreateNewSpace(
	ctx context.Context,
	request entity.CreateNewSpaceRequest,
) (response entity.CreateNewSpaceResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	space := spacerpm.Space{
		Name:        request.Name,
		Description: request.Description,
	}
	if err := u.spaceRepository.CreateSpace(ctx, &space); err != nil {
		logger.Errorf("failed to create space: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return response, nil
}

func (u *SpaceUsecase) GetSpaceDetail(
	ctx context.Context,
	request entity.GetSpaceDetailRequest,
) (response entity.GetSpaceDetailResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	space, err := u.spaceRepository.GetSpaceByID(ctx, request.ID)
	if err != nil {
		logger.Errorf("failed to get space by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	spaceDocuments, err := u.spaceDocumentRepository.GetSpaceDocuments(
		ctx,
		spacerpm.GetSpaceDocumentPayload{
			SpaceID: null.IntFrom(space.ID),
		},
	)
	if err != nil {
		logger.Errorf("failed to get space documents: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response = entity.GetSpaceDetailResponse{
		ID:            space.ID,
		Name:          space.Name,
		Description:   space.Description,
		TotalDocument: space.TotalDocuments,
		Documents:     make([]spaceucm.SpaceDetailDocumentList, 0),
		CreatedAt:     space.CreatedAt,
		UpdatedAt:     space.UpdatedAt,
	}

	for _, spaceDocument := range spaceDocuments {
		response.Documents = append(response.Documents, spaceucm.SpaceDetailDocumentList{
			ID:              spaceDocument.ID,
			Name:            spaceDocument.FileName,
			FileSize:        spaceDocument.FileSize,
			TotalPages:      spaceDocument.TotalPages,
			IngestionStatus: spaceDocument.IngestionStatus,
			CreatedAt:       spaceDocument.CreatedAt,
			UpdatedAt:       spaceDocument.UpdatedAt,
		})
	}

	return response, nil
}

func (u *SpaceUsecase) UploadSpaceDocument(
	ctx context.Context,
	request entity.UploadSpaceDocumentRequest,
) (response entity.UploadSpaceDocumentResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	space, err := u.spaceRepository.GetSpaceByID(ctx, request.SpaceID)
	if err != nil {
		logger.Errorf("failed to get space by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	dbTransaction := u.db.Begin()
	spaceDocumentIDs := make([]int64, 0)

	for _, file := range request.Files {
		filePath := fmt.Sprintf("space/%s/documents/%s", space.Name, file.Filename)
		filePath, err = u.s3Client.UploadMultipartFileToStorage(ctx, filePath, file, false)
		if err != nil {
			logger.Errorf("failed to upload file to storage: %v", err)
			return response, errors.New(fiber.StatusInternalServerError, err)
		}

		spaceDocument := spacerpm.SpaceDocument{
			SpaceID:         space.ID,
			FileName:        file.Filename,
			FilePath:        filePath,
			FileSize:        file.Size,
			IngestionStatus: constant.IngestionStatusUploaded,
		}
		if err = u.spaceDocumentRepository.CreateSpaceDocument(ctx, &spaceDocument, dbTransaction); err != nil {
			logger.Errorf("failed to create space document: %v", err)
			return response, errors.New(fiber.StatusInternalServerError, err)
		}

		spaceDocumentIDs = append(spaceDocumentIDs, spaceDocument.ID)
	}

	space.TotalDocuments += int64(len(spaceDocumentIDs))
	if err = u.spaceRepository.UpdateSpace(ctx, space, dbTransaction); err != nil {
		logger.Errorf("failed to update space: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = dbTransaction.Commit().Error; err != nil {
		logger.Errorf("failed to commit transaction: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	for _, spaceDocumentID := range spaceDocumentIDs {
		if err = u.pubsubClient.Publish(
			ctx,
			constant.PubSubTopicSpaceDocumentIngestion,
			entity.ProcessDocumentIngestionRequest{SpaceDocumentID: spaceDocumentID},
		); err != nil {
			logger.Errorf("failed to publish message: %v", err)
		}
	}

	return response, nil
}

func (u *SpaceUsecase) DeleteSpace(
	ctx context.Context,
	request entity.DeleteSpaceRequest,
) (response entity.DeleteSpaceResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	space, err := u.spaceRepository.GetSpaceByID(ctx, request.ID)
	if err != nil {
		logger.Errorf("failed to get space by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// Fetch documents before deleting for storage cleanup
	documents, err := u.spaceDocumentRepository.GetSpaceDocuments(ctx, spacerpm.GetSpaceDocumentPayload{
		SpaceID: null.IntFrom(space.ID),
	})
	if err != nil {
		logger.Errorf("failed to get space documents: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	dbTransaction := u.db.Begin()

	// Delete related chunks, ingestions, and documents
	if err = dbTransaction.Where("space_id = ?", space.ID).Delete(&spacerpm.SpaceDocumentChunk{}).Error; err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space document chunks: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = dbTransaction.Where("space_id = ?", space.ID).Delete(&spacerpm.SpaceDocumentIngestion{}).Error; err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space document ingestions: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = u.spaceDocumentRepository.DeleteSpaceDocumentsBySpaceID(ctx, space.ID, dbTransaction); err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space documents: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = u.spaceRepository.DeleteSpace(ctx, space.ID, dbTransaction); err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = dbTransaction.Commit().Error; err != nil {
		logger.Errorf("failed to commit transaction: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// Delete files from storage (best-effort after DB commit)
	for _, doc := range documents {
		_ = u.s3Client.DeleteObject(ctx, doc.FilePath)
	}

	return response, nil
}

func (u *SpaceUsecase) DeleteSpaceDocument(
	ctx context.Context,
	request entity.DeleteSpaceDocumentRequest,
) (response entity.DeleteSpaceDocumentResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	space, err := u.spaceRepository.GetSpaceByID(ctx, request.SpaceID)
	if err != nil {
		logger.Errorf("failed to get space by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	doc, err := u.spaceDocumentRepository.GetSpaceDocumentByID(ctx, request.DocumentID)
	if err != nil {
		logger.Errorf("failed to get space document by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	dbTransaction := u.db.Begin()

	// Delete related chunks and ingestions
	if err = dbTransaction.Where("space_document_id = ?", doc.ID).Delete(&spacerpm.SpaceDocumentChunk{}).Error; err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space document chunks: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = dbTransaction.Where("space_document_id = ?", doc.ID).Delete(&spacerpm.SpaceDocumentIngestion{}).Error; err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space document ingestions: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = u.spaceDocumentRepository.DeleteSpaceDocument(ctx, doc.ID, dbTransaction); err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to delete space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	space.TotalDocuments--
	if err = u.spaceRepository.UpdateSpace(ctx, space, dbTransaction); err != nil {
		dbTransaction.Rollback()
		logger.Errorf("failed to update space: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = dbTransaction.Commit().Error; err != nil {
		logger.Errorf("failed to commit transaction: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	// Delete file from storage
	_ = u.s3Client.DeleteObject(ctx, doc.FilePath)

	return response, nil
}

func (u *SpaceUsecase) GetDocumentStatusStream(
	ctx context.Context,
	request entity.GetDocumentStatusStreamRequest,
) (<-chan entity.SSEEvent, errors.IError) {
	logger := log.WithContext(ctx)

	_, err := u.spaceRepository.GetSpaceByID(ctx, request.SpaceID)
	if err != nil {
		logger.Errorf("failed to get space: %v", err)
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	ch := make(chan entity.SSEEvent, 16)

	go func() {
		defer close(ch)

		// Track last known status per document to only emit changes
		lastStatus := make(map[int64]int)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				documents, err := u.spaceDocumentRepository.GetSpaceDocuments(
					ctx,
					spacerpm.GetSpaceDocumentPayload{
						SpaceID: null.IntFrom(request.SpaceID),
					},
				)
				if err != nil {
					logger.Errorf("failed to get documents for status stream: %v", err)
					continue
				}

				allCompleted := true
				for _, doc := range documents {
					prev, exists := lastStatus[doc.ID]
					if !exists || prev != doc.IngestionStatus {
						lastStatus[doc.ID] = doc.IngestionStatus
						ch <- entity.SSEEvent{
							Type: entity.SSEEventTypeStatus,
							Data: entity.DocumentStatusEvent{
								DocumentID:      doc.ID,
								IngestionStatus: doc.IngestionStatus,
								TotalPages:      doc.TotalPages,
								FileName:        doc.FileName,
							},
						}
					}
					if doc.IngestionStatus < constant.IngestionStatusFinishPageIngestion {
						allCompleted = false
					}
				}

				if allCompleted && len(documents) > 0 {
					ch <- entity.SSEEvent{
						Type: entity.SSEEventTypeDone,
						Data: map[string]string{"message": "all documents completed"},
					}
					return
				}
			}
		}
	}()

	return ch, nil
}

func NewSpaceUsecase(
	db *gorm.DB,
	s3Client storage.IStorage,
	pubsubClient pubsub.IPubSub,
	spaceRepository spacerp.ISpaceRepository,
	spaceDocumentRepository spacerp.ISpaceDocumentRepository,
) spaceuc.ISpaceUsecase {
	return &SpaceUsecase{
		db:                      db,
		s3Client:                s3Client,
		pubsubClient:            pubsubClient,
		spaceRepository:         spaceRepository,
		spaceDocumentRepository: spaceDocumentRepository,
	}
}
