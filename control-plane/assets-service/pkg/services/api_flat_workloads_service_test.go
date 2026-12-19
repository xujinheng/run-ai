/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/clients/org_unit"

	"github.com/dsx-ai-factory/run-ai/runai-application-packages/testutils"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	dbTesting "github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/testing"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/testing"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/clients/authorization"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	"github.com/dsx-ai-factory/run-ai/runai-cluster/common/cluster-capabilities/checker"
	checkerClusterClient "github.com/dsx-ai-factory/run-ai/runai-cluster/common/cluster-capabilities/clients/cluster"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Flat asset resolution", func() {
	router := CreateRouter()
	randoms := testutils.NewRandomValues()

	BeforeEach(func() {
		dbTesting.CleanTables()

		authMock := testing.NewRandomsBasedAuthMockClient(randoms)
		org_unit.SetMock(org_unit.NewSimpleMock(randoms))
		authorization.SetMock(authMock)

		checkerClusterClient.SetMock(checkerClusterClient.NewSimpleMockClient().
			WithCluster(randoms.ClusterId, testing.BuildDisplayedCluster(randoms, testing.UnitTestDefaultClusterVersion, false)))
		checker.InitClusterCapabilitiesChecker("", DefaultCheckerClusterConfig, "")
	})

	DescribeTable("resolves a multi-device compute asset for flexible submission", func(workloadType api.WorkloadType) {
		computeRequest := buildRandomProjectCompute(randoms)
		computeRequest.Spec = &api.ComputeAssetSpec{
			GpuDevicesRequest: convutils.Ref(int32(3)),
			GpuType:           convutils.Ref("A100"),
			GpuRequestType:    convutils.Ref(api.GPUREQUESTTYPE_PORTION),
			GpuPortionRequest: convutils.Ref(1.0),
			CpuCoreRequest:    convutils.Ref(0.5),
			CpuCoreLimit:      convutils.Ref(2.0),
			CpuMemoryRequest:  convutils.Ref("20M"),
			CpuMemoryLimit:    convutils.Ref("30M"),
		}
		asset, _, _ := createComputeAsset(computeRequest, router, headerForAdmin(randoms))

		request := api.AssetFlatRequest{
			AssetId: asset.Meta.Id, WorkloadType: workloadType, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
		}
		req := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(request))
		req.Header = *headerForAdmin(randoms)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		Expect(resp.Code).To(Equal(http.StatusOK), resp.Body.String())

		var flat api.AssetFlatResponse
		Expect(json.Unmarshal(resp.Body.Bytes(), &flat)).To(Succeed())
		Expect(flat.Worker.GpuType).To(HaveValue(Equal("A100")))
		Expect(flat.Worker.Compute).NotTo(BeNil())
		Expect(flat.Worker.Compute.GpuDevicesRequest).To(HaveValue(Equal(int32(3))))
		Expect(flat.Worker.Compute.CpuCoreRequest).To(HaveValue(Equal(0.5)))
		if workloadType == api.WORKLOADTYPE_DISTRIBUTED {
			Expect(flat.Master).NotTo(BeNil())
			Expect(flat.Master.GpuType).To(HaveValue(Equal("A100")))
			Expect(flat.Master.Compute).NotTo(BeNil())
			Expect(flat.Master.Compute.GpuDevicesRequest).To(HaveValue(Equal(int32(3))))
		}
	},
		Entry("workspace", api.WORKLOADTYPE_WORKSPACE),
		Entry("training", api.WORKLOADTYPE_TRAINING),
		Entry("distributed training", api.WORKLOADTYPE_DISTRIBUTED),
		Entry("inference", api.WORKLOADTYPE_INFERENCE),
		Entry("distributed inference replica", api.WORKLOADTYPE_DISTRIBUTED_INFERENCE),
	)

	It("keeps managed and existingSecretName S3 accessKeySecret values", func() {
		managedReq := buildRandomProjectAccessKey(randoms)
		managed, _, _ := createAccessKey(&randoms.ClusterId, managedReq, router, headerForAdmin(randoms))
		s3Managed, _, _ := createS3Asset(buildRandomProjectS3(randoms, &managed.Meta.Id), router, headerForAdmin(randoms))

		managedReqFlat := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(api.AssetFlatRequest{
			AssetId: s3Managed.Meta.Id, WorkloadType: api.WORKLOADTYPE_WORKSPACE, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
		}))
		managedReqFlat.Header = *headerForAdmin(randoms)
		managedResp := httptest.NewRecorder()
		router.ServeHTTP(managedResp, managedReqFlat)
		Expect(managedResp.Code).To(Equal(http.StatusOK), managedResp.Body.String())
		var flatManaged api.AssetFlatResponse
		Expect(json.Unmarshal(managedResp.Body.Bytes(), &flatManaged)).To(Succeed())
		Expect(*(*flatManaged.Worker.Storage.S3)[0].AccessKeySecret).To(Equal("accesskey-" + strings.ToLower(managed.Meta.Name)))

		existingReq := buildRandomProjectAccessKey(randoms)
		existingReq.Spec.ExistingSecretName = convutils.Ref("existing-s3-secret")
		existingReq.Spec.AccessKeyId, existingReq.Spec.SecretAccessKey = nil, nil
		existing, _, _ := createAccessKey(&randoms.ClusterId, existingReq, router, headerForAdmin(randoms))
		s3Existing, _, _ := createS3Asset(buildRandomProjectS3(randoms, &existing.Meta.Id), router, headerForAdmin(randoms))

		existingReqFlat := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(api.AssetFlatRequest{
			AssetId: s3Existing.Meta.Id, WorkloadType: api.WORKLOADTYPE_WORKSPACE, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
		}))
		existingReqFlat.Header = *headerForAdmin(randoms)
		existingResp := httptest.NewRecorder()
		router.ServeHTTP(existingResp, existingReqFlat)
		Expect(existingResp.Code).To(Equal(http.StatusOK), existingResp.Body.String())
		var flatExisting api.AssetFlatResponse
		Expect(json.Unmarshal(existingResp.Body.Bytes(), &flatExisting)).To(Succeed())
		Expect(*(*flatExisting.Worker.Storage.S3)[0].AccessKeySecret).To(Equal("existing-s3-secret"))
	})
})
