-- Main land assessment table
CREATE TABLE IF NOT EXISTS land_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id UUID NOT NULL REFERENCES cases(id) ON DELETE RESTRICT,
    
    -- Measurement system toggle
    measurement_system VARCHAR(10) NOT NULL CHECK (measurement_system IN ('terai', 'hilly')),
    
    -- Raw input units (stored as JSONB for flexibility)
    raw_units JSONB NOT NULL,  -- e.g., {"bigha":2,"katha":3,"dhur":12.5} OR {"ropani":1,"aana":4,"paisa":2,"dam":3}
    
    -- Calculated values (for quick queries + audit)
    total_sqft NUMERIC(15,4) NOT NULL,
    conversion_factor NUMERIC(10,2) NOT NULL,  -- 3645.0 or 5476.0 (or district override)
    
    -- Valuation results
    government_valuation NUMERIC(15,2),
    commercial_valuation NUMERIC(15,2),
    fair_market_value NUMERIC(15,2),
    distress_value NUMERIC(15,2),
    
    -- Metadata
    valuation_rules_version VARCHAR(20) NOT NULL DEFAULT 'v1.0',
    district_code VARCHAR(10),  -- For district-specific conversion factors
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Indexes for fast lookup
CREATE INDEX IF NOT EXISTS idx_land_case_id ON land_assessments(case_id);
CREATE INDEX IF NOT EXISTS idx_land_system ON land_assessments(measurement_system);
CREATE INDEX IF NOT EXISTS idx_land_district ON land_assessments(district_code);

-- JSONB index for querying raw_units content (advanced use cases)
CREATE INDEX IF NOT EXISTS idx_land_raw_units ON land_assessments USING GIN (raw_units);