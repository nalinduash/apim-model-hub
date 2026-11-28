/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
)

// Update type constants
const (
	UpdateTypeNoChange     = "NO_CHANGE"
	UpdateTypeMetadataOnly = "METADATA_ONLY_UPDATE"
	UpdateTypeFullUpdate   = "FULL_UPDATE"
)

// Service handles synchronization operations for providers and models
type Service struct {
	logger          *logging.Logger
	providerService *provider.Service
}

// NewService creates a new instance of the sync service
func NewService(logger *logging.Logger, providerService *provider.Service) *Service {
	return &Service{
		logger:          logger,
		providerService: providerService,
	}
}

// CreateProvider publishes a provider minor version with its models
// Implements the authoritative flow from the Model Hub specification
func (s *Service) CreateProvider(ctx context.Context, req *ProviderCreationRequest) (*SyncResult, error) {
	s.logger.Info("Publishing provider minor version",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("provider", req.Metadata.Provider),
		zap.Int64("models_size", req.ModelsFile.Size))

	// Validate request (excluding hosting type, validated below)
	if err := req.Validate(); err != nil {
		s.logger.Error("Request validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	// Step 1: Compute checksums immediately upon request receipt
	modelsChecksum, metadataChecksum, err := s.computeChecksums(req)
	if err != nil {
		s.logger.Error("Checksum computation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Checksums computed",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("models_checksum", modelsChecksum),
		zap.String("metadata_checksum", metadataChecksum))

	existingVersion, svcErr := s.providerService.GetProviderVersion(ctx, req.ProviderName, req.Version)
	if svcErr != nil {
		// Check if it's a not found error
		if appErr, ok := svcErr.(*errs.AppError); ok && appErr.HTTPStatus == constants.HTTPStatusNotFound {
			existingVersion = nil
			s.logger.Info("No existing version found",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("request_id", req.RequestID))
		} else {
			s.logger.Error("Failed to check existing version",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("request_id", req.RequestID),
				zap.Error(svcErr))
			return nil, errs.NewInternalError("failed to check existing version", map[string]any{"error": svcErr.Error()})
		}
	} else {
		s.logger.Info("Existing version found",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Int32("existing_version_id", existingVersion.ID))
	}

	// Step 2: Determine update type and handle fast exit cases
	updateType := s.determineUpdateType(existingVersion, modelsChecksum, metadataChecksum)
	s.logger.Info("Update type determined",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("update_type", updateType))

	switch updateType {
	case UpdateTypeNoChange:
		return s.updateNoChange(req)
	case UpdateTypeMetadataOnly:
		return s.updateMetadataOnly(ctx, req, existingVersion, metadataChecksum)
	case UpdateTypeFullUpdate:
		return s.createFullUpdate(ctx, req, modelsChecksum, metadataChecksum)
	default:
		s.logger.Error("Unknown update type",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.String("update_type", updateType))
		return nil, errs.NewInternalError("unknown update type", map[string]any{"update_type": updateType})
	}
}

// updateNoChange handles the no change case
func (s *Service) updateNoChange(req *ProviderCreationRequest) (*SyncResult, error) {
	s.logger.Info("No changes detected",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "no_change",
	}, nil
}

// computeChecksums computes SHA256 checksums for models.json and metadata.json (with the icon)
func (s *Service) computeChecksums(req *ProviderCreationRequest) (string, string, *errs.AppError) {
	// Compute models checksum
	modelsHash := sha256.Sum256([]byte(req.ModelsFile.Content))
	modelsChecksum := hex.EncodeToString(modelsHash[:])

	// Compute metadata checksum (the icon is part of the metadata)
	metadataBytes, err := json.Marshal(req.Metadata)
	if err != nil {
		return "", "", errs.NewInternalError("failed to marshal metadata", map[string]any{"error": err.Error()})
	}
	metadataHasher := sha256.New()
	metadataHasher.Write(metadataBytes)
	if req.IconFile != nil {
		metadataHasher.Write([]byte(req.IconFile.Content))
	}
	metadataChecksum := hex.EncodeToString(metadataHasher.Sum(nil))

	return modelsChecksum, metadataChecksum, nil
}

// determineUpdateType determines the type of update based on checksums
func (s *Service) determineUpdateType(existingVersion *provider.ProviderVersion, modelsChecksum, metadataChecksum string) string {
	if existingVersion == nil {
		return UpdateTypeFullUpdate
	}

	existingModelsChecksum := ""
	existingMetadataChecksum := ""
	if existingVersion.ModelsChecksum != nil {
		existingModelsChecksum = *existingVersion.ModelsChecksum
	}
	if existingVersion.MetadataChecksum != nil {
		existingMetadataChecksum = *existingVersion.MetadataChecksum
	}

	modelsSame := existingModelsChecksum == modelsChecksum
	metadataSame := existingMetadataChecksum == metadataChecksum

	switch {
	case modelsSame && metadataSame:
		return UpdateTypeNoChange
	case modelsSame && !metadataSame:
		return UpdateTypeMetadataOnly
	default:
		return UpdateTypeFullUpdate
	}
}

// updateMetadataOnly updates only metadata in the database
func (s *Service) updateMetadataOnly(ctx context.Context, req *ProviderCreationRequest, existingVersion *provider.ProviderVersion, metadataChecksum string) (*SyncResult, error) {
	s.logger.Info("Updating metadata only",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Validate hosting type against allowed list
	allowedHostingTypes, _ := s.providerService.GetDistinctHostingTypes(ctx)
	if err := provider.ValidateHostingTypes([]string{req.Metadata.Hosting}, allowedHostingTypes); err != nil {
		s.logger.Error("Hosting type validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	// Update the provider version with new metadata, explicitly preserving models fields
	updateData := &provider.ProviderMinorVersion{
		ID:                 existingVersion.ID,
		ProviderName:       req.ProviderName,
		Version:            req.Version,
		DisplayName:        req.Metadata.DisplayName,
		Provider:           req.Metadata.Provider,
		Description:        &req.Metadata.Description,
		Hosting:            req.Metadata.Hosting,
		OutboundTemplate:   req.Metadata.OutboundTemplate,
		DefaultURL:         toOptionalString(req.Metadata.DefaultURL),
		Auth:               toOptionalJSON(req.Metadata.Auth),
		Links:              toOptionalJSON(req.Metadata.Links),
		CertificationLevel: toOptionalString(req.Metadata.Certification.Level),
		CertificationSince: toOptionalString(req.Metadata.Certification.Since),
		Icon:               getUploadedIcon(req),
		MetadataChecksum:   &metadataChecksum,
		// Explicitly preserve existing models-related values
		ModelsChecksum: existingVersion.ModelsChecksum, // Preserve existing ModelsChecksum
	}

	if _, err := s.providerService.UpsertProviderMinorVersion(ctx, updateData); err != nil {
		s.logger.Error("Metadata update failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, errs.NewInternalError("metadata update failed", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Metadata updated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "metadata_updated",
	}, nil
}

// createFullUpdate handles the full update case (new provider version with metadata and models)
func (s *Service) createFullUpdate(ctx context.Context, req *ProviderCreationRequest, modelsChecksum, metadataChecksum string) (*SyncResult, error) {
	s.logger.Info("Starting full update process",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 3: Validate hosting type against allowed list
	allowedHostingTypes, _ := s.providerService.GetDistinctHostingTypes(ctx)
	if err := provider.ValidateHostingTypes([]string{req.Metadata.Hosting}, allowedHostingTypes); err != nil {
		s.logger.Error("Hosting type validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Hosting type validated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	// Step 4: Parse and validate models.json
	providerModels, err := s.parseModels(req)
	if err != nil {
		s.logger.Error("Models validation failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Models validated successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.Int("provider_models_count", len(providerModels)))

	// Step 5: Atomic DB transaction
	s.logger.Info("Starting atomic DB transaction",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID))

	result, err := s.publishWithTransaction(ctx, req, modelsChecksum, metadataChecksum, providerModels)
	if err != nil {
		s.logger.Error("DB transaction failed",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.String("request_id", req.RequestID),
			zap.Error(err))
		return nil, err
	}

	s.logger.Info("Provider minor version published successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.String("request_id", req.RequestID),
		zap.String("status", result.Status))

	return result, nil
}

// decodeModels reads the models file: a ModelList document for this provider,
// as gateway-controllers publishes it, or a bare array of models
func decodeModels(providerName, content string) ([]ProviderModelRequest, *errs.AppError) {
	if strings.HasPrefix(strings.TrimSpace(content), "[") {
		var models []ProviderModelRequest
		if err := json.Unmarshal([]byte(content), &models); err != nil {
			return nil, errs.NewValidationError("invalid models JSON format", map[string]any{
				"error": err.Error(),
			})
		}
		return models, nil
	}

	var list ModelListRequest
	if err := json.Unmarshal([]byte(content), &list); err != nil {
		return nil, errs.NewValidationError("invalid models JSON format", map[string]any{
			"error": err.Error(),
		})
	}
	if list.Kind != ModelListKind {
		return nil, errs.NewValidationError("models file must be a ModelList document or an array of models", map[string]any{
			"kind": list.Kind,
		})
	}
	if list.Provider != providerName {
		return nil, errs.NewValidationError("models file provider must match URL parameter", map[string]any{
			"url_name":         providerName,
			"models_file_name": list.Provider,
		})
	}
	return list.Models, nil
}

// parseModels parses models.json into the rows of the provider_models table
func (s *Service) parseModels(req *ProviderCreationRequest) ([]provider.ProviderModel, *errs.AppError) {
	models, appErr := decodeModels(req.ProviderName, req.ModelsFile.Content)
	if appErr != nil {
		return nil, appErr
	}

	providerModels := make([]provider.ProviderModel, 0, len(models))
	seen := make(map[string]bool, len(models))
	for _, model := range models {
		if err := model.Validate(); err != nil {
			return nil, err
		}
		if seen[model.Name] {
			return nil, errs.NewValidationError("model is listed more than once", map[string]any{
				"model": model.Name,
			})
		}
		seen[model.Name] = true

		providerModels = append(providerModels, provider.ProviderModel{
			Name:            model.Name,
			Status:          model.Status,
			Source:          toOptionalString(model.Source),
			CheckedOn:       toOptionalString(model.CheckedOn),
			DeprecationDate: toOptionalString(model.DeprecationDate),
			Successor:       toOptionalString(model.Successor),
			Pricing:         model.Pricing,
		})
	}

	return providerModels, nil
}

// toOptionalString returns nil for an empty string
func toOptionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// toOptionalJSON returns nil for an absent or null JSON document
func toOptionalJSON(value json.RawMessage) json.RawMessage {
	if len(value) == 0 || string(value) == "null" {
		return nil
	}
	return value
}

// getUploadedIcon returns the uploaded icon, or nil to keep the stored one
func getUploadedIcon(req *ProviderCreationRequest) []byte {
	if req.IconFile == nil {
		return nil
	}
	return []byte(req.IconFile.Content)
}

// publishWithTransaction performs the database update of the version and its models in a single atomic operation
func (s *Service) publishWithTransaction(ctx context.Context, req *ProviderCreationRequest, modelsChecksum, metadataChecksum string, providerModels []provider.ProviderModel) (*SyncResult, *errs.AppError) {
	// Create transaction context with timeout
	txCtx, cancel := context.WithTimeout(ctx, constants.TransactionTimeout)
	defer cancel()

	// Start transaction
	tx, err := s.providerService.BeginTx(txCtx)
	if err != nil {
		s.logger.Error("Failed to start database transaction",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to start transaction", map[string]any{"error": err.Error()})
	}
	defer func() { _ = tx.Rollback(txCtx) }()

	// Acquire advisory lock (prevents concurrent uploads for same provider+version)
	if err := s.providerService.AcquireAdvisoryLock(txCtx, tx, req.ProviderName, req.Version); err != nil {
		s.logger.Error("Failed to acquire advisory lock",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to acquire lock", map[string]any{"error": err.Error()})
	}

	// Create the provider minor version object
	providerMinorVersion := &provider.ProviderMinorVersion{
		ProviderName:       req.ProviderName,
		Version:            req.Version,
		DisplayName:        req.Metadata.DisplayName,
		Provider:           req.Metadata.Provider,
		Description:        &req.Metadata.Description,
		Hosting:            req.Metadata.Hosting,
		OutboundTemplate:   req.Metadata.OutboundTemplate,
		DefaultURL:         toOptionalString(req.Metadata.DefaultURL),
		Auth:               toOptionalJSON(req.Metadata.Auth),
		Links:              toOptionalJSON(req.Metadata.Links),
		CertificationLevel: toOptionalString(req.Metadata.Certification.Level),
		CertificationSince: toOptionalString(req.Metadata.Certification.Since),
		Icon:               getUploadedIcon(req),
		ModelsChecksum:     &modelsChecksum,
		MetadataChecksum:   &metadataChecksum,
	}

	// Upsert the provider minor version within transaction
	providerVersion, err := s.providerService.UpsertProviderMinorVersionTx(txCtx, tx, providerMinorVersion)
	if err != nil {
		s.logger.Error("Failed to upsert provider minor version",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to upsert provider minor version", map[string]any{"error": err.Error()})
	}

	// Delete existing provider_models for this version within transaction
	if err := s.providerService.DeleteProviderModelsByVersionIDTx(txCtx, tx, providerVersion.ID); err != nil {
		s.logger.Error("Failed to delete existing provider models",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Int32("version_id", providerVersion.ID),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to delete existing provider models", map[string]any{"error": err.Error()})
	}

	// Insert new provider_models within transaction
	for _, model := range providerModels {
		model.ProviderMinorVersionID = providerVersion.ID
		if _, err := s.providerService.UpsertProviderModelTx(txCtx, tx, &model); err != nil {
			s.logger.Error("Failed to upsert provider model",
				zap.String("provider_name", req.ProviderName),
				zap.String("version", req.Version),
				zap.String("model", model.Name),
				zap.Error(err))
			return nil, errs.NewInternalError("failed to upsert provider model", map[string]any{
				"model": model.Name,
				"error": err.Error(),
			})
		}
	}

	// Commit the transaction - all operations succeed or all fail atomically
	if err = tx.Commit(txCtx); err != nil {
		s.logger.Error("Failed to commit database transaction",
			zap.String("provider_name", req.ProviderName),
			zap.String("version", req.Version),
			zap.Error(err))
		return nil, errs.NewInternalError("failed to commit transaction", map[string]any{"error": err.Error()})
	}

	s.logger.Info("Transaction committed successfully",
		zap.String("provider_name", req.ProviderName),
		zap.String("version", req.Version),
		zap.Int("models_count", len(providerModels)))

	return &SyncResult{
		ProviderName: req.ProviderName,
		Version:      req.Version,
		Status:       "published",
	}, nil
}

// ReleaseProviderVersion handles provider release notifications
// This method stores the provider definition and its templates when a provider module is released
func (s *Service) ReleaseProviderVersion(ctx context.Context, providerName, version, definitionYAML, gatewayTemplateYAML string, platformTemplate json.RawMessage, requestID string) error {
	s.logger.Info("Processing provider release",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID),
		zap.Int("definition_size", len(definitionYAML)))

	// Delegate to provider service for release processing
	err := s.providerService.ReleaseProviderVersion(ctx, providerName, version, definitionYAML, gatewayTemplateYAML, platformTemplate, requestID)
	if err != nil {
		s.logger.Error("Provider release processing failed",
			zap.String("provider_name", providerName),
			zap.String("version", version),
			zap.String("request_id", requestID),
			zap.Error(err))
		return err
	}

	s.logger.Info("Provider release processing completed successfully",
		zap.String("provider_name", providerName),
		zap.String("version", version),
		zap.String("request_id", requestID))

	return nil
}
