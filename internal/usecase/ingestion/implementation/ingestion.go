package implementation

import (
	"context"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/guregu/null/v5"
	"github.com/miqdadyyy/gorago/internal/constant"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/chunker"
	"github.com/miqdadyyy/gorago/internal/pkg/embedder"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
	"github.com/miqdadyyy/gorago/internal/pkg/log"
	"github.com/miqdadyyy/gorago/internal/pkg/pdf"
	"github.com/miqdadyyy/gorago/internal/pkg/pubsub"
	"github.com/miqdadyyy/gorago/internal/pkg/storage"
	spacerp "github.com/miqdadyyy/gorago/internal/repository/space"
	spacerpm "github.com/miqdadyyy/gorago/internal/repository/space/models"
	ingestionuc "github.com/miqdadyyy/gorago/internal/usecase/ingestion"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
	"os"
	"strconv"
	"strings"
	"time"
)

type IngestionUsecase struct {
	db                               *gorm.DB
	s3Client                         storage.IStorage
	pdfTool                          pdf.IPDF
	chunker                          *chunker.Chunker
	pubsubClient                     pubsub.IPubSub
	embedder                         embedder.IEmbedder
	spaceDocumentRepository          spacerp.ISpaceDocumentRepository
	spaceDocumentIngestionRepository spacerp.ISpaceDocumentIngestionRepository
	spaceDocumentChunkRepository     spacerp.ISpaceDocumentChunkRepository
}

func (u *IngestionUsecase) ProcessDocumentIngestion(
	ctx context.Context,
	request entity.ProcessDocumentIngestionRequest,
) (response entity.ProcessDocumentIngestionResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	spaceDocument, err := u.spaceDocumentRepository.GetSpaceDocumentByID(
		ctx,
		request.SpaceDocumentID,
	)
	if err != nil {
		logger.Errorf("failed to get space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	localFileOutput := fmt.Sprintf("./storage/ingestion_document/%s.pdf", uuid.New().String())
	if _, err := u.s3Client.SaveObjectToLocal(ctx, spaceDocument.FilePath, localFileOutput); err != nil {
		logger.Errorf("failed to save object to local: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	now := time.Now()
	spaceDocument.IngestionStatus = constant.IngestionStatusExtractingPage
	spaceDocument.IngestionStartAt = &now
	if err = u.spaceDocumentRepository.UpdateSpaceDocument(ctx, spaceDocument); err != nil {
		logger.Errorf("failed to update space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	extractedPageDir, err := u.pdfTool.ExtractPages(ctx, localFileOutput)
	if err != nil {
		logger.Errorf("failed to extract pages from pdf: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	extractedPagePaths, err := os.ReadDir(extractedPageDir)
	if err != nil {
		logger.Errorf("failed to read extracted page directory: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	spaceDocument.IngestionStatus = constant.IngestionStatusFinishExtractingPage
	spaceDocument.TotalPages = len(extractedPagePaths)
	if err = u.spaceDocumentRepository.UpdateSpaceDocument(ctx, spaceDocument); err != nil {
		logger.Errorf("failed to update space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	for _, pagePath := range extractedPagePaths {
		logger.Infof("publishing message to pubsub for page: %s", pagePath.Name())
		if err = u.pubsubClient.Publish(ctx, constant.PubSubTopicSpaceDocumentPageIngestion, entity.ProcessDocumentPageIngestionRequest{
			SpaceDocumentID:   spaceDocument.ID,
			PageNumber:        u.getPageNumberByFilePath(ctx, pagePath.Name()),
			ExtractedPagePath: fmt.Sprintf("%s%s", extractedPageDir, pagePath.Name()),
		}); err != nil {
			logger.Errorf("failed to publish message to pubsub: %v", err)
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
	}

	spaceDocument.IngestionStatus = constant.IngestionStatusProcessPageIngestion
	if err = u.spaceDocumentRepository.UpdateSpaceDocument(ctx, spaceDocument); err != nil {
		logger.Errorf("failed to update space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.TotalPages = len(extractedPagePaths)
	response.Status = constant.IngestionStatusProcessPageIngestion

	return response, nil
}

func (u *IngestionUsecase) ProcessDocumentPageIngestion(
	ctx context.Context,
	request entity.ProcessDocumentPageIngestionRequest,
) (response entity.ProcessDocumentPageIngestionResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	spaceDocument, err := u.spaceDocumentRepository.GetSpaceDocumentByID(
		ctx,
		request.SpaceDocumentID,
	)
	if err != nil {
		logger.Errorf("failed to get space document: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	pageText, err := os.ReadFile(request.ExtractedPagePath)
	if err != nil {
		logger.Errorf("failed to read extracted page file: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	now := time.Now()

	spaceDocumentIngestion := spacerpm.SpaceDocumentIngestion{
		SpaceID:         spaceDocument.SpaceID,
		SpaceDocumentID: spaceDocument.ID,
		StartedAt:       &now,
		EmbeddingModel:  constant.IngestionEmbeddingModel,
		IngestionStatus: constant.IngestionStatusProcessPageIngestion,
	}

	if err = u.spaceDocumentIngestionRepository.CreateSpaceDocumentIngestion(ctx, &spaceDocumentIngestion); err != nil {
		logger.Errorf("failed to create space document ingestion: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	chunks, err := u.chunker.ChunkPage(request.PageNumber, string(pageText))
	if err != nil {
		logger.Errorf("failed to chunk page: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	dbTransaction := u.db.Begin()

	spaceDocumentIngestion.IngestionStatus = constant.IngestionStatusProcessPageEmbedding
	spaceDocumentIngestion.ChunkCount = len(chunks)

	if len(chunks) == 0 {
		spaceDocumentIngestion.IngestionStatus = constant.IngestionStatusFinishPageIngestion
		spaceDocumentIngestion.FinishedAt = &now
	}

	if err = u.spaceDocumentIngestionRepository.UpdateSpaceDocumentIngestion(ctx, &spaceDocumentIngestion, dbTransaction); err != nil {
		logger.Errorf("failed to update space document ingestion: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	for _, chunk := range chunks {
		spaceDocumentChunk := spacerpm.SpaceDocumentChunk{
			SpaceID:                  spaceDocument.SpaceID,
			SpaceDocumentID:          spaceDocument.ID,
			SpaceDocumentIngestionID: spaceDocumentIngestion.ID,
			ChunkIndex:               chunk.Index,
			PageNumber:               chunk.PageNumber,
			Content:                  chunk.Content,
			Embedding:                nil,
			TokenCount:               chunk.TokenCount,
			IngestionStatus:          constant.IngestionStatusProcessPageEmbedding,
		}

		if err = u.spaceDocumentChunkRepository.CreateSpaceDocumentChunk(ctx, &spaceDocumentChunk, dbTransaction); err != nil {
			logger.Errorf("failed to create space document chunk: %v", err)
			dbTransaction.Rollback()
			return response, errors.New(fiber.StatusInternalServerError, err)
		}

		if err = u.pubsubClient.Publish(
			ctx,
			constant.PubSubTopicGenerateChunkEmbedding,
			entity.GenerateChunkEmbeddingsRequest{SpaceDocumentChunkID: spaceDocumentChunk.ID},
		); err != nil {
			logger.Errorf("failed to publish message to pubsub: %v", err)
			dbTransaction.Rollback()
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
	}

	if err = dbTransaction.Commit().Error; err != nil {
		logger.Errorf("failed to commit transaction: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return response, nil
}

func (u *IngestionUsecase) GenerateChunkEmbeddings(
	ctx context.Context,
	request entity.GenerateChunkEmbeddingsRequest,
) (response entity.GenerateChunkEmbeddingsResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	spaceDocumentChunk, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunkByID(
		ctx,
		request.SpaceDocumentChunkID,
	)
	if err != nil {
		logger.Errorf("failed to get space document chunk: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	embeddings, err := u.embedder.Embed(ctx, spaceDocumentChunk.Content)
	if err != nil {
		logger.Errorf("failed to embed chunk: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	vector := pgvector.NewVector(embeddings)
	spaceDocumentChunk.Embedding = &vector
	spaceDocumentChunk.IngestionStatus = constant.IngestionStatusFinishPageIngestion
	if err = u.spaceDocumentChunkRepository.UpdateSpaceDocumentChunk(ctx, spaceDocumentChunk); err != nil {
		logger.Errorf("failed to update space document chunk: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	_ = u.checkAndUpdateStatusIngestion(ctx, spaceDocumentChunk)

	return response, nil
}

func (u *IngestionUsecase) checkAndUpdateStatusIngestion(
	ctx context.Context,
	spaceDocumentChunk *spacerpm.SpaceDocumentChunk,
) (err error) {
	logger := log.WithContext(ctx)

	spaceDocumentIngestion, err := u.spaceDocumentIngestionRepository.GetSpaceDocumentIngestionByID(
		ctx,
		spaceDocumentChunk.SpaceDocumentIngestionID,
	)
	if err != nil {
		logger.Errorf("failed to get space document ingestion: %v", err)
		return err
	}

	// Check Space Document Ingestion is all chunk is embedded successfully
	totalFinishedPageIngestion, err := u.spaceDocumentChunkRepository.GetSpaceDocumentChunksCount(
		ctx,
		spacerpm.GetSpaceDocumentChunkPayload{
			SpaceDocumentIngestionID: null.IntFrom(spaceDocumentChunk.SpaceDocumentIngestionID),
			Status:                   null.IntFrom(constant.IngestionStatusFinishPageIngestion),
		},
	)
	if err != nil {
		logger.Errorf("failed to get space document chunks count: %v", err)
		return err
	}

	if spaceDocumentIngestion.IngestionStatus != constant.IngestionStatusFinishPageIngestion &&
		spaceDocumentIngestion.ChunkCount == int(totalFinishedPageIngestion) {
		now := time.Now()
		spaceDocumentIngestion.IngestionStatus = constant.IngestionStatusFinishPageIngestion
		spaceDocumentIngestion.FinishedAt = &now
		if err = u.spaceDocumentIngestionRepository.UpdateSpaceDocumentIngestion(ctx, spaceDocumentIngestion); err != nil {
			logger.Errorf("failed to update space document ingestion: %v", err)
			return err
		}
	}

	spaceDocument, err := u.spaceDocumentRepository.GetSpaceDocumentByID(
		ctx,
		spaceDocumentIngestion.SpaceDocumentID,
	)
	if err != nil {
		logger.Errorf("failed to get space document: %v", err)
		return err
	}

	totalFinishedSpaceDocumentIngestion, err := u.spaceDocumentIngestionRepository.GetSpaceDocumentIngestionCount(
		ctx,
		spacerpm.GetSpaceDocumentIngestionPayload{
			SpaceDocumentID: null.IntFrom(spaceDocument.ID),
			Status:          null.IntFrom(constant.IngestionStatusFinishPageIngestion),
		},
	)
	if err != nil {
		logger.Errorf("failed to get space document ingestion count: %v", err)
		return err
	}

	if spaceDocument.IngestionStatus != constant.IngestionStatusFinishPageIngestion &&
		spaceDocument.TotalPages == int(totalFinishedSpaceDocumentIngestion) {
		now := time.Now()
		spaceDocument.IngestionStatus = constant.IngestionStatusFinishPageIngestion
		spaceDocument.IngestionFinishedAt = &now
		if err = u.spaceDocumentRepository.UpdateSpaceDocument(ctx, spaceDocument); err != nil {
			logger.Errorf("failed to update space document: %v", err)
			return err
		}
	}

	return nil
}

func (u *IngestionUsecase) getPageNumberByFilePath(ctx context.Context, path string) int {
	numString := strings.Split(path, "page_")[1]
	numString = strings.Split(numString, ".txt")[0]
	num, _ := strconv.Atoi(numString)
	return num
}

func NewIngestionUsecase(
	db *gorm.DB,
	s3Client storage.IStorage,
	pdfTool pdf.IPDF,
	chunker *chunker.Chunker,
	pubsubClient pubsub.IPubSub,
	embedder embedder.IEmbedder,
	spaceDocumentRepository spacerp.ISpaceDocumentRepository,
	spaceDocumentIngestionRepository spacerp.ISpaceDocumentIngestionRepository,
	spaceDocumentChunkRepository spacerp.ISpaceDocumentChunkRepository,
) ingestionuc.IIngestionUsecase {
	return &IngestionUsecase{
		db:                               db,
		s3Client:                         s3Client,
		pdfTool:                          pdfTool,
		chunker:                          chunker,
		pubsubClient:                     pubsubClient,
		embedder:                         embedder,
		spaceDocumentRepository:          spaceDocumentRepository,
		spaceDocumentIngestionRepository: spaceDocumentIngestionRepository,
		spaceDocumentChunkRepository:     spaceDocumentChunkRepository,
	}
}
