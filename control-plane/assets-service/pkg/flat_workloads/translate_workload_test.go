/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package flat_workloads

import (
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/dbmodel"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/auth"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	policyconstants "github.com/dsx-ai-factory/run-ai/runai-clients/policy-service-client/constants"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("uid/gid derivation tests", func() {
	Context("translate preemptible to priority class", func() {
		It("should translate correctly", func() {
			payloadMap := make(map[string]interface{})

			handleOverQuota(nil, auth.WorkloadTypeWorkspace, payloadMap)
			Expect(payloadMap["priorityClass"]).To(BeNil())

			handleOverQuota(convutils.Ref(false), auth.WorkloadTypeWorkspace, payloadMap)
			Expect(payloadMap["priorityClass"]).To(Equal(policyconstants.PriorityClassBuild))

			handleOverQuota(convutils.Ref(true), auth.WorkloadTypeWorkspace, payloadMap)
			Expect(payloadMap["priorityClass"]).To(Equal(policyconstants.PriorityClassInteractivePreemptible))
		})
	})
})

var _ = Describe("OCI data source overrides", func() {
	It("overrides only the mount path", func() {
		asset := dbmodel.AssetsContainedInWorkload{
			AssetMetaRec: dbmodel.AssetMetaRec{AssetMeta: dbmodel.AssetMeta{Id: "model", Kind: api.ASSETKIND_OCI}},
			AssetsOci:    &dbmodel.OciAssetRec{OciAssetSpec: api.OciAssetSpec{Reference: "registry/model:v1", Path: "/models"}},
		}
		overrides := map[string]*api.DataSourceOverrides{"model": {ContainerPath: convutils.Ref("/custom")}}
		payload, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{asset}, nil, nil, overrides, nil)
		Expect(err).To(BeNil())
		Expect(payload["storage"]).To(HaveKeyWithValue("oci", []map[string]interface{}{{"reference": "registry/model:v1", "path": "/custom"}}))
		Expect(asset.AssetsOci.Path).To(Equal("/models"))
	})
})
