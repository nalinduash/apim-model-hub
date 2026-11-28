-- ==============================================================================
-- Policy Hub Database Schema (Two Table Architecture)
-- ==============================================================================
-- 
-- This schema implements a two-table design for policy version management:
-- 1. policy_minor_version: Stores metadata shared across patch versions
-- 2. policy_patch_version: Stores patch-specific data and enables resolution
-- 3. policy_docs: Stores documentation pages linked to minor versions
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

-- Policy minor version table with metadata (shared across patch versions)
CREATE TABLE IF NOT EXISTS policy_minor_version (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Version Identity
    policy_name VARCHAR(64) NOT NULL,
    minor_version VARCHAR(50) NOT NULL CHECK (minor_version ~ '^\d+\.\d+$'),
    is_latest BOOLEAN DEFAULT FALSE,
    
    -- Business Metadata
    display_name VARCHAR(100) NOT NULL,
    provider VARCHAR(100) NOT NULL,
    description TEXT,
    categories JSONB,
    logo_path VARCHAR(255),
    banner_path VARCHAR(255),

    -- Documentation Checksums and Index
    docs_checksum VARCHAR(64),
    metadata_checksum VARCHAR(64),
    docs_index JSONB,
    doc_version INTEGER NOT NULL DEFAULT 1,

    -- Search Optimization (generated columns for efficient full-text search)
    display_name_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', display_name)) STORED,
    description_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', coalesce(description, ''))) STORED,
    
    -- Audit Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(policy_name, minor_version),
    UNIQUE(policy_name, minor_version, doc_version)
);

-- Policy patch version table with patch-specific data (independent of minor version)
CREATE TABLE IF NOT EXISTS policy_patch_version (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Policy Identity (independent - no foreign key)
    policy_name VARCHAR(64) NOT NULL,
    
    -- Version Identity (format: major.minor.patch)
    version VARCHAR(50) NOT NULL CHECK (version ~ '^\d+\.\d+\.\d+$'),
    
    -- Policy Definition (moved from minor version)
    definition_yaml TEXT NOT NULL,
    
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
    UNIQUE(policy_name, version)
);

-- Policy documentation table (references policy_minor_version directly)
CREATE TABLE IF NOT EXISTS policy_docs (
    -- Primary Key
    id SERIAL PRIMARY KEY,
    
    -- Foreign Key to Minor Version
    policy_minor_version_id INTEGER NOT NULL REFERENCES policy_minor_version(id) ON DELETE CASCADE,
    
    -- Documentation Content
    page VARCHAR(50) NOT NULL,
    content_url VARCHAR(1000) NOT NULL,
    extracted_text TEXT NOT NULL, -- Plain text extracted from markdown for search
    
    -- Search Optimization (generated search vector)
    content_tsvector tsvector GENERATED ALWAYS AS (to_tsvector('english', extracted_text)) STORED,
    
    -- Audit Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(policy_minor_version_id, page)
);

-- ==============================================================================
-- TRIGGERS
-- ==============================================================================

-- Auto-update triggers for all tables with updated_at columns
DROP TRIGGER IF EXISTS update_policy_minor_version_updated_at ON policy_minor_version;
CREATE TRIGGER update_policy_minor_version_updated_at 
    BEFORE UPDATE ON policy_minor_version 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_policy_patch_version_updated_at ON policy_patch_version;
CREATE TRIGGER update_policy_patch_version_updated_at 
    BEFORE UPDATE ON policy_patch_version 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_policy_docs_updated_at ON policy_docs;
CREATE TRIGGER update_policy_docs_updated_at 
    BEFORE UPDATE ON policy_docs 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- INDEXES
-- ==============================================================================

-- ------------------------------------------------------------------------------
-- Policy Minor Version Indexes
-- ------------------------------------------------------------------------------

-- Unique constraint for latest version per policy (prevents multiple latest)
CREATE UNIQUE INDEX IF NOT EXISTS idx_policy_minor_version_latest_unique 
    ON policy_minor_version (policy_name) WHERE is_latest = TRUE;

-- Lookup by policy name and minor version
CREATE INDEX IF NOT EXISTS idx_policy_minor_version_name_version 
    ON policy_minor_version (policy_name, minor_version);

-- Chronological ordering
CREATE INDEX IF NOT EXISTS idx_policy_minor_version_created_at 
    ON policy_minor_version (created_at DESC);

-- Search and filtering indexes (scoped to latest versions for performance)
CREATE INDEX IF NOT EXISTS idx_policy_minor_version_categories_gin
    ON policy_minor_version USING gin (categories) WHERE is_latest = TRUE;

CREATE INDEX IF NOT EXISTS idx_policy_minor_version_provider 
    ON policy_minor_version (provider) WHERE is_latest = TRUE;

-- Full-text search indexes
CREATE INDEX IF NOT EXISTS idx_policy_minor_version_display_name_search
    ON policy_minor_version USING gin(display_name_tsvector) WHERE is_latest = TRUE;

CREATE INDEX IF NOT EXISTS idx_policy_minor_version_description_search
    ON policy_minor_version USING gin(description_tsvector) WHERE is_latest = TRUE;

-- ------------------------------------------------------------------------------
-- Policy Patch Version Indexes  
-- ------------------------------------------------------------------------------

-- Primary resolution index (latest patch by policy name)
CREATE INDEX IF NOT EXISTS idx_policy_patch_version_semver 
    ON policy_patch_version (policy_name, major_version DESC, minor_version DESC, patch_version DESC);

-- ------------------------------------------------------------------------------
-- Policy Documentation Indexes
-- ------------------------------------------------------------------------------

-- Page lookup within policy
CREATE INDEX IF NOT EXISTS idx_policy_docs_page 
    ON policy_docs (policy_minor_version_id, page);

-- Full-text search on documentation content
CREATE INDEX IF NOT EXISTS idx_policy_docs_search 
    ON policy_docs USING gin(content_tsvector);
