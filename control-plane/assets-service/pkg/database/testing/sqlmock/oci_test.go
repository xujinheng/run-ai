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
	dbtesting "github.com/dsx-ai-factory/run-ai/runai-common-packages/runaidb/testing"
	"github.com/stretchr/testify/require"
)

const (
	ociCols  = `SELECT assets_metadata.*, assets_supported_workload_types.*,assets_oci.*`
	ociJoins = `FROM assets_metadata left join assets_supported_workload_types on assets_supported_workload_types.asset_id = assets_metadata.id left join assets_oci on assets_metadata.id = assets_oci.asset_id`
	ociScope = `(assets_metadata.scope = ? OR assets_metadata.tenant_id = ?)`

	ociGet             = ociCols + ` ` + ociJoins + ` WHERE (assets_metadata.id = ? AND assets_metadata.kind = ?) AND ` + ociScope + ` AND assets_metadata.deleted_at IS NULL`
	ociList            = ociCols + ` ` + ociJoins + ` WHERE assets_metadata.kind = ? AND ` + ociScope + ` AND assets_metadata.deleted_at IS NULL`
	ociByCredential    = ociCols + ` ` + ociJoins + ` WHERE assets_metadata.kind = ? AND ` + ociScope + ` AND assets_oci.credential_id = ? AND assets_metadata.deleted_at IS NULL ORDER BY assets_oci.credential_id`
	ociByAnyCredential = ociCols + ` ` + ociJoins + ` WHERE assets_metadata.kind = ? AND ` + ociScope + ` AND assets_oci.credential_id IS NOT NULL AND assets_metadata.deleted_at IS NULL ORDER BY assets_oci.credential_id`

	ociInsert  = `INSERT INTO assets_oci (asset_id,reference,path,pull_policy,credential_id) VALUES (?,?,?,?,?)`
	ociHardDel = `DELETE FROM assets_oci WHERE assets_oci.asset_id = ?`
)

func ociRow() []dbmodel.OciCombinedRec { return []dbmodel.OciCombinedRec{{}} }

func TestGetOciAssetById(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(ociGet, "o-1", "oci", dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociRow())
	got, apiErr := dao.GetOciAssetById(auth.MockAuthInfo(), "o-1")
	require.Nil(t, apiErr)
	require.NotNil(t, got)
}

func TestListOciAssets(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(ociList, "oci", dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociRow())
	got, apiErr := dao.ListOciAssets(auth.MockAuthInfo(), nil)
	require.Nil(t, apiErr)
	require.Len(t, got.Entries, 1)
}

func TestListOciUsingCredentialId_Specific(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(ociByCredential, "oci", dbtesting.AnyArg(), dbtesting.AnyArg(), "cred-1").Returns(ociRow())
	got, apiErr := dao.ListOciUsingCredentialId(auth.MockAuthInfo(), strptr("cred-1"))
	require.Nil(t, apiErr)
	require.Len(t, got.Entries, 1)
}

func TestListOciUsingCredentialId_Any(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectQuery(ociByAnyCredential, "oci", dbtesting.AnyArg(), dbtesting.AnyArg()).Returns(ociRow())
	got, apiErr := dao.ListOciUsingCredentialId(auth.MockAuthInfo(), nil)
	require.Nil(t, apiErr)
	require.Len(t, got.Entries, 1)
}

func TestCreateOciAsset(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectTransaction().Begin()
	expectAssetMetaCreated(m, "my-oci", "oci")
	m.ExpectExec(ociInsert).Returns(1)
	m.ExpectTransaction().Commit()
	got, apiErr := dao.CreateOciAsset(auth.MockAuthInfo(), api.OciCreationRequest{Meta: api.AssetCreationRequest{Name: "my-oci", Scope: api.SCOPE_PROJECT}}, nil)
	require.Nil(t, apiErr)
	require.NotNil(t, got)
}

func TestDeleteOciAsset_Hard(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectTransaction().Begin()
	expectHardDeleteAssetMeta(m)
	m.ExpectExec(ociHardDel, dbtesting.AnyArg()).Returns(1)
	expectDataSourceDeleteTail(m)
	m.ExpectTransaction().Commit()
	apiErr := dao.DeleteOciAsset(auth.MockAuthInfo(), &dbmodel.AssetMeta{Id: "asset-1", Kind: api.ASSETKIND_OCI}, dao.HardDelete)
	require.Nil(t, apiErr)
}

func TestDeleteOciAsset_SoftUnsupported(t *testing.T) {
	m := setupDaoMock(t)
	m.ExpectTransaction().Begin()
	expectSoftDeleteUnsupported(m, "oci")
	m.ExpectTransaction().Rollback()
	apiErr := dao.DeleteOciAsset(auth.MockAuthInfo(), &dbmodel.AssetMeta{Id: "asset-1", Kind: "oci"}, dao.SoftDelete)
	require.NotNil(t, apiErr)
	require.Contains(t, apiErr.Message, "does not support soft deletion")
}

const (
	ociSpecFirst = `SELECT assets_oci.reference,assets_oci.path,assets_oci.pull_policy,assets_oci.credential_id FROM assets_oci WHERE assets_oci.asset_id = ? ORDER BY assets_oci.asset_id LIMIT ?`
	ociSpecSave  = `UPDATE assets_oci SET reference=?,path=?,pull_policy=?,credential_id=? WHERE assets_oci.asset_id = ?`
)

func TestUpdateOciAsset(t *testing.T) {
	m := setupDaoMock(t)
	installPolicyMock(t)
	m.ExpectTransaction().Begin()
	expectUpdateAssetMeta(m)
	m.ExpectQuery(ociSpecFirst, dbtesting.AnyArg(), dbtesting.AnyArg()).Returns([]dbmodel.OciAssetRec{{}})
	m.ExpectExec(ociSpecSave).Returns(1)
	m.ExpectExec(sqlPolicyComplianceDel, dbtesting.AnyArg()).Returns(1)
	m.ExpectTransaction().Commit()
	got, apiErr := dao.UpdateOciAsset(auth.MockAuthInfo(), "o-1", api.OciUpdateRequest{Meta: api.AssetUpdateRequest{Name: updateAssetMetaName}}, nil, nil)
	require.Nil(t, apiErr)
	require.NotNil(t, got)
}
