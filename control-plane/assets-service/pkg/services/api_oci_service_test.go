/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/clients/org_unit"
	"github.com/google/uuid"

	policies "github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/clients/policies"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/testutils"

	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/generated/pkg/api"
	workloadsServiceClient "github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/clients/workloads-service"
	dbTesting "github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/database/testing"
	"github.com/dsx-ai-factory/run-ai/control-plane/assets-service/pkg/testing"
	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/clients/authorization"
	"github.com/dsx-ai-factory/run-ai/runai-cluster/common/cluster-capabilities/checker"
	checkerClusterClient "github.com/dsx-ai-factory/run-ai/runai-cluster/common/cluster-capabilities/clients/cluster"
	"github.com/go-chi/chi/v5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/dsx-ai-factory/run-ai/runai-application-packages/datastructs"
)

const (
	urlOci = "/api/v1/asset/datasource/oci"
)

/////////////////////////////////////////////////////////////////////////////////////////////
//    Implementation of the AssetTestFactory
/////////////////////////////////////////////////////////////////////////////////////////////

type OciTestFactory struct {
	_      AssetTestFactory
	router chi.Router
}

func NewOciTestFactory(router chi.Router) *OciTestFactory {
	return &OciTestFactory{router: router}
}

func (c *OciTestFactory) unmarshalList(bytes []byte) []api.AssetMeta {
	var listAllResp api.OciListResponse
	ans := make([]api.AssetMeta, 0)
	err := json.Unmarshal(bytes, &listAllResp)
	Expect(err).To(BeNil())
	for _, val := range listAllResp.Entries {
		ans = append(ans, val.Meta)
	}
	return ans
}

func (c *OciTestFactory) marshalCreationReq(creationMeta api.AssetCreationRequest) string {
	request := api.OciCreationRequest{
		Meta: creationMeta,
		Spec: api.OciAssetSpec{
			Reference: convutils.Ref(testutils.RandString(10)),
			Path:      convutils.Ref("/" + testutils.RandString(8)),
		},
	}
	payload, err := json.Marshal(request)
	Expect(err).To(BeNil())
	return string(payload)
}

func (c *OciTestFactory) marshalUpdateReq(origPayload []byte) string {
	var origOci api.OciAsset
	err := json.Unmarshal(origPayload, &origOci)
	Expect(err).To(BeNil())

	request := api.OciUpdateRequest{
		Meta: api.AssetUpdateRequest{
			Name: testutils.RandString(5),
		},
		Spec: api.OciAssetSpec{
			Reference:    convutils.Ref(testutils.RandString(10)),
			Path:         convutils.Ref("/" + testutils.RandString(8)),
			CredentialId: origOci.Spec.CredentialId, // preserve credential id because it is validated for existence
		},
	}
	payload, err := json.Marshal(request)
	Expect(err).To(BeNil())
	return string(payload)
}

func (c *OciTestFactory) createSystemBasedAsset(_ *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	ociResp, payload, checkSum := createOciAsset(buildRandomSystemOci(nil), c.router, header)
	return ociResp.Meta, payload, checkSum
}

func (c *OciTestFactory) createTenantBasedAsset(_ *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	ociResp, payload, checkSum := createOciAsset(buildRandomTenantOci(nil), c.router, header)
	return ociResp.Meta, payload, checkSum
}

func (c *OciTestFactory) createClusterBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	ociResp, payload, checkSum := createOciAsset(buildRandomClusterOci(randoms, nil), c.router, header)
	return ociResp.Meta, payload, checkSum
}

func (c *OciTestFactory) createProjectBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	ociResp, payload, checkSum := createOciAsset(buildRandomProjectOci(randoms, nil), c.router, header)
	return ociResp.Meta, payload, checkSum
}

func (c *OciTestFactory) createDepartmentBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	ociResp, payload, checkSum := createOciAsset(buildRandomDepartmentOci(randoms, nil), c.router, header)
	return ociResp.Meta, payload, checkSum
}

func (c *OciTestFactory) validateListContent(listRequest *http.Request, expectedUsedBy datastructs.Set[string], createdSpecs ...[]byte) {
	tg := GenericTest[api.OciAssetSpec]{}
	tg.validateListContent(c.router, listRequest, expectedUsedBy, createdSpecs)
}

/////////////////////////////////////////////////////////////////////////////////////////////
//    Asset Builders
/////////////////////////////////////////////////////////////////////////////////////////////

func buildRandomOciHelper(credentialId *string) api.OciCreationRequest {
	return api.OciCreationRequest{
		Meta: api.AssetCreationRequest{
			Name: testutils.RandString(5),
		},
		Spec: api.OciAssetSpec{
			Reference:    convutils.Ref(fmt.Sprintf("harbor.local/%s:latest", testutils.RandString(5))),
			Path:         convutils.Ref("/" + testutils.RandString(5)),
			PullPolicy:   convutils.Ref(api.IMAGEPULLPOLICY_IF_NOT_PRESENT),
			CredentialId: credentialId,
		},
	}
}

func buildRandomProjectOci(randoms *testutils.RandomValues, credentialId *string) api.OciCreationRequest {
	ans := buildRandomOciHelper(credentialId)
	ans.Meta.Scope = api.SCOPE_PROJECT
	ans.Meta.ProjectId = convutils.Ref(int32(randoms.ProjectId))
	return ans
}

func buildRandomDepartmentOci(randoms *testutils.RandomValues, credentialId *string) api.OciCreationRequest {
	ans := buildRandomOciHelper(credentialId)
	ans.Meta.Scope = api.SCOPE_DEPARTMENT
	ans.Meta.DepartmentId = convutils.Ref(randoms.DepartmentId)
	return ans
}

func buildRandomTenantOci(credentialId *string) api.OciCreationRequest {
	ans := buildRandomOciHelper(credentialId)
	ans.Meta.Scope = api.SCOPE_TENANT
	return ans
}

func buildRandomClusterOci(randoms *testutils.RandomValues, credentialId *string) api.OciCreationRequest {
	ans := buildRandomOciHelper(credentialId)
	ans.Meta.Scope = api.SCOPE_CLUSTER
	ans.Meta.ClusterId = convutils.Ref(randoms.ClusterId)
	return ans
}

func buildRandomSystemOci(credentialId *string) api.OciCreationRequest {
	ans := buildRandomOciHelper(credentialId)
	ans.Meta.Scope = api.SCOPE_SYSTEM
	return ans
}

func createOciAsset(ociCreation api.OciCreationRequest, router chi.Router, header *http.Header) (api.OciAsset, []byte, []byte) {
	createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(ociCreation))
	createHttpReq.Header = *header
	Expect(err).To(BeNil())

	createHttpResp := httptest.NewRecorder()
	router.ServeHTTP(createHttpResp, createHttpReq)
	Expect(createHttpResp.Code).To(Equal(http.StatusAccepted))

	var resp api.OciAsset
	respJsonErr := json.Unmarshal(createHttpResp.Body.Bytes(), &resp)
	Expect(respJsonErr).To(BeNil())
	return resp, createHttpResp.Body.Bytes(), nil
}

var _ = Describe("oci specific tests", func() {
	var randoms *testutils.RandomValues
	var differentProject *testutils.RandomValues

	router := CreateRouter()

	notExist := uuid.NewString()

	BeforeEach(func() {
		dbTesting.CleanTables()
		randoms = testutils.NewRandomValues()
		differentProject = randoms.CloneWithDifferentProject()

		authMock := testing.NewRandomsBasedAuthMockClient(randoms, differentProject)
		org_unit.SetMock(org_unit.NewSimpleMock(randoms, differentProject))
		authorization.SetMock(authMock)
		workloadsServiceClient.SetMock(workloadsServiceClient.NewSimpleMockClientFactory())

		checkerClusterClient.SetMock(checkerClusterClient.NewSimpleMockClient().
			WithCluster(randoms.ClusterId, testing.BuildDisplayedCluster(randoms, testing.UnitTestDefaultClusterVersion, false)))
		checker.InitClusterCapabilitiesChecker("", DefaultCheckerClusterConfig, "")

		policies.SetMock(policies.SimpleMockClientFactory{
			SimpleMockClient: policies.SimpleMockClient{
				EffectiveUpdatedAt: time.Now(),
			},
		})
	})

	Context("create oci with docker-registry from different project", func() {
		It("should fail, both should be from the same project", func() {
			dockerRegistry, _, _ := createDockerRegistry(&randoms.ClusterId, buildRandomProjectDockerRegistry(differentProject), router, headerForAdmin(randoms))

			createPayload := buildRandomProjectOci(randoms, &dockerRegistry.Meta.Id)
			createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(createPayload))
			Expect(err).To(BeNil())
			createHttpReq.Header = *headerForAdmin(randoms)

			createHttpResp := httptest.NewRecorder()
			router.ServeHTTP(createHttpResp, createHttpReq)
			Expect(createHttpResp.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Context("create oci with docker-registry which does not exist", func() {
		It("should fail, both should be from the same project", func() {
			createPayload := buildRandomProjectOci(randoms, convutils.Ref(notExist))
			createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(createPayload))
			Expect(err).To(BeNil())
			createHttpReq.Header = *headerForAdmin(randoms)

			createHttpResp := httptest.NewRecorder()
			router.ServeHTTP(createHttpResp, createHttpReq)
			Expect(createHttpResp.Code).To(Equal(http.StatusNotFound))
		})
	})

	Context("create oci with a credential of the wrong kind", func() {
		It("should fail, OCI requires a shared docker-registry credential", func() {
			password, _, _ := createPassword(&randoms.ClusterId, buildRandomProjectPassword(randoms), router, headerForAdmin(randoms))

			createPayload := buildRandomProjectOci(randoms, &password.Meta.Id)
			createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(createPayload))
			Expect(err).To(BeNil())
			createHttpReq.Header = *headerForAdmin(randoms)

			createHttpResp := httptest.NewRecorder()
			router.ServeHTTP(createHttpResp, createHttpReq)
			Expect(createHttpResp.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Context("create oci with a private docker-registry credential", func() {
		It("should fail, OCI requires a shared docker-registry credential", func() {
			priv := buildRandomTenantDockerRegistry()
			priv.Meta.Private = convutils.Ref(true)
			dockerRegistry, _, _ := createDockerRegistry(&randoms.ClusterId, priv, router, headerForAdmin(randoms))

			createPayload := buildRandomProjectOci(randoms, &dockerRegistry.Meta.Id)
			createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(createPayload))
			Expect(err).To(BeNil())
			createHttpReq.Header = *headerForAdmin(randoms)

			createHttpResp := httptest.NewRecorder()
			router.ServeHTTP(createHttpResp, createHttpReq)
			Expect(createHttpResp.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Context("create global scope unauthenticated oci", func() {
		It("should succeed, public oci are allowed to be global", func() {
			createPayload := buildRandomTenantOci(nil)
			createHttpReq, err := http.NewRequest("POST", urlOci, makePayload(createPayload))
			Expect(err).To(BeNil())
			createHttpReq.Header = *headerForAdmin(randoms)

			createHttpResp := httptest.NewRecorder()
			router.ServeHTTP(createHttpResp, createHttpReq)
			Expect(createHttpResp.Code).To(Equal(http.StatusAccepted))
		})
	})

	Context("update OCI asset's spec", func() {
		It("should allow changing all fields", func() {
			url := urlOci

			origAsset := buildRandomTenantOci(nil)

			origAsset.Spec = api.OciAssetSpec{
				Reference:  convutils.Ref("harbor.local/models/phi:orig"),
				Path:       convutils.Ref("/orig/path"),
				PullPolicy: convutils.Ref(api.IMAGEPULLPOLICY_IF_NOT_PRESENT),
			}

			createdAsset, _, _ := createOciAsset(origAsset, router, headerForAdmin(randoms))

			validateAssetSpec(randoms, router, url, createdAsset.Meta.Id, &origAsset.Spec)

			//
			//  now modify the asset
			//
			updateRequest := api.OciUpdateRequest{
				Meta: api.AssetUpdateRequest{
					Name: origAsset.Meta.Name,
				},
				Spec: api.OciAssetSpec{
					Reference:  convutils.Ref("harbor.local/models/phi:updated"),
					Path:       convutils.Ref("/updated/path"),
					PullPolicy: convutils.Ref(api.IMAGEPULLPOLICY_ALWAYS),
				},
			}

			updateAssetSpec(randoms, router, url, createdAsset.Meta.Id, &updateRequest)

			//
			//  validate that the update changed the fields correctly
			//
			validateAssetSpec(randoms, router, url, createdAsset.Meta.Id, &updateRequest.Spec)
		})
	})

	Context("flatten OCI asset", func() {
		It("should flatten public, managed, and existingSecretName imagePullSecret values", func() {
			publicAsset, _, _ := createOciAsset(buildRandomTenantOci(nil), router, headerForAdmin(randoms))

			publicReq := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(api.AssetFlatRequest{
				AssetId: publicAsset.Meta.Id, WorkloadType: api.WORKLOADTYPE_INFERENCE, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
			}))
			publicReq.Header = *headerForAdmin(randoms)
			publicResp := httptest.NewRecorder()
			router.ServeHTTP(publicResp, publicReq)
			Expect(publicResp.Code).To(Equal(http.StatusOK), publicResp.Body.String())
			var flatPublic api.AssetFlatResponse
			Expect(json.Unmarshal(publicResp.Body.Bytes(), &flatPublic)).To(Succeed())
			Expect(flatPublic.Worker.Storage.Oci).NotTo(BeNil())
			Expect((*flatPublic.Worker.Storage.Oci)[0].ImagePullSecret).To(BeNil())

			managedReq := buildRandomProjectDockerRegistry(randoms)
			managed, _, _ := createDockerRegistry(&randoms.ClusterId, managedReq, router, headerForAdmin(randoms))
			ociManaged, _, _ := createOciAsset(buildRandomProjectOci(randoms, &managed.Meta.Id), router, headerForAdmin(randoms))

			managedReqFlat := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(api.AssetFlatRequest{
				AssetId: ociManaged.Meta.Id, WorkloadType: api.WORKLOADTYPE_INFERENCE, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
			}))
			managedReqFlat.Header = *headerForAdmin(randoms)
			managedResp := httptest.NewRecorder()
			router.ServeHTTP(managedResp, managedReqFlat)
			Expect(managedResp.Code).To(Equal(http.StatusOK), managedResp.Body.String())
			var flatManaged api.AssetFlatResponse
			Expect(json.Unmarshal(managedResp.Body.Bytes(), &flatManaged)).To(Succeed())
			Expect(*(*flatManaged.Worker.Storage.Oci)[0].ImagePullSecret).To(Equal("dockerregistry-" + strings.ToLower(managed.Meta.Name)))

			existingReq := buildRandomProjectDockerRegistry(randoms)
			existingReq.Spec.ExistingSecretName = convutils.Ref("existing-harbor-secret")
			existingReq.Spec.User, existingReq.Spec.Password, existingReq.Spec.Url = nil, nil, nil
			existing, _, _ := createDockerRegistry(&randoms.ClusterId, existingReq, router, headerForAdmin(randoms))
			ociExisting, _, _ := createOciAsset(buildRandomProjectOci(randoms, &existing.Meta.Id), router, headerForAdmin(randoms))

			existingReqFlat := httptest.NewRequest(http.MethodPost, urlToFlat, makePayload(api.AssetFlatRequest{
				AssetId: ociExisting.Meta.Id, WorkloadType: api.WORKLOADTYPE_INFERENCE, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
			}))
			existingReqFlat.Header = *headerForAdmin(randoms)
			existingResp := httptest.NewRecorder()
			router.ServeHTTP(existingResp, existingReqFlat)
			Expect(existingResp.Code).To(Equal(http.StatusOK), existingResp.Body.String())
			var flatExisting api.AssetFlatResponse
			Expect(json.Unmarshal(existingResp.Body.Bytes(), &flatExisting)).To(Succeed())
			Expect(*(*flatExisting.Worker.Storage.Oci)[0].ImagePullSecret).To(Equal("existing-harbor-secret"))
		})
	})
})
