// internal/pkg/cloudinary/service.go
package cloudinary

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/aklesh-dev/artha/internal/config"
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// boolPtr converts bool to *bool for SDK params
func boolPtr(b bool) *bool { return &b }

// Service encapsulates Cloudinary SDK + config
// 🔒 APISecret is NEVER exposed outside this package
type Service struct {
	api *cloudinary.Cloudinary
	cfg config.CloudinaryConfig
}

// NewService initializes the Cloudinary client
func NewService(cfg config.CloudinaryConfig) (*Service, error) {
	cld, err := cloudinary.NewFromParams(cfg.CloudName, cfg.APIKey, cfg.APISecret)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Cloudinary: %w", err)
	}
	return &Service{api: cld, cfg: cfg}, nil
}

// UploadResult standardizes upload responses
type UploadResult struct {
	PublicID  string `json:"public_id"`
	SecureURL string `json:"secure_url"`
	Format    string `json:"format"`
	Bytes     int64  `json:"bytes"`
}

// UploadRaw uploads raw bytes (PDFs, docs) to Cloudinary
// resourceType: "raw" for PDFs, "image" for photos
func (s *Service) UploadRaw(ctx context.Context, data []byte, publicID, resourceType string, options map[string]string) (*UploadResult, error) {
	uploadParams := uploader.UploadParams{
		PublicID:     publicID,
		ResourceType: resourceType,
	}

	for key, value := range options {
		switch key {
		case "transformation":
			uploadParams.Transformation = value
		case "folder":
			uploadParams.Folder = value
		case "overwrite":
			uploadParams.Overwrite = boolPtr(value == "true")
		}
	}

	reader := bytes.NewReader(data)

	result, err := s.api.Upload.Upload(ctx, reader, uploadParams)
	if err != nil {
		return nil, fmt.Errorf("cloudinary upload failed for %s: %w", publicID, err)
	}

	return &UploadResult{
		PublicID:  result.PublicID,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Bytes:     int64(result.Bytes),
	}, nil
}

// GenerateUploadSignatureParams returns ALL params needed for direct browser upload
// ✅ Single method, encapsulated HMAC logic, APISecret never exposed
func (s *Service) GenerateUploadSignatureParams(publicID, resourceType, uploadPreset string) (map[string]string, error) {
	if s.cfg.APISecret == "" {
		return nil, fmt.Errorf("APISecret not configured in CloudinaryConfig")
	}

	timestamp := time.Now().Unix()
	preset := uploadPreset
	if preset == "" {
		preset = s.cfg.UploadPreset
	}

	// Build parameter string EXACTLY as Cloudinary expects for signing
	params := url.Values{}
	params.Add("public_id", publicID)
	params.Add("timestamp", strconv.FormatInt(timestamp, 10))
	params.Add("upload_preset", preset)
	if resourceType != "" && resourceType != "image" {
		params.Add("resource_type", resourceType)
	}

	// HMAC-SHA1 signature (APISecret stays PRIVATE inside this method)
	mac := hmac.New(sha1.New, []byte(s.cfg.APISecret))
	mac.Write([]byte(params.Encode()))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// Return everything the frontend needs in one map
	return map[string]string{
		"upload_url":    fmt.Sprintf("https://api.cloudinary.com/v1_1/%s/%s/upload", s.cfg.CloudName, resourceType),
		"public_id":     publicID,
		"signature":     signature,
		"timestamp":     strconv.FormatInt(timestamp, 10), // string for form data
		"upload_preset": preset,
		"resource_type": resourceType,
	}, nil
}

// GetCloudName returns the Cloudinary cloud name (safe for logging/debugging)
func (s *Service) GetCloudName() string {
	return s.cfg.CloudName
}
