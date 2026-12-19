/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package services

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	scope2 "github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/services/scope"

	audit "github.com/dsx-ai-factory/run-ai/control-plane/audit-service/pkg/client"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/projects"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dao"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/flat_workloads"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/query_types"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/services/asset_cluster_status"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/services/response_patching"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/services/status_info"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/services/usage_info"
	backend "github.com/dsx-ai-factory/run-ai/control-plane/authorization/pkg/client/generated"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/auth"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	scope "github.com/dsx-ai-factory/run-ai/runai-application-packages/scopeinfo"
)

type OciApiService struct{}

func NewOciApiService() *OciApiService {
	return &OciApiService{}
}

func (s *OciApiService) CreateOciAsset(ctx context.Context, request api.OciCreationRequest) (api.ImplResponse, error) {
	assetKind := api.ASSETKIND_OCI

	validationError := ValidateAssetCreateRequestMeta(ctx, &request.Meta, assetKind)
	if validationError != nil {
		return NewErrorResponse(validationError), nil
	}

	rbacErr := auth.ValidateAccessByActionAndAssetKind(ctx, ScopeInfoOfCreateRequest(&request.Meta), string(assetKind), backend.ACTION_CREATE, convutils.Deref(request.Meta.Private, false))
	if rbacErr != nil {
		return NewErrorResponse(api.NewError(int(rbacErr.Code), rbacErr.Message, errors.New(rbacErr.Details))), nil
	}

	// nil tenantId: creation requests don't include tenantId, it's derived from the requester's context
	scopeInfo := scope.ScopeInfoOf(scope.Scope(request.Meta.Scope), request.Meta.ProjectId, request.Meta.DepartmentId, request.Meta.ClusterId, nil)

	validationError = validateOciCredential(ctx, request.Meta.Scope, scopeInfo.ScopeId, request.Spec.CredentialId)
	if validationError != nil {
		return NewErrorResponse(validationError), nil
	}

	nameValidationQuery, err := scope2.GetNameValidationQuery(
		ctx,
		request.Meta.Name,
		request.Meta.Scope,
		request.Meta.ProjectId,
		request.Meta.DepartmentId,
		request.Meta.ClusterId,
		request.Meta.Private,
		api.ASSETKIND_OCI,
		nil,
	)
	if err != nil {
		return NewErrorResponse(err), nil
	}

	result, actionError := dao.CreateOciAsset(ctx, request, nameValidationQuery)
	if actionError != nil {
		return NewErrorResponse(actionError), nil
	}
	return api.Response(http.StatusAccepted, result), nil
}

func (s *OciApiService) ListOciAssets(ctx context.Context, nameParam string, scopeParam string, projectIdParam int32,
	departmentId string, clusterId string, usageInfo bool, complianceProject int32, complianceWorkloadType string, statusInfo bool, assetIds string, complianceReplicaType string,
) (api.ImplResponse, error) {
	assetKind := api.ASSETKIND_OCI

	queryParams, queryError := query_types.NewQueryParams(assetIds, nameParam, scopeParam, false, projectIdParam, departmentId, clusterId, nil)
	if queryError != nil {
		return NewErrorResponse(queryError), nil
	}

	permittedScopes, authError := query_types.ApplyRbacRules(ctx, queryParams)
	if authError != nil {
		return NewErrorResponse(authError), nil
	}

	result, actionError := dao.ListOciAssets(ctx, queryParams)
	if actionError != nil {
		return NewErrorResponse(actionError), nil
	}

	patchingPointers := response_patching.LoadResponsePatchingPtrs(result)

	projects.PatchProjectNames(ctx, patchingPointers)

	if usageInfo {
		patchErr := usage_info.PatchUsageInfo(ctx, assetKind, patchingPointers, queryParams.AllowedOrgUnits.AllowedProjects)
		if patchErr != nil {
			return NewErrorResponse(patchErr), nil
		}
	}

	if (complianceProject != 0 && complianceWorkloadType != "") || statusInfo {
		assetClusterStatus := asset_cluster_status.NewAssetClusterStatus(patchingPointers, permittedScopes)

		if complianceProject != 0 && complianceWorkloadType != "" {
			patcher, patchErr := flat_workloads.NewComplianceInfoPatcher(ctx, complianceProject, complianceWorkloadType, complianceReplicaType,
				patchingPointers, permittedScopes, assetClusterStatus)
			if patchErr != nil {
				return NewErrorResponse(patchErr), nil
			}

			patchErr = patcher.PatchComplianceInfo(ctx)
			if patchErr != nil {
				return NewErrorResponse(patchErr), nil
			}

			patchErr = usage_info.PatchUsageTimes(ctx, complianceProject, complianceWorkloadType, patchingPointers)
			if patchErr != nil {
				return NewErrorResponse(patchErr), nil
			}
		}

		if statusInfo {
			patchErr := status_info.PatchStatusInfo(ctx, assetClusterStatus, patchingPointers, api.ASSETKIND_OCI)
			if patchErr != nil {
				return NewErrorResponse(patchErr), nil
			}
		}
	}

	return api.Response(http.StatusOK, result), nil
}

func (s *OciApiService) GetOciAssetById(ctx context.Context, id string,
	usageInfo bool, complianceProject int32, complianceWorkloadType string, statusInfo bool, complianceReplicaType string,
) (api.ImplResponse, error) {
	assetKind := api.ASSETKIND_OCI

	asset, actionError := dao.GetOciAssetById(ctx, id)
	if actionError != nil {
		return NewErrorResponse(actionError), nil
	}

	permittedScopes, allowedProjectIds, authError := query_types.ApplyRbacRulesGetById(ctx, asset.Meta)
	if authError != nil {
		return NewErrorResponse(authError), nil
	}

	if usageInfo || statusInfo || complianceProject != 0 || complianceWorkloadType != "" {
		patchingPointers := response_patching.LoadResponsePatchingPtrs(asset)

		if usageInfo {
			patchErr := usage_info.PatchUsageInfo(ctx, assetKind, patchingPointers, allowedProjectIds)
			if patchErr != nil {
				return NewErrorResponse(patchErr), nil
			}
		}

		if (complianceProject != 0 && complianceWorkloadType != "") || statusInfo {
			assetClusterStatus := asset_cluster_status.NewAssetClusterStatus(patchingPointers, permittedScopes)

			if complianceProject != 0 && complianceWorkloadType != "" {
				patcher, patchErr := flat_workloads.NewComplianceInfoPatcher(ctx, complianceProject, complianceWorkloadType, complianceReplicaType,
					patchingPointers, permittedScopes, assetClusterStatus)
				if patchErr != nil {
					return NewErrorResponse(patchErr), nil
				}

				patchErr = patcher.PatchComplianceInfo(ctx)
				if patchErr != nil {
					return NewErrorResponse(patchErr), nil
				}

				patchErr = usage_info.PatchUsageTimes(ctx, complianceProject, complianceWorkloadType, patchingPointers)
				if patchErr != nil {
					return NewErrorResponse(patchErr), nil
				}
			}

			if statusInfo {
				patchErr := status_info.PatchStatusInfo(ctx, assetClusterStatus, patchingPointers, api.ASSETKIND_OCI)
				if patchErr != nil {
					return NewErrorResponse(patchErr), nil
				}
			}
		}
	}

	return api.Response(http.StatusOK, asset), nil
}

func (s *OciApiService) DeleteOciAssetById(ctx context.Context, id string) (api.ImplResponse, error) {
	assetKind := api.ASSETKIND_OCI
	audit.AuditFromCtx(ctx).WithEntityType(string(assetKind)).WithEntityId(id)

	assetMeta, getError := dao.GetAssetMetaById(ctx, id)
	if getError != nil {
		return NewErrorResponse(getError), nil
	}
	if assetMeta.Kind != assetKind {
		return NewErrorResponse(api.NewError(http.StatusNotFound, "OCI asset not found", nil)), nil
	}
	audit.AuditFromCtx(ctx).WithEntityName(assetMeta.Name).WithClusterId(safeStrPtr(assetMeta.ClusterId))

	rbacErr := auth.ValidateAccessByActionAndAssetKind(ctx, ScopeInfoOfDbMeta(assetMeta), string(assetKind), backend.ACTION_DELETE, convutils.Deref(assetMeta.Private, false))
	if rbacErr != nil {
		return NewErrorResponse(api.NewError(int(rbacErr.Code), rbacErr.Message, errors.New(rbacErr.Details))), nil
	}

	actionError := dao.DeleteOciAsset(ctx, assetMeta, dao.HardDelete)
	if actionError != nil {
		return NewErrorResponse(actionError), nil
	}
	return NewDeletionResponse(), nil
}

func (s *OciApiService) UpdateOciAssetById(ctx context.Context, id string, request api.OciUpdateRequest) (api.ImplResponse, error) {
	assetKind := api.ASSETKIND_OCI
	audit.AuditFromCtx(ctx).WithEntityType(string(assetKind)).WithEntityId(id).WithEntityName(request.Meta.Name)

	assetMeta, getError := dao.GetAssetMetaById(ctx, id)
	if getError != nil {
		return NewErrorResponse(getError), nil
	}
	if assetMeta.Kind != assetKind {
		return NewErrorResponse(api.NewError(http.StatusNotFound, "OCI asset not found", nil)), nil
	}
	audit.AuditFromCtx(ctx).WithClusterId(safeStrPtr(assetMeta.ClusterId))

	rbacErr := auth.ValidateAccessByActionAndAssetKind(ctx, ScopeInfoOfDbMeta(assetMeta), string(assetKind), backend.ACTION_UPDATE, convutils.Deref(assetMeta.Private, false))
	if rbacErr != nil {
		return NewErrorResponse(api.NewError(int(rbacErr.Code), rbacErr.Message, errors.New(rbacErr.Details))), nil
	}

	nameValidationQuery, err := scope2.GetNameValidationQuery(ctx, request.Meta.Name, assetMeta.Scope, assetMeta.ProjectId, assetMeta.DepartmentId, assetMeta.ClusterId, assetMeta.Private, api.ASSETKIND_OCI, &id)
	if err != nil {
		return NewErrorResponse(err), nil
	}

	result, actionError := dao.UpdateOciAsset(ctx, id, request, validateOciCredential, nameValidationQuery)
	if actionError != nil {
		return NewErrorResponse(actionError), nil
	}
	return api.Response(http.StatusAccepted, result), nil
}

func validateOciCredential(ctx context.Context, assetScope api.Scope, assetScopeId string, id *string) *api.Error {
	if id == nil {
		return nil
	}
	if err := uuid.Validate(*id); err != nil {
		return api.NewValidationError("credentialId must be a UUID")
	}
	credential, err := dao.GetAssetMetaById(ctx, *id)
	if err != nil {
		return err
	}
	if credential.Kind != api.ASSETKIND_DOCKER_REGISTRY || credential.IsPrivate() || credential.DeletedAt.Valid {
		return api.NewValidationError("OCI requires a shared docker-registry credential")
	}
	return validateCredentialScope(ctx, assetScope, assetScopeId, credential)
}
