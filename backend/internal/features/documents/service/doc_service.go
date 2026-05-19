package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/aklesh-dev/artha/internal/features/documents/domain"
	"github.com/aklesh-dev/artha/internal/features/documents/dto"
)

type DocumentService struct {
	repo   domain.DocumentRepository
	config config.CloudinaryConfig
}

func NewDocumentService(repo domain.DocumentRepository, cfg config.CloudinaryConfig) *DocumentService {
	return &DocumentService{repo: repo, config: cfg}
}

// GenerateUploadSignature creates HMAC-SHA1 signature for direct Cloudinary upload
func (s *DocumentService) GenerateUploadSignature(caseID string) (*dto.UploadSignResponse, error) {
	publicID := fmt.Sprintf("artha/%s/%d", caseID, time.Now().Unix())
	timestamp := time.Now().Unix()

	// 1️⃣ Build parameters exactly as Cloudinary expects them
	params := url.Values{}
	params.Add("public_id", publicID)
	params.Add("timestamp", strconv.FormatInt(timestamp, 10))
	params.Add("upload_preset", s.config.UploadPreset) // Must match Cloudinary preset

	// 2️⃣ Create HMAC-SHA1 signature
	mac := hmac.New(sha1.New, []byte(s.config.APISecret))
	mac.Write([]byte(params.Encode()))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	return &dto.UploadSignResponse{
		UploadURL:    fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/image/upload", s.config.CloudName),
		PublicID:     publicID,
		Timestamp:    timestamp,
		Signature:    signature,
		UploadPreset: s.config.UploadPreset,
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
