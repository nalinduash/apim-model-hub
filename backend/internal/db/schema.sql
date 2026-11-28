-- ==============================================================================
-- Model Hub Database Schema (Two Table Architecture)
-- ==============================================================================
-- 
-- This schema implements a two-table design for provider version management:
-- 1. provider_minor_version: Stores metadata shared across patch versions
-- 2. provider_patch_version: Stores patch-specific data and enables resolution
-- 3. provider_models: Stores the models linked to minor versions
-- 
-- Key Features:
-- - Semantic version validation and cross-table consistency
-- - Automatic timestamp management with smart triggers  
-- - Full-text search with generated tsvector columns
-- - Atomic is_latest version management
-- - Optimized indexes for high-performance queries
-- ==============================================================================

-- ==============================================================================
-- UTILITY FUNCTIONS
-- ==============================================================================

-- Smart timestamp update function (only updates when data actually changes)
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW IS DISTINCT FROM OLD THEN
        NEW.updated_at = NOW();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


-- ==============================================================================
-- TABLES
-- ==============================================================================

-- Provider minor version table with metadata (shared across patch versions)
CREATE TABLE IF NOT EXISTS provider_minor_version (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Version Identity
    provider_name VARCHAR(64) NOT NULL,
    minor_version VARCHAR(50) NOT NULL CHECK (minor_version ~ '^\d+\.\d+$'),
    is_latest BOOLEAN DEFAULT FALSE,
    
    -- Business Metadata
    display_name VARCHAR(100) NOT NULL,
    provider VARCHAR(100) NOT NULL,
    description TEXT,
    hosting VARCHAR(100) NOT NULL,
    outbound_template VARCHAR(100) NOT NULL,
    icon BYTEA,

    -- Connection Details (auth and links are passed through as published)
    default_url VARCHAR(1000),
    auth JSONB,
    links JSONB,

    -- Certification
    certification_level VARCHAR(20),
    certification_since VARCHAR(40),

    -- Models and Metadata Checksums
    models_checksum VARCHAR(64),
    metadata_checksum VARCHAR(64),

    -- Search Optimization (generated columns for efficient full-text search)
    display_name_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', display_name)) STORED,
    description_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', coalesce(description, ''))) STORED,
    
    -- Audit Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(provider_name, minor_version)
);

-- Provider patch version table with patch-specific data (independent of minor version)
CREATE TABLE IF NOT EXISTS provider_patch_version (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Provider Identity (independent - no foreign key)
    provider_name VARCHAR(64) NOT NULL,
    
    -- Version Identity (format: major.minor.patch)
    version VARCHAR(50) NOT NULL CHECK (version ~ '^\d+\.\d+\.\d+$'),
    
    -- Provider Definition (moved from minor version)
    definition_yaml TEXT NOT NULL,

    -- Templates generated from the definition
    gateway_template_yaml TEXT NOT NULL,
    platform_template JSONB,
    
    -- Patch-specific Metadata
    release_date DATE,
    
    -- Computed Semantic Version Parts (auto-parsed from version string)
    major_version INT GENERATED ALWAYS AS (
        CASE 
            WHEN version ~ '^\d+\.\d+\.\d+$' THEN split_part(version, '.', 1)::INT 
            ELSE NULL 
        END
    ) STORED,
    minor_version INT GENERATED ALWAYS AS (
        CASE 
            WHEN version ~ '^\d+\.\d+\.\d+$' THEN split_part(version, '.', 2)::INT 
            ELSE NULL 
        END
    ) STORED,
    patch_version INT GENERATED ALWAYS AS (
        CASE 
            WHEN version ~ '^\d+\.\d+\.\d+$' THEN split_part(version, '.', 3)::INT 
            ELSE NULL 
        END
    ) STORED,
    -- Computed minor version string for efficient joins (e.g., "1.0.1" -> "1.0")
    minor_version_string VARCHAR(50) GENERATED ALWAYS AS (
        CASE 
            WHEN version ~ '^\d+\.\d+\.\d+$' THEN split_part(version, '.', 1) || '.' || split_part(version, '.', 2)
            ELSE NULL 
        END
    ) STORED,
    
    -- Audit Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(provider_name, version)
);

-- Provider models table (references provider_minor_version directly)
CREATE TABLE IF NOT EXISTS provider_models (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Foreign Key to Minor Version
    provider_minor_version_id INTEGER NOT NULL REFERENCES provider_minor_version(id) ON DELETE CASCADE,
    
    -- Model Identity
    model_name VARCHAR(255) NOT NULL,
    
    -- Model Metadata
    status VARCHAR(20) NOT NULL,
    source VARCHAR(255),
    checked_on VARCHAR(40),
    deprecation_date VARCHAR(40),
    successor VARCHAR(255),
    pricing JSONB NOT NULL DEFAULT '{}'::JSONB, -- The gateway's model_prices.json entry, as published

    -- Computed Sort Keys (a missing or non-numeric value is NULL, and sorts last)
    input_cost_per_token DOUBLE PRECISION GENERATED ALWAYS AS (
        CASE WHEN jsonb_typeof(pricing -> 'input_cost_per_token') = 'number'
             THEN (pricing ->> 'input_cost_per_token')::DOUBLE PRECISION END
    ) STORED,
    output_cost_per_token DOUBLE PRECISION GENERATED ALWAYS AS (
        CASE WHEN jsonb_typeof(pricing -> 'output_cost_per_token') = 'number'
             THEN (pricing ->> 'output_cost_per_token')::DOUBLE PRECISION END
    ) STORED,
    max_input_tokens DOUBLE PRECISION GENERATED ALWAYS AS (
        CASE WHEN jsonb_typeof(pricing -> 'max_input_tokens') = 'number'
             THEN (pricing ->> 'max_input_tokens')::DOUBLE PRECISION END
    ) STORED,
    
    -- Audit Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(provider_minor_version_id, model_name)
);

-- ==============================================================================
-- TRIGGERS
-- ==============================================================================

-- Auto-update triggers for all tables with updated_at columns
DROP TRIGGER IF EXISTS update_provider_minor_version_updated_at ON provider_minor_version;
CREATE TRIGGER update_provider_minor_version_updated_at 
    BEFORE UPDATE ON provider_minor_version 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_provider_patch_version_updated_at ON provider_patch_version;
CREATE TRIGGER update_provider_patch_version_updated_at 
    BEFORE UPDATE ON provider_patch_version 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_provider_models_updated_at ON provider_models;
CREATE TRIGGER update_provider_models_updated_at 
    BEFORE UPDATE ON provider_models 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- INDEXES
-- ==============================================================================

-- ------------------------------------------------------------------------------
-- Provider Minor Version Indexes
-- ------------------------------------------------------------------------------

-- Unique constraint for latest version per provider (prevents multiple latest)
CREATE UNIQUE INDEX IF NOT EXISTS idx_provider_minor_version_latest_unique 
    ON provider_minor_version (provider_name) WHERE is_latest = TRUE;

-- Lookup by provider name and minor version
CREATE INDEX IF NOT EXISTS idx_provider_minor_version_name_version 
    ON provider_minor_version (provider_name, minor_version);

-- Chronological ordering
CREATE INDEX IF NOT EXISTS idx_provider_minor_version_created_at 
    ON provider_minor_version (created_at DESC);

-- Search and filtering indexes (scoped to latest versions for performance)
CREATE INDEX IF NOT EXISTS idx_provider_minor_version_hosting
    ON provider_minor_version (hosting) WHERE is_latest = TRUE;

CREATE INDEX IF NOT EXISTS idx_provider_minor_version_outbound_template
    ON provider_minor_version (outbound_template) WHERE is_latest = TRUE;

-- Full-text search indexes
CREATE INDEX IF NOT EXISTS idx_provider_minor_version_display_name_search
    ON provider_minor_version USING gin(display_name_tsvector) WHERE is_latest = TRUE;

CREATE INDEX IF NOT EXISTS idx_provider_minor_version_description_search
    ON provider_minor_version USING gin(description_tsvector) WHERE is_latest = TRUE;

-- ------------------------------------------------------------------------------
-- Provider Patch Version Indexes  
-- ------------------------------------------------------------------------------

-- Primary resolution index (latest patch by provider name)
CREATE INDEX IF NOT EXISTS idx_provider_patch_version_semver 
    ON provider_patch_version (provider_name, major_version DESC, minor_version DESC, patch_version DESC);

-- ------------------------------------------------------------------------------
-- Provider Models Indexes
-- ------------------------------------------------------------------------------

-- Model lookup within provider
CREATE INDEX IF NOT EXISTS idx_provider_models_name
    ON provider_models (provider_minor_version_id, model_name);

-- Model filters
CREATE INDEX IF NOT EXISTS idx_provider_models_status
    ON provider_models (status);
