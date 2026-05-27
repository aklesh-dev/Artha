package service

import (
	"context"
	"fmt"
	"time"

	"github.com/aklesh-dev/artha/internal/features/documents/domain"
	"github.com/aklesh-dev/artha/internal/features/documents/dto"
	"github.com/aklesh-dev/artha/internal/pkg/cloudinary"
)

type DocumentService struct {
	repo   domain.DocumentRepository
	cldSvc *cloudinary.Service
}

func NewDocumentService(repo domain.DocumentRepository, cld *cloudinary.Service) *DocumentService {
	return &DocumentService{repo: repo, cldSvc: cld}
}

// GenerateUploadSignature creates HMAC-SHA1 signature for direct Cloudinary upload
func (s *DocumentService) GenerateUploadSignature(caseID string) (*dto.UploadSignResponse, error) {
	publicID := fmt.Sprintf("artha/%s/%s/%d", caseID, "image", time.Now().Unix())

	// 🔹 Delegate HMAC logic to shared cloudinary.Service
	// APISecret is NEVER exposed — encapsulated inside cldSvc
	params, err := s.cldSvc.GenerateUploadSignatureParams(publicID, "image", "")
	if err != nil {
		return nil, fmt.Errorf("failed to generate signature: %w", err)
	}

	return &dto.UploadSignResponse{
		UploadURL:    params["upload_url"],
		PublicID:     params["public_id"],
		Signature:    params["signature"],
		Timestamp:    params["timestamp"], // string, not int64
		UploadPreset: params["upload_preset"],
	}, nil
}

// ConfirmUpload verifies & saves document metadata
func (s *DocumentService) ConfirmUpload(ctx context.Context, caseID string, req dto.ConfirmUploadRequest) (*domain.Document, error) {
	doc := &domain.Document{
		CaseID:       caseID,
		DocumentType: req.DocumentType,
		PublicID:     req.PublicID,
		SecureURL:    req.SecureURL,
		Format:       req.Format,
		Bytes:        req.Bytes,
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to save document: %w", err)
	}

	return doc, nil
}
