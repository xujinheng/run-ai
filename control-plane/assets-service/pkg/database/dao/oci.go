/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package dao

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dbmodel"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dbtables"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/query_types"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/auth"
	"github.com/dsx-ai-factory/run-ai/runai-common-packages/runaidb"
	"github.com/dsx-ai-factory/run-ai/runai-common-packages/runaidb/orm"
	"github.com/google/uuid"
)

func CreateOciAsset(ctx context.Context, request api.OciCreationRequest, nameValidationQuery *database.ParametrizedQuery) (*api.OciAsset, *api.Error) {
	tx := runaidb.DB().WithContext(ctx).Begin()
	committedTx := false
	defer orm.FinalizeTransaction(tx, &committedTx)

	result, err := createOciAssetInTransaction(ctx, tx, request, nameValidationQuery)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, database.Error(database.COMMIT_CREATIONS, api.ASSETKIND_OCI).WithDetails(err)
	}
	committedTx = true

	return result, nil
}

func createOciAssetInTransaction(ctx context.Context, tx orm.DB, request api.OciCreationRequest, nameValidationQuery *database.ParametrizedQuery) (*api.OciAsset, *api.Error) {
	id := uuid.New().String()

	assetMeta, err := createAssetMeta(ctx, tx, id, api.ASSETKIND_OCI, request.Meta, nameValidationQuery)
	if err != nil {
		if strings.Contains(err.Error(), alreadyExistsError) {
			return nil, database.ErrorWithCode(database.CREATE, api.ASSETKIND_OCI, http.StatusConflict).WithDetails(err)
		}
		return nil, database.Error(database.CREATE, api.ASSETKIND_OCI).WithDetails(err)
	}

	ociAssetRec := dbmodel.OciAssetRec{
		AssetId: id,
		OciAssetSpec: api.OciAssetSpec{
			Reference:    request.Spec.Reference,
			Path:         request.Spec.Path,
			PullPolicy:   request.Spec.PullPolicy,
			CredentialId: request.Spec.CredentialId,
		},
	}

	_, err = tx.Create(ociAssetRec)
	if err != nil {
		return nil, database.Error(database.CREATE, api.ASSETKIND_OCI).WithDetails(err)
	}

	return &api.OciAsset{
		Meta: *assetMeta,
		Spec: request.Spec,
	}, nil
}

func GetOciAssetById(ctx context.Context, id string) (*api.OciAsset, *api.Error) {
	var combinedRec dbmodel.OciCombinedRec
	query := dbmodel.AssetMetaRec{
		AssetMeta: dbmodel.AssetMeta{
			Kind: api.ASSETKIND_OCI,
			Id:   id,
		},
	}

	result, err := GetAssetMeta(ctx, runaidb.DB().WithContext(ctx), query, nil, dbtables.TableNameAssetsOci)
	if err != nil {
		return nil, err
	}

	scanRows, scanErr := result.Scan(&combinedRec)
	if scanErr != nil || scanRows == 0 {
		return nil, database.Error(database.GET, api.ASSETKIND_OCI).WithDetailsFromDbResult(scanRows, scanErr)
	}

	response := api.OciAsset{
		Meta: combinedRec.AssetMeta,
		Spec: combinedRec.OciAssetSpec,
	}
	return &response, nil
}

func ListOciAssets(ctx context.Context, queryParams *query_types.QueryParams) (*api.OciListResponse, *api.Error) {
	combinedList := make([]dbmodel.OciCombinedRec, 0)
	query := dbmodel.AssetMetaRec{
		AssetMeta: dbmodel.AssetMeta{
			Kind: api.ASSETKIND_OCI,
		},
	}

	clonePresetAssetsToTenant(ctx, auth.TenantIdOf(ctx))

	result, err := GetAssetMeta(ctx, runaidb.DB().WithContext(ctx), query, queryParams, dbtables.TableNameAssetsOci)
	if err != nil {
		return nil, err
	}

	_, scanErr := result.
		Order(&query.AssetMeta.Id).
		Scan(&combinedList)
	if scanErr != nil {
		return nil, api.NewError(http.StatusServiceUnavailable, "error occurred while attempting to list oci assets", scanErr)
	}

	response := api.OciListResponse{
		Entries: make([]api.OciAsset, 0),
	}

	for _, row := range combinedList {
		response.Entries = append(response.Entries, api.OciAsset{
			Meta: row.AssetMeta,
			Spec: row.OciAssetSpec,
		})
	}

	return &response, nil
}

func ListOciUsingCredentialId(ctx context.Context, credentialId *string) (*api.OciListResponse, *api.Error) {
	combinedList := make([]dbmodel.OciCombinedRec, 0)
	kindFilter := dbmodel.AssetMetaRec{
		AssetMeta: dbmodel.AssetMeta{
			Kind: api.ASSETKIND_OCI,
		},
	}

	clonePresetAssetsToTenant(ctx, auth.TenantIdOf(ctx))

	result, err := GetAssetMeta(ctx, runaidb.DB().WithContext(ctx), kindFilter, nil, dbtables.TableNameAssetsOci)
	if err != nil {
		return nil, err
	}

	if credentialId != nil {
		result.Where(fmt.Sprintf("%s.%s = ?", dbtables.TableNameAssetsOci, dbtables.OciColumnCredentialId), *credentialId)
	} else {
		result.Where(fmt.Sprintf("%s.%s IS NOT NULL", dbtables.TableNameAssetsOci, dbtables.OciColumnCredentialId))
	}

	result.Order(fmt.Sprintf("%s.%s", dbtables.TableNameAssetsOci, dbtables.OciColumnCredentialId))

	_, scanErr := result.Scan(&combinedList)
	if scanErr != nil {
		return nil, api.NewError(http.StatusServiceUnavailable, "error occurred while attempting to list oci assets", scanErr)
	}

	response := api.OciListResponse{
		Entries: make([]api.OciAsset, 0),
	}

	for _, row := range combinedList {
		response.Entries = append(response.Entries, api.OciAsset{
			Meta: row.AssetMeta,
			Spec: row.OciAssetSpec,
		})
	}

	return &response, nil
}

func UpdateOciAsset(ctx context.Context, id string, request api.OciUpdateRequest,
	validationHook AssetVsCredentialsValidationHook, nameValidationQuery *database.ParametrizedQuery,
) (*api.OciAsset, *api.Error) {
	tx := runaidb.DB().WithContext(ctx).Begin()
	committedTx := false
	defer orm.FinalizeTransaction(tx, &committedTx)

	result, assetMeta, err := updateOciAssetInTransaction(ctx, tx, id, request, validationHook, nameValidationQuery)
	if err != nil {
		return nil, err
	}

	policyConflict := ValidateAssetVsPolicy(ctx, id, ScopeInfoOfAssetMeta(&result.Meta))
	if policyConflict != nil {
		return nil, api.NewError(int(policyConflict.Code), policyConflict.Message, nil)
	}

	if err := tx.Commit(); err != nil {
		return nil, database.Error(database.COMMIT_UPDATES, api.ASSETKIND_OCI).WithDetails(err)
	}
	committedTx = true

	NotifyAssetModified(ctx, id, assetMeta.Kind, ScopeInfoOfDbMeta(assetMeta))

	return result, nil
}

func updateOciAssetInTransaction(ctx context.Context, tx orm.DB, id string, request api.OciUpdateRequest, validationHook AssetVsCredentialsValidationHook,
	nameValidationQuery *database.ParametrizedQuery,
) (*api.OciAsset, *dbmodel.AssetMeta, *api.Error) {
	assetMeta, rowsAffected, apiErr, dbErr := updateAssetMeta(ctx, tx, id, request.Meta, nameValidationQuery, nil)
	if apiErr != nil {
		return nil, nil, apiErr
	}
	if dbErr != nil || rowsAffected == 0 {
		return nil, nil, database.Error(database.UPDATE, api.ASSETKIND_OCI).WithDetailsFromDbResult(rowsAffected, dbErr)
	}

	if validationHook != nil {
		scopeInfo := ScopeInfoOfDbMeta(assetMeta)
		validationErr := validationHook(ctx, assetMeta.Scope, scopeInfo.ScopeId, request.Spec.CredentialId)
		if validationErr != nil {
			return nil, assetMeta, validationErr
		}
	}

	recId := dbmodel.OciAssetRec{AssetId: id}
	ociAssetUpdate := dbmodel.OciAssetUpdate{}

	if err := tx.Model(recId).Where(recId).First(&ociAssetUpdate); err != nil {
		return nil, assetMeta, database.Error(database.UPDATE, api.ASSETKIND_OCI).WithDetails(err)
	}

	ociAssetUpdate.OciAssetSpec = request.Spec

	saveRows, saveErr := tx.Where(recId).Save(&ociAssetUpdate)
	if saveErr != nil {
		return nil, assetMeta, database.Error(database.UPDATE, api.ASSETKIND_OCI).WithDetailsFromDbResult(saveRows, saveErr)
	}

	if policyErr := deletePolicyComplianceOfAsset(ctx, tx, assetMeta.Id); policyErr != nil {
		return nil, assetMeta, policyErr
	}

	return &api.OciAsset{
		Meta: assetMeta.ToApiAssetMeta(),
		Spec: request.Spec,
	}, assetMeta, nil
}

func DeleteOciAsset(ctx context.Context, assetMeta *dbmodel.AssetMeta, deletionType DeletionType) *api.Error {
	tx := runaidb.DB().WithContext(ctx).Begin()
	committedTx := false
	defer orm.FinalizeTransaction(tx, &committedTx)

	err := deleteOciAssetInTransaction(ctx, tx, assetMeta.Id, deletionType)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return database.Error(database.COMMIT_DELETIONS, api.ASSETKIND_OCI).WithDetails(err)
	}
	committedTx = true

	NotifyAssetDeleted(ctx, assetMeta.Id, assetMeta.Kind, ScopeInfoOfDbMeta(assetMeta))

	return nil
}

func deleteOciAssetInTransaction(ctx context.Context, tx orm.DB, id string, deletionType DeletionType) *api.Error {
	recId := dbmodel.OciAssetRec{AssetId: id}

	rowsAffected, apiErr, dbErr := deleteAssetMeta(ctx, tx, id, deletionType)
	if apiErr != nil {
		return apiErr
	}
	if dbErr != nil || rowsAffected == 0 {
		return database.Error(database.DELETE, api.ASSETKIND_OCI).WithDetailsFromDbResult(rowsAffected, dbErr)
	}

	if deletionType == SoftDelete {
		return nil
	}

	delRows, delErr := tx.Where(&recId).Delete(&recId)
	if delErr != nil || delRows == 0 {
		return database.Error(database.DELETE, api.ASSETKIND_OCI).WithDetailsFromDbResult(delRows, delErr)
	}

	if policyErr := deletePolicyComplianceOfAsset(ctx, tx, id); policyErr != nil {
		return policyErr
	}

	if err := deleteWorkloadAssetsByAssetId(ctx, tx, id); err != nil {
		return err
	}

	return nil
}

// countOciAssetsUsingCredentialId counts the number of OCI assets which uses a given credential
func countOciAssetsUsingCredentialId(tx orm.DB, credentialId string) (int64, *api.Error) {
	ociAssetRec := dbmodel.OciAssetRec{
		OciAssetSpec: api.OciAssetSpec{
			CredentialId: &credentialId,
		},
	}

	count := int64(0)
	if countErr := tx.Model(&ociAssetRec).
		Where(api.OciAssetSpec{CredentialId: &credentialId}).
		Count(&count); countErr != nil {
		return 0, database.Error(database.COUNT, api.ASSETKIND_OCI).WithDetails(countErr)
	}

	return count, nil
}
