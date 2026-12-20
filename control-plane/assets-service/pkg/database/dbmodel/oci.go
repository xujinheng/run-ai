/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package dbmodel

import (
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dbtables"
)

type OciAssetRec struct {
	AssetId          string
	api.OciAssetSpec `gorm:"embedded"`
}

func (OciAssetRec) TableName() string {
	return dbtables.TableNameAssetsOci
}

func (s OciAssetRec) GetAssetId() string {
	return s.AssetId
}

func ReplaceOciSpecIds(specs []OciAssetRec, translationMap map[string]string) {
	for idx := range specs {
		specs[idx].AssetId = translationMap[specs[idx].AssetId]
	}
}

type OciAssetUpdate struct {
	api.OciAssetSpec `gorm:"embedded"`
}

func (OciAssetUpdate) TableName() string {
	return dbtables.TableNameAssetsOci
}

// OciCombinedRec holds result of join assets_metadata and assets_oci queries
type OciCombinedRec struct {
	api.AssetMeta              `gorm:"embedded"`
	api.OciAssetSpec           `gorm:"embedded"`
	api.WorkloadSupportedTypes `gorm:"embedded"`
}

func (p OciCombinedRec) GetApiAssetMeta() api.AssetMeta {
	return p.AssetMeta
}

func (p OciCombinedRec) GetApiWorkloadSupportedTypes() *api.WorkloadSupportedTypes {
	return &p.WorkloadSupportedTypes
}
