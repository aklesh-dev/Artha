CREATE TABLE IF NOT EXISTS documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id UUID NOT NULL REFERENCES cases(id) ON DELETE RESTRICT,
    document_type VARCHAR(20) NOT NULL CHECK (document_type IN ('patra', 'lalpurja')),
    public_id VARCHAR(255) NOT NULL UNIQUE,
    secure_url TEXT NOT NULL,
    format VARCHAR(10) NOT NULL,
    bytes BIGINT NOT NULL CHECK (bytes > 0),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for fast case lookup
CREATE INDEX IF NOT EXISTS idx_documents_case_id ON documents(case_id);