-- Generated reports table
CREATE TABLE IF NOT EXISTS reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id UUID NOT NULL REFERENCES cases(id) ON DELETE RESTRICT,
    
    -- Template versioning
    template_name VARCHAR(50) NOT NULL DEFAULT 'valuation_v1',
    template_version VARCHAR(20) NOT NULL DEFAULT 'v1.0',
    
    -- PDF storage
    cloudinary_public_id VARCHAR(255) UNIQUE,
    pdf_secure_url TEXT,
    pdf_bytes BIGINT,
    
    -- Generation metadata
    generated_by UUID REFERENCES users(id),  -- Future: link to admin user
    generated_at TIMESTAMP WITH TIME ZONE,
    
    -- Status tracking
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'generating', 'completed', 'failed')),
    error_message TEXT,
    
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_reports_case_id ON reports(case_id);
CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status);
CREATE INDEX IF NOT EXISTS idx_reports_template ON reports(template_name, template_version);