/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package policy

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

	"github.com/wso2/policyhub/internal/config"
	"github.com/wso2/policyhub/internal/constants"
	"github.com/wso2/policyhub/internal/errs"
	"github.com/wso2/policyhub/internal/logging"
	"github.com/wso2/policyhub/internal/url"
)

// Service implements business logic for policies
type Service struct {
	repo                      Repository
	logger                    *logging.Logger
	urlService                *url.Service
	policyResolveMaxBatchSize int
	cfg                       *config.Config
}

// NewService creates a new policy service
func NewService(repo Repository, logger *logging.Logger, urlService *url.Service, cfg *config.Config) *Service {
	return &Service{
		repo:                      repo,
		logger:                    logger,
		urlService:                urlService,
		policyResolveMaxBatchSize: cfg.Policy.PolicyResolveMaxBatchSize,
		cfg:                       cfg,
	}
}

// ListPolicies retrieves a paginated list of policies, returning only each policy's latest version
func (s *Service) ListPolicies(ctx context.Context, filters PolicyFilters) ([]*PolicyVersion, *PaginationInfo, error) {
	// Validate filters
	if err := ValidateSearch(filters.Search); err != nil {
		return nil, nil, err
	}
	allowedCategories := s.getAllowedCategories()
	if err := ValidateCategories(filters.Categories, allowedCategories); err != nil {
		return nil, nil, err
	}
	for _, provider := range filters.Providers {
		if err := ValidateProvider(provider); err != nil {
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

	// Database filters to each policy's is_latest version, handles pagination,
	// and returns the total match count alongside the page in one call
	policies, total, err := s.repo.ListPolicies(ctx, filters)
	if err != nil {
		return nil, nil, errs.SanitizeDatabaseError("listing policies")
	}

	pagination := &PaginationInfo{
		Offset:     filters.Offset,
		Limit:      filters.Limit,
		TotalItems: total,
		TotalPages: CalculateTotalPages(total, filters.Limit),
	}

	return policies, pagination, nil
}

// GetPolicyWithLatestVersion retrieves the latest policy version (contains all policy data)
func (s *Service) GetPolicyWithLatestVersion(ctx context.Context, name string) (*PolicyVersion, error) {
	latestVersion, err := s.repo.GetLatestPolicyVersion(ctx, name)
	if err != nil {
		return nil, errs.PolicyVersionNotFound(name, "latest")
	}

	return latestVersion, nil
}

// ListPolicyVersions retrieves versions for a policy
func (s *Service) ListPolicyVersions(ctx context.Context, name string, offset, limit int) ([]*PolicyVersion, *PaginationInfo, error) {
	versions, err := s.repo.ListPolicyVersions(ctx, name, offset, limit)
	if err != nil {
		return nil, nil, errs.NewDatabaseError("Failed to list versions", map[string]any{"error": err.Error()})
	}

	total, err := s.repo.CountPolicyVersions(ctx, name)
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

// GetPolicyVersion retrieves a specific policy version
func (s *Service) GetPolicyVersion(ctx context.Context, name, version string) (*PolicyVersion, error) {
	policyVersion, err := s.repo.GetPolicyVersion(ctx, name, version)
	if err != nil {
		return nil, errs.PolicyVersionNotFound(name, version)
	}

	return policyVersion, nil
}

// GetPolicyDefinition retrieves the raw policy definition JSON
func (s *Service) GetPolicyDefinition(ctx context.Context, name, version string) (json.RawMessage, error) {
	definitionYAML, err := s.repo.GetPolicyDefinition(ctx, name, version)
	if err != nil {
		return nil, errs.PolicyDefinitionNotFound(name, version)
	}

	return []byte(definitionYAML), nil
}

// DocsIndexInfo represents documentation index information
type DocsIndexInfo struct {
	DocsIndex   *DocsIndex
	StoragePath string
	DocVersion  int32
}

// GetDocsIndex retrieves the documentation index for a policy version
// Returns the docs_index along with the relative storage path and base URL
func (s *Service) GetDocsIndex(ctx context.Context, name, version string) (*DocsIndexInfo, error) {
	// Optimized: fetch only docs_index column (not entire row)
	docsIndexInfo, err := s.repo.GetDocsIndex(ctx, name, version)
	if err != nil {
		return nil, err
	}

	docsIndexInfo.StoragePath = s.urlService.GenerateDocsStoragePath(name, version, docsIndexInfo.DocVersion)

	return docsIndexInfo, nil
}

// getAllowedCategories returns the combined list of allowed categories
func (s *Service) getAllowedCategories() []string {
	categorySet := make(map[string]bool)

	// Add default categories
	for _, cat := range constants.DefaultPolicyCategories {
		categorySet[cat] = true
	}

	// Add additional categories from environment
	for _, cat := range s.cfg.Policy.AdditionalCategories {
		if cat != "" {
			categorySet[cat] = true
		}
	}

	// Convert to sorted slice
	categories := make([]string, 0, len(categorySet))
	for cat := range categorySet {
		categories = append(categories, cat)
	}

	// Sort for consistent ordering
	sort.Strings(categories)

	return categories
}

// GetDistinctCategories retrieves all unique categories from policies
func (s *Service) GetDistinctCategories(ctx context.Context) ([]string, error) {
	return s.getAllowedCategories(), nil
}

// GetDistinctProviders retrieves all unique providers from policies
func (s *Service) GetDistinctProviders(ctx context.Context) ([]string, error) {
	providers, err := s.repo.GetDistinctProviders(ctx)
	if err != nil {
		return nil, errs.NewDatabaseError("Failed to get distinct providers", map[string]any{"error": err.Error()})
	}

	return providers, nil
}

// ResolvePolicyVersions resolves policy versions based on the provided requests
func (s *Service) ResolvePolicyVersions(ctx context.Context, requests []*PolicyResolveRequest) ([]*PolicyResolveItem, error) {
	// Validate batch size
	if len(requests) > s.policyResolveMaxBatchSize {
		return nil, errs.NewValidationError(
			fmt.Sprintf("too many policies in batch (max %d)", s.policyResolveMaxBatchSize),
			map[string]any{
				"maxBatchSize": s.policyResolveMaxBatchSize,
				"provided":     len(requests),
			},
		)
	}

	// Validate each request
	for _, req := range requests {
		if err := ValidatePolicyName(req.Name); err != nil {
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
		return []*PolicyResolveItem{}, nil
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
					"policy":   req.Name,
					"version":  req.Version,
					"expected": "major.minor.patch",
				})
			}
			major, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, errs.NewValidationError("invalid major version", map[string]any{
					"policy":  req.Name,
					"version": req.Version,
				})
			}
			minor, err := strconv.Atoi(parts[1])
			if err != nil {
				return nil, errs.NewValidationError("invalid minor version", map[string]any{
					"policy":  req.Name,
					"version": req.Version,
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
					"policy":   req.Name,
					"version":  req.Version,
					"expected": "major.minor.patch",
				})
			}
			major, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, errs.NewValidationError("invalid major version", map[string]any{
					"policy":  req.Name,
					"version": req.Version,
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
		resolved []ResolvePolicyVersion
		err      error
	}

	// Execute resolution queries in parallel for better performance
	resultsChan := make(chan resolveResult, constants.PolicyResolveChannelBuffer)

	var wg sync.WaitGroup

	// Process exact versions
	if len(exactRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetPolicyVersionsByExact(ctx, exactRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process patch versions
	if len(patchRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetPolicyVersionsByLatestPatch(ctx, patchRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process minor versions
	if len(minorRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetPolicyVersionsByLatestMinor(ctx, minorRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Process major versions
	if len(majorRequests) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resolved, err := s.repo.BulkGetPolicyVersionsByLatestMajor(ctx, majorRequests)
			resultsChan <- resolveResult{resolved: resolved, err: err}
		}()
	}

	// Close channel after all goroutines complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	var allResolved []ResolvePolicyVersion

	// Collect all results and check for errors
	for result := range resultsChan {
		if result.err != nil {
			return nil, errs.SanitizeDatabaseError("resolving policy versions")
		}
		allResolved = append(allResolved, result.resolved...)
	}

	// Convert to response format
	response := make([]*PolicyResolveItem, 0, len(allResolved))
	for _, rpv := range allResolved {
		response = append(response, &PolicyResolveItem{
			Name:    rpv.PolicyName,
			Version: rpv.Version,
		})
	}

	return response, nil
}

// GenerateAssetURL converts a relative asset path to a complete asset URL
func (s *Service) GenerateAssetURL(policy *PolicyVersion, relativePath *string) *string {
	if relativePath == nil || *relativePath == "" {
		return nil
	}

	if s.urlService == nil {
		// Fallback to relative path if URL service not available
		return relativePath
	}

	fullURL := s.urlService.GenerateAssetURL(policy.PolicyName, policy.Version, policy.DocVersion, *relativePath)
	return &fullURL
}

// New methods for two-table architecture logic

// ReleasePolicyVersion handles POLICY RELEASE flow (definition storage)
// This creates a patch version entry with the policy definition
func (s *Service) ReleasePolicyVersion(ctx context.Context, policyName, version, definitionYAML, requestID string) error {
	s.logger.Info("Processing policy RELEASE (definition storage)",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("definition_size", len(definitionYAML)))

	// Validate version format (should be x.x.x for release)
	if err := ValidatePatchVersion(version); err != nil {
		s.logger.Error("Version format validation failed",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	// Check if patch version already exists
	patchExists, err := s.repo.CheckPatchVersionExists(ctx, policyName, version)
	if err != nil {
		s.logger.Error("Failed to check existing patch version",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}
	if patchExists {
		s.logger.Warn("Patch version already exists",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID))
		return errs.NewConflictError(errs.CodeConflictError, "Policy version already released", map[string]any{
			"policyName": policyName,
			"version":    version,
		})
	}

	// Create patch version with definition
	now := time.Now()
	patchVersionData := &PolicyPatchVersion{
		PolicyName:     policyName,
		Version:        version,        // x.x.x format
		DefinitionYAML: definitionYAML, // Store the policy definition
		ReleaseDate:    &now,
	}

	_, err = s.repo.CreatePatchVersion(ctx, patchVersionData)
	if err != nil {
		s.logger.Error("Failed to create patch version",
			zap.String("policy_name", policyName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	s.logger.Info("Policy version released successfully",
		zap.String("policy_name", policyName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	return nil
}

// UpsertPolicyMinorVersion upserts a policy minor version
func (s *Service) UpsertPolicyMinorVersion(ctx context.Context, version *PolicyMinorVersion) (*PolicyMinorVersion, error) {
	return s.repo.UpsertPolicyMinorVersion(ctx, version)
}

// BeginTx starts a new database transaction
func (s *Service) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return s.repo.BeginTx(ctx)
}

// UpsertPolicyMinorVersionTx upserts a policy minor version within an existing transaction
func (s *Service) UpsertPolicyMinorVersionTx(ctx context.Context, tx pgx.Tx, version *PolicyMinorVersion) (*PolicyMinorVersion, error) {
	return s.repo.UpsertPolicyMinorVersionTx(ctx, tx, version)
}

// DeletePolicyDocsByVersionIDTx removes all documentation for a specific version within an existing transaction
func (s *Service) DeletePolicyDocsByVersionIDTx(ctx context.Context, tx pgx.Tx, versionID int32) error {
	return s.repo.DeletePolicyDocsByVersionIDTx(ctx, tx, versionID)
}

// UpsertPolicyDocTx creates or updates a documentation page within an existing transaction
func (s *Service) UpsertPolicyDocTx(ctx context.Context, tx pgx.Tx, doc *PolicyDoc) (*PolicyDoc, error) {
	return s.repo.UpsertPolicyDocTx(ctx, tx, doc)
}

// AcquireAdvisoryLock acquires a transaction-scoped advisory lock to prevent concurrent access to the same policy version
func (s *Service) AcquireAdvisoryLock(ctx context.Context, tx pgx.Tx, policyName, version string) error {
	return s.repo.AcquireAdvisoryLock(ctx, tx, policyName, version)
}
