/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package describe_test

import (
	"context"
	"encoding/json"

	cpmocks "github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/autogenerate/mocks/controlplane"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/datasource/describe"
	assetsgenerated "github.com/dsx-ai-factory/run-ai/runai-clients/assets-service-client/generated"
	"github.com/golang/mock/gomock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("OCI datasource describe", func() {
	It("builds and renders an OCI datasource from the assets API entry", func() {
		mockCtrl := gomock.NewController(GinkgoT())
		defer mockCtrl.Finish()
		mockLister := cpmocks.NewMockDatasourceDescribeLister(mockCtrl)

		ociSpec := assetsgenerated.NewOciAssetSpec("harbor.local/models/phi:image-volume", "/models")
		ociSpec.SetPullPolicy(assetsgenerated.IMAGEPULLPOLICY_IF_NOT_PRESENT)
		ociSpec.SetCredentialId("cred-123")
		spec := assetsgenerated.DatasourceListResponseAssetSpec{}
		spec.SetOci(*ociSpec)
		entry := assetsgenerated.DatasourceListResponseEntry{
			Meta: assetsgenerated.AssetMeta{Name: "my-oci-model", Kind: assetsgenerated.ASSETKIND_OCI, Scope: assetsgenerated.SCOPE_PROJECT},
			Spec: spec,
		}
		mockLister.EXPECT().List(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&assetsgenerated.DatasourceListResponse{Entries: []assetsgenerated.DatasourceListResponseEntry{entry}}, nil)

		projectID := int32(123)
		result, err := describe.ListByName(context.Background(), mockLister, "cluster-123", "my-oci-model", &projectID, nil)
		Expect(err).ToNot(HaveOccurred())
		Expect(result).ToNot(BeNil())

		jsonOut := captureOutput(func() {
			Expect(describe.RenderOutput(result, "json")).To(Succeed())
		})
		var decoded map[string]interface{}
		Expect(json.Unmarshal([]byte(jsonOut), &decoded)).To(Succeed())
		Expect(decoded["spec"]).NotTo(BeNil())
		specOut, ok := decoded["spec"].(map[string]interface{})
		Expect(ok).To(BeTrue())
		Expect(specOut["oci"]).NotTo(BeNil())
		ociOut, ok := specOut["oci"].(map[string]interface{})
		Expect(ok).To(BeTrue())
		Expect(ociOut["reference"]).To(Equal("harbor.local/models/phi:image-volume"))
		Expect(ociOut["path"]).To(Equal("/models"))
		Expect(ociOut["pullPolicy"]).To(Equal("IfNotPresent"))
		Expect(ociOut["credentialId"]).To(Equal("cred-123"))

		tableOut := captureOutput(func() {
			Expect(describe.RenderOutput(result, "table")).To(Succeed())
		})
		Expect(tableOut).To(ContainSubstring("harbor.local/models/phi:image-volume"))
		Expect(tableOut).To(ContainSubstring("/models"))
		Expect(tableOut).To(ContainSubstring("IfNotPresent"))
		Expect(tableOut).To(ContainSubstring("cred-123"))
	})
})
