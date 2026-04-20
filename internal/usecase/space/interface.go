package space

import (
	"context"
	"github.com/miqdadyyy/gorago/internal/entity"
	"github.com/miqdadyyy/gorago/internal/pkg/errors"
)

type ISpaceUsecase interface {
	GetSpaceList(ctx context.Context) (response entity.GetSpaceListResponse, errs errors.IError)
	CreateNewSpace(
		ctx context.Context,
		request entity.CreateNewSpaceRequest,
	) (response entity.CreateNewSpaceResponse, errs errors.IError)
	GetSpaceDetail(
		ctx context.Context,
		request entity.GetSpaceDetailRequest,
	) (response entity.GetSpaceDetailResponse, errs errors.IError)
	UploadSpaceDocument(
		ctx context.Context,
		request entity.UploadSpaceDocumentRequest,
	) (response entity.UploadSpaceDocumentResponse, errs errors.IError)
}
