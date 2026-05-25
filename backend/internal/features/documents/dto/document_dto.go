package dto

// ConfirmUploadRequest validates the payload sent AFTER frontend uploads to Cloudinary
type ConfirmUploadRequest struct {
	DocumentType string `json:"document_type" binding:"required,oneof=patra lalpurja"`
	PublicID     string `json:"public_id" binding:"required"`
	SecureURL    string `json:"secure_url" binding:"required,url"`
	Format       string `json:"format" binding:"required,max=10"`
	Bytes        int64  `json:"bytes" binding:"required,gt=0"`
}

// UploadSignResponse is what frontend receives to perform direct upload
type UploadSignResponse struct {
	UploadURL    string `json:"upload_url"`
	PublicID     string `json:"public_id"`
	Signature    string `json:"signature"`
	Timestamp    string `json:"timestamp"`
	UploadPreset string `json:"upload_preset"`
}
