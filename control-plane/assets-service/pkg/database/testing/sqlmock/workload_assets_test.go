/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package sqlmock

import (
	"testing"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dao"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dbmodel"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/auth"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	"github.com/dsx-ai-factory/run-ai/runai-common-packages/runaidb"
	dbtesting "github.com/dsx-ai-factory/run-ai/runai-common-packages/runaidb/testing"
	"github.com/stretchr/testify/require"
)

const (
	wlaFind        = `SELECT * FROM assets_metadata WHERE id IN (?) AND assets_metadata.deleted_at IS NULL`
	wlaCredFind    = `SELECT * FROM assets_metadata WHERE id IN (NULL) AND assets_metadata.deleted_at IS NULL`
	vcaMetaFind    = `SELECT assets_metadata.*, assets_supported_workload_types.* FROM assets_metadata left join assets_supported_workload_types on assets_supported_workload_types.asset_id = assets_metadata.id WHERE COALESCE(assets_metadata.private, FALSE) = false AND assets_metadata.kind <> ? AND (assets_metadata.scope = ? OR assets_metadata.tenant_id = ?) AND id IN (?) AND assets_metadata.deleted_at IS NULL`
	vcaMetaFindTwo = `SELECT assets_metadata.*, assets_supported_workload_types.* FROM assets_metadata left join assets_supported_workload_types on assets_supported_workload_types.asset_id = assets_metadata.id WHERE COALESCE(assets_metadata.private, FALSE) = false AND assets_metadata.kind <> ? AND (assets_metadata.scope = ? OR assets_metadata.tenant_id = ?) AND id IN (?,?) AND assets_metadata.deleted_at IS NULL`
)

func TestListWorkloadAssets(t *testing.T) {
	m := setupDaoMock(t)
	db := runaidb.DB().WithContext(auth.MockAuthInfo())
	m.ExpectQuery(wlaFind, dbtesting.AnyArg()).Returns([]dbmodel.AssetsContainedInWorkload{})
	m.ExpectQuery(wlaCredFind).Returns([]dbmodel.CredentialsAssetSpecs{})
	assets, creds, apiErr := dao.ListWorkloadAssets([]string{"a-1"}, nil, db)
	require.Nil(t, apiErr)
	require.NotNil(t, assets)
	require.NotNil(t, creds)
}

func TestValidateContainedAssets(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(vcaMetaFind, "workload-template", dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg()).Returns([]dbmodel.CombinedRec{{
		AssetMeta: api.AssetMeta{Id: "env-1", Kind: api.ASSETKIND_ENVIRONMENT, Scope: api.SCOPE_TENANT},
	}})
	ids, apiErr := dao.ValidateContainedAssets(auth.MockAuthInfo(), nil, api.SCOPE_TENANT,
		nil, nil, nil, &api.AssetsIds{Environment: "env-1"})
	require.Nil(t, apiErr)
	require.Equal(t, []string{"env-1"}, ids)
}

func ociContainedAssetRows() []dbmodel.CombinedRec {
	return []dbmodel.CombinedRec{
		{AssetMeta: api.AssetMeta{Id: "env-1", Kind: api.ASSETKIND_ENVIRONMENT, Scope: api.SCOPE_TENANT}},
		{AssetMeta: api.AssetMeta{Id: "o-1", Kind: api.ASSETKIND_OCI, Scope: api.SCOPE_TENANT}},
	}
}

func ociContainedAssetIds() *api.AssetsIds {
	return &api.AssetsIds{
		Environment: "env-1",
		Datasources: []api.AssetIdAndKind{{Kind: api.ASSETKIND_OCI, Id: "o-1"}},
	}
}

func TestValidateContainedAssets_OciNilWorkloadTypeAllowed(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(vcaMetaFindTwo, "workload-template", dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociContainedAssetRows())
	ids, apiErr := dao.ValidateContainedAssets(auth.MockAuthInfo(), nil, api.SCOPE_TENANT,
		nil, nil, nil, ociContainedAssetIds())
	require.Nil(t, apiErr)
	require.Equal(t, []string{"env-1", "o-1"}, ids)
}

func TestValidateContainedAssets_OciInferenceAllowed(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(vcaMetaFindTwo, "workload-template", dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociContainedAssetRows())
	ids, apiErr := dao.ValidateContainedAssets(auth.MockAuthInfo(), convutils.Ref(auth.WorkloadTypeInference), api.SCOPE_TENANT,
		nil, nil, nil, ociContainedAssetIds())
	require.Nil(t, apiErr)
	require.Equal(t, []string{"env-1", "o-1"}, ids)
}

func TestValidateContainedAssets_OciNonInferenceRejected(t *testing.T) {
	for _, workloadType := range []string{
		auth.WorkloadTypeTraining,
		auth.WorkloadTypeWorkspace,
		auth.WorkloadTypeDistributed,
		string(api.WORKLOADTYPE_DISTRIBUTED_INFERENCE),
	} {
		t.Run(workloadType, func(t *testing.T) {
			m := setupDaoMock(t)
			m.ExpectQuery(vcaMetaFindTwo, "workload-template", dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociContainedAssetRows())
			_, apiErr := dao.ValidateContainedAssets(auth.MockAuthInfo(), convutils.Ref(workloadType), api.SCOPE_TENANT,
				nil, nil, nil, ociContainedAssetIds())
			require.NotNil(t, apiErr)
			require.Equal(t, int32(400), apiErr.Code)
			require.Equal(t, workloadType+" workload cannot use data-source asset of type oci", apiErr.Message)
		})
	}
}
