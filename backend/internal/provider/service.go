/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/config"
	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
)

// Service implements business logic for providers
type Service struct {
	repo                        Repository
	logger                      *logging.Logger
	providerResolveMaxBatchSize int
	cfg                         *config.Config
}

// NewService creates a new provider service
func NewService(repo Repository, logger *logging.Logger, cfg *config.Config) *Service {
	return &Service{
		repo:                        repo,
		logger:                      logger,
		providerResolveMaxBatchSize: cfg.Provider.ProviderResolveMaxBatchSize,
		cfg:                         cfg,
	}
}

// ListProviders retrieves a paginated list of providers, returning only each provider's latest version
func (s *Service) ListProviders(ctx context.Context, filters ProviderFilters) ([]*ProviderVersion, *PaginationInfo, error) {
	// Validate filters
	if err := ValidateSearch(filters.Search); err != nil {
		return nil, nil, err
	}
	allowedHostingTypes := s.getAllowedHostingTypes()
	if err := ValidateHostingTypes(filters.HostingTypes, allowedHostingTypes); err != nil {
		return nil, nil, err
	}
	for _, outboundTemplate := range filters.OutboundTemplates {
		if err := ValidateOutboundTemplate(outboundTemplate); err != nil {
			return nil, nil, err
		}
	}

	// Validate and set defaults
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	if filters.Limit < constants.MinPageSize || filters.Limit > constants.MaxPageSize {
		filters.Limit = constants.DefaultPageSize
	}

	// Database filters to each provider's is_latest version, handles pagination,
	// and returns the total match count alongside the page in one call
	providers, total, err := s.repo.ListProviders(ctx, filters)
	if err != nil {
		return nil, nil, errs.SanitizeDatabaseError("listing providers")
	}

	pagination := &PaginationInfo{
		Offset:     filters.Offset,
		Limit:      filters.Limit,
		TotalItems: total,
		TotalPages: CalculateTotalPages(total, filters.Limit),
	}

	return providers, pagination, nil
}

// GetProviderWithLatestVersion retrieves the latest provider version (contains all provider data)
func (s *Service) GetProviderWithLatestVersion(ctx context.Context, name string) (*ProviderVersion, error) {
	latestVersion, err := s.repo.GetLatestProviderVersion(ctx, name)
	if err != nil {
		return nil, errs.ProviderVersionNotFound(name, "latest")
	}

	return latestVersion, nil
}

// ListProviderVersions retrieves versions for a provider
func (s *Service) ListProviderVersions(ctx context.Context, name string, offset, limit int) ([]*ProviderVersion, *PaginationInfo, error) {
	versions, err := s.repo.ListProviderVersions(ctx, name, offset, limit)
	if err != nil {
		return nil, nil, errs.NewDatabaseError("Failed to list versions", map[string]any{"error": err.Error()})
	}

	total, err := s.repo.CountProviderVersions(ctx, name)
	if err != nil {
		return nil, nil, errs.NewDatabaseError("Failed to count versions", map[string]any{"error": err.Error()})
	}

	pagination := &PaginationInfo{
		Offset:     offset,
		Limit:      limit,
		TotalItems: total,
		TotalPages: CalculateTotalPages(total, limit),
	}

	return versions, pagination, nil
}

// GetProviderVersion retrieves a specific provider version
func (s *Service) GetProviderVersion(ctx context.Context, name, version string) (*ProviderVersion, error) {
	providerVersion, err := s.repo.GetProviderVersion(ctx, name, version)
	if err != nil {
		return nil, errs.ProviderVersionNotFound(name, version)
	}

	return providerVersion, nil
}

// GetProviderDefinition retrieves the raw provider definition JSON
func (s *Service) GetProviderDefinition(ctx context.Context, name, version string) (json.RawMessage, error) {
	definitionYAML, err := s.repo.GetProviderDefinition(ctx, name, version)
	if err != nil {
		return nil, errs.ProviderDefinitionNotFound(name, version)
	}

	return []byte(definitionYAML), nil
}

// GetProviderGatewayTemplate retrieves the raw gateway template YAML
func (s *Service) GetProviderGatewayTemplate(ctx context.Context, name, version string) ([]byte, error) {
	gatewayTemplateYAML, err := s.repo.GetProviderGatewayTemplate(ctx, name, version)
	if err != nil {
		return nil, errs.ProviderTemplateNotFound(name, version)
	}

	return []byte(gatewayTemplateYAML), nil
}

// GetProviderPlatformTemplate retrieves the raw platform template JSON
func (s *Service) GetProviderPlatformTemplate(ctx context.Context, name, version string) (json.RawMessage, error) {
	platformTemplate, err := s.repo.GetProviderPlatformTemplate(ctx, name, version)
	if err != nil {
		return nil, errs.ProviderTemplateNotFound(name, version)
	}

	return platformTemplate, nil
}

// GetProviderIcon retrieves the icon of a provider version
func (s *Service) GetProviderIcon(ctx context.Context, name, version string) ([]byte, error) {
	// Optimized: fetch only icon column (not entire row)
	icon, err := s.repo.GetProviderIcon(ctx, name, version)
	if err != nil {
		return nil, err
	}

	return icon, nil
}

// getAllowedHostingTypes returns the combined list of allowed hosting types
func (s *Service) getAllowedHostingTypes() []string {
	hostingTypeSet := make(map[string]bool)

	// Add default hosting types
	for _, hostingType := range constants.DefaultProviderHostingTypes {
		hostingTypeSet[hostingType] = true
	}

	// Add additional hosting types from environment
	for _, hostingType := range s.cfg.Provider.AdditionalHostingTypes {
		if hostingType != "" {
			hostingTypeSet[hostingType] = true
		}
	}

	// Convert to sorted slice
	hostingTypes := make([]string, 0, len(hostingTypeSet))
	for hostingType := range hostingTypeSet {
		hostingTypes = append(hostingTypes, hostingType)
	}

	// Sort for consistent ordering
	sort.Strings(hostingTypes)

	return hostingTypes
}

// GetDistinctHostingTypes retrieves all allowed hosting types of providers
func (s *Service) GetDistinctHostingTypes(ctx context.Context) ([]string, error) {
	return s.getAllowedHostingTypes(), nil
}

// GetDistinctOutboundTemplates retrieves all unique outbound templates from providers
func (s *Service) GetDistinctOutboundTemplates(ctx context.Context) ([]string, error) {
	outboundTemplates, err := s.repo.GetDistinctOutboundTemplates(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("Failed to get distinct outbound templates", map[string]any{"error": err.Error()})
	}

	return outboundTemplates, nil
}

// ResolveProviderVersions resolves provider versions based on the provided requests
func (s *Service) ResolveProviderVersions(ctx context.Context, requests []*ProviderResolveRequest) ([]*ProviderResolveItem, error) {
	// Validate batch size
	if len(requests) > s.providerResolveMaxBatchSize {
		return nil, errs.NewValidationError(
			fmt.Sprintf("too many providers in batch (max %d)", s.providerResolveMaxBatchSize),
			map[string]any{
				"maxBatchSize": s.providerResolveMaxBatchSize,
				"provided":     len(requests),
			},
		)
	}

	// Validate each request
	for _, req := range requests {
		if err := ValidateProviderName(req.Name); err != nil {
			return nil, err
		}
		if err := ValidatePatchVersion(req.Version); err != nil {
			return nil, err
		}
		if err := ValidateVersionResolution(req.VersionResolution); err != nil {
			return nil, err
		}
	}

	if len(requests) == 0 {
		return []*ProviderResolveItem{}, nil
	}

	// Group requests by resolution strategy
	exactRequests := make([]ExactVersionRequest, 0)
	patchRequests := make([]PatchVersionRequest, 0)
	minorRequests := make([]MinorVersionRequest, 0)
	majorRequests := make([]string, 0)

	for _, req := range requests {
		switch req.VersionResolution {
		case VersionResolutionExact:
			exactRequests = append(exactRequests, ExactVersionRequest{
				Name:    req.Name,
				Version: req.Version,
			})
		case VersionResolutionPatch:
			// Parse version to extract major.minor
			parts := strings.Split(req.Version, ".")
			if len(parts) < constants.MinVersionComponents {
				return nil, errs.NewValidationError("invalid version format for patch resolution", map[string]any{
					"provider": req.Name,
					"version":  req.Version,
					"expected": "major.minor.patch",
				})
			}
			major, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, errs.NewValidationError("invalid major version", map[string]any{
					"provider": req.Name,
					"version":  req.Version,
				})
			}
			minor, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, errs.NewValidationError("invalid minor version", map[string]any{
					"provider": req.Name,
					"version":  req.Version,
				})
			}
			patchRequests = append(patchRequests, PatchVersionRequest{
				Name:         req.Name,
				MajorVersion: int32(major),
				MinorVersion: int32(minor),
			})
		case VersionResolutionMinor:
			// Parse version to extract major
			parts := strings.Split(req.Version, ".")
			if len(parts) < constants.MinVersionComponents {
				return nil, errs.NewValidationError("invalid version format for minor resolution", map[string]any{
					"provider": req.Name,
					"version":  req.Version,
					"expected": "major.minor.patch",
				})
			}
			major, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, errs.NewValidationError("invalid major version", map[string]any{
					"provider": req.Name,
					"version":  req.Version,
				})
			}
			minorRequests = append(minorRequests, MinorVersionRequest{
				Name:         req.Name,
				MajorVersion: int32(major),
			})
		case VersionResolutionMajor:
			majorRequests = append(majorRequests, req.Name)
		}
	}

	// Define result type for parallel processing
	type resolveResult struct {
		resolved []ResolveProviderVersion
		err      error
	}

	// Execute resolution queries in parallel for better performance
	resultsChan := make(chan resolveResult, constants.ProviderResolveChannelBuffer)

	var wg sync.WaitGroup

	// Process exact versions
	if len(exactRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetProviderVersionsByExact(ctx, exactRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process patch versions
	if len(patchRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetProviderVersionsByLatestPatch(ctx, patchRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process minor versions
	if len(minorRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetProviderVersionsByLatestMinor(ctx, minorRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process major versions
	if len(majorRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetProviderVersionsByLatestMajor(ctx, majorRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Close channel after all goroutines complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	var allResolved []ResolveProviderVersion

	// Collect all results and check for errors
	for result := range resultsChan {
		if result.err != nil {
			return nil, errs.SanitizeDatabaseError("resolving provider versions")
		}
		allResolved = append(allResolved, result.resolved...)
	}

	// Convert to response format
	response := make([]*ProviderResolveItem, 0, len(allResolved))
	for _, rpv := range allResolved {
		response = append(response, &ProviderResolveItem{
			Name:    rpv.ProviderName,
			Version: rpv.Version,
		})
	}

	return response, nil
}

// New methods for two-table architecture logic

// ReleaseProviderVersion handles PROVIDER RELEASE flow (definition storage)
// This creates a patch version entry with the provider definition
func (s *Service) ReleaseProviderVersion(ctx context.Context, providerName, version, definitionYAML, gatewayTemplateYAML string, platformTemplate json.RawMessage, requestID string) error {
	s.logger.Info("Processing provider RELEASE (definition storage)",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("definition_size", len(definitionYAML)))

	// Validate version format (should be x.x.x for release)
	if err := ValidatePatchVersion(version); err != nil {
		s.logger.Error("Version format validation failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	// Check if patch version already exists
	patchExists, err := s.repo.CheckPatchVersionExists(ctx, providerName, version)
	if err != nil {
		s.logger.Error("Failed to check existing patch version",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}
	if patchExists {
		s.logger.Warn("Patch version already exists",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID))
		return errs.NewConflictError(errs.CodeConflictError, "Provider version already released", map[string]any{
			"providerName": providerName,
			"version":      version,
		})
	}

	// Create patch version with definition
	now := time.Now()
	patchVersionData := &ProviderPatchVersion{
		ProviderName:        providerName,
		Version:             version,             // x.x.x format
		DefinitionYAML:      definitionYAML,      // Store the provider definition
		GatewayTemplateYAML: gatewayTemplateYAML, // Store the templates generated from it
		PlatformTemplate:    platformTemplate,
		ReleaseDate:         &now,
	}

	_, err = s.repo.CreatePatchVersion(ctx, patchVersionData)
	if err != nil {
		s.logger.Error("Failed to create patch version",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	s.logger.Info("Provider version released successfully",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	return nil
}

// UpsertProviderMinorVersion upserts a provider minor version
func (s *Service) UpsertProviderMinorVersion(ctx context.Context, version *ProviderMinorVersion) (*ProviderMinorVersion, error) {
	return s.repo.UpsertProviderMinorVersion(ctx, version)
}

// BeginTx starts a new database transaction
func (s *Service) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return s.repo.BeginTx(ctx)
}

// UpsertProviderMinorVersionTx upserts a provider minor version within an existing transaction
func (s *Service) UpsertProviderMinorVersionTx(ctx context.Context, tx pgx.Tx, version *ProviderMinorVersion) (*ProviderMinorVersion, error) {
	return s.repo.UpsertProviderMinorVersionTx(ctx, tx, version)
}

// DeleteProviderModelsByVersionIDTx removes all models for a specific version within an existing transaction
func (s *Service) DeleteProviderModelsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error {
	return s.repo.DeleteProviderModelsByVersionIDTx(ctx, tx, versionID)
}

// UpsertProviderModelTx creates or updates a model within an existing transaction
func (s *Service) UpsertProviderModelTx(ctx context.Context, tx pgx.Tx, model *ProviderModel) (*ProviderModel, error) {
	return s.repo.UpsertProviderModelTx(ctx, tx, model)
}

// AcquireAdvisoryLock acquires a transaction-scoped advisory lock to prevent concurrent access to the same provider version
func (s *Service) AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, providerName, version string) error {
	return s.repo.AcquireAdvisoryLock(ctx, tx, providerName, version)
}
