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
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/datastructs"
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
)

const (
	urlOci = "/api/v1/asset/datasource/oci"
)

func tenantPublicOci(name string) api.OciCreationRequest {
	return api.OciCreationRequest{
		Meta: api.AssetCreationRequest{Name: name, Scope: api.SCOPE_TENANT},
		Spec: api.OciAssetSpec{
			Reference:  "harbor.local/models/phi:latest",
			Path:       "/models",
			PullPolicy: convutils.Ref(api.IMAGEPULLPOLICY_IF_NOT_PRESENT),
		},
	}
}

func projectOci(randoms *testutils.RandomValues, credentialId *string) api.OciCreationRequest {
	req := tenantPublicOci(testutils.RandString(8))
	req.Meta.Scope = api.SCOPE_PROJECT
	req.Meta.ProjectId = convutils.Ref(int32(randoms.ProjectId))
	req.Spec.CredentialId = credentialId
	return req
}

func serveAsset(router chi.Router, method, url string, header *http.Header, payload interface{}) *httptest.ResponseRecorder {
	var req *http.Request
	var err error
	if payload != nil {
		req, err = http.NewRequest(method, url, makePayload(payload))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}
	Expect(err).To(BeNil())
	req.Header = *header
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}

func createOciAsset(router chi.Router, header *http.Header, payload api.OciCreationRequest) api.OciAsset {
	asset, _ := postOciAsset(router, header, payload)
	return asset
}

func postOciAsset(router chi.Router, header *http.Header, payload api.OciCreationRequest) (api.OciAsset, []byte) {
	resp := serveAsset(router, http.MethodPost, urlOci, header, payload)
	Expect(resp.Code).To(Equal(http.StatusAccepted), resp.Body.String())
	var created api.OciAsset
	Expect(json.Unmarshal(resp.Body.Bytes(), &created)).To(Succeed())
	Expect(created.Meta.Kind).To(Equal(api.ASSETKIND_OCI))
	return created, resp.Body.Bytes()
}

func flattenAsset(router chi.Router, randoms *testutils.RandomValues, assetId string, workloadType api.WorkloadType) api.AssetFlatResponse {
	resp := serveAsset(router, http.MethodPost, urlToFlat, headerForAdmin(randoms), api.AssetFlatRequest{
		AssetId: assetId, WorkloadType: workloadType, ClusterId: randoms.ClusterId, ProjectId: randoms.ProjectIdStr,
	})
	Expect(resp.Code).To(Equal(http.StatusOK), resp.Body.String())
	var flat api.AssetFlatResponse
	Expect(json.Unmarshal(resp.Body.Bytes(), &flat)).To(Succeed())
	return flat
}

func ociNameAvailability(router chi.Router, randoms *testutils.RandomValues, name string) int {
	url := fmt.Sprintf("%s?kind=oci&assetName=%s&scopeType=tenant", urlNameAvailability, name)
	return serveAsset(router, http.MethodGet, url, headerForAdmin(randoms), nil).Code
}

func ociAssetCount(router chi.Router, randoms *testutils.RandomValues, name string) int64 {
	resp := serveAsset(router, http.MethodGet, fmt.Sprintf("%s?kind=oci&name=%s", urlCountAssets, name), headerForAdmin(randoms), nil)
	Expect(resp.Code).To(Equal(http.StatusOK), resp.Body.String())
	var counted api.AssetCountResponse
	Expect(json.Unmarshal(resp.Body.Bytes(), &counted)).To(Succeed())
	return counted.Result
}

var _ = Describe("oci specific tests", func() {
	var randoms *testutils.RandomValues
	var differentProject *testutils.RandomValues
	router := CreateRouter()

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
			SimpleMockClient: policies.SimpleMockClient{EffectiveUpdatedAt: time.Now()},
		})
	})

	DescribeTable("rejects invalid OCI specs on create and update", func(spec api.OciAssetSpec) {
		req := tenantPublicOci(testutils.RandString(8))
		asset := createOciAsset(router, headerForAdmin(randoms), req)
		req.Meta.Name = testutils.RandString(8)
		req.Spec = spec
		resp := serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), req)
		Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
		update := api.OciUpdateRequest{Meta: api.AssetUpdateRequest{Name: asset.Meta.Name}, Spec: spec}
		resp = serveAsset(router, http.MethodPut, urlOci+"/"+asset.Meta.Id, headerForAdmin(randoms), update)
		Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
	},
		Entry("empty reference", api.OciAssetSpec{Path: "/model"}),
		Entry("empty path", api.OciAssetSpec{Reference: "image"}),
		Entry("long reference", api.OciAssetSpec{Reference: strings.Repeat("x", 2049), Path: "/model"}),
		Entry("long path", api.OciAssetSpec{Reference: "image", Path: strings.Repeat("x", 4097)}),
		Entry("invalid pull policy", api.OciAssetSpec{Reference: "image", Path: "/model", PullPolicy: convutils.Ref(api.ImagePullPolicy("invalid"))}),
		Entry("invalid credential ID", api.OciAssetSpec{Reference: "image", Path: "/model", CredentialId: convutils.Ref("invalid")}),
	)

	Context("public OCI lifecycle at tenant scope", func() {
		It("creates, lists, updates, and deletes a public OCI asset", func() {
			name := testutils.RandString(8)
			Expect(ociNameAvailability(router, randoms, name)).To(Equal(http.StatusNoContent))

			created := createOciAsset(router, headerForAdmin(randoms), tenantPublicOci(name))
			Expect(ociNameAvailability(router, randoms, name)).To(Equal(http.StatusConflict))
			Expect(ociAssetCount(router, randoms, name)).To(Equal(int64(1)))

			got := serveAsset(router, http.MethodGet, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), nil)
			Expect(got.Code).To(Equal(http.StatusOK), got.Body.String())
			var fetched api.OciAsset
			Expect(json.Unmarshal(got.Body.Bytes(), &fetched)).To(Succeed())
			Expect(fetched.Spec.Reference).To(Equal(created.Spec.Reference))
			Expect(fetched.Spec.Path).To(Equal(created.Spec.Path))

			listed := serveAsset(router, http.MethodGet, urlOci, headerForAdmin(randoms), nil)
			Expect(listed.Code).To(Equal(http.StatusOK), listed.Body.String())
			var listResp api.OciListResponse
			Expect(json.Unmarshal(listed.Body.Bytes(), &listResp)).To(Succeed())
			Expect(listResp.Entries).To(ContainElement(WithTransform(func(e api.OciAsset) string { return e.Meta.Id }, Equal(created.Meta.Id))))

			agg := serveAsset(router, http.MethodGet, urlDatasource, headerForAdmin(randoms), nil)
			Expect(agg.Code).To(Equal(http.StatusOK), agg.Body.String())
			var ds api.DatasourceListResponse
			Expect(json.Unmarshal(agg.Body.Bytes(), &ds)).To(Succeed())
			found := false
			for _, entry := range ds.Entries {
				if entry.Meta.Id == created.Meta.Id {
					Expect(entry.Meta.Kind).To(Equal(api.ASSETKIND_OCI))
					Expect(entry.Spec.Oci).To(HaveValue(Equal(created.Spec)))
					found = true
				}
			}
			Expect(found).To(BeTrue())

			updatedName := name + "-upd"
			update := api.OciUpdateRequest{
				Meta: api.AssetUpdateRequest{Name: updatedName},
				Spec: api.OciAssetSpec{
					Reference:  "harbor.local/models/phi:v2",
					Path:       "/mnt/model",
					PullPolicy: convutils.Ref(api.IMAGEPULLPOLICY_ALWAYS),
				},
			}
			upd := serveAsset(router, http.MethodPut, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), update)
			Expect(upd.Code).To(Equal(http.StatusAccepted), upd.Body.String())

			got = serveAsset(router, http.MethodGet, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), nil)
			Expect(got.Code).To(Equal(http.StatusOK), got.Body.String())
			Expect(json.Unmarshal(got.Body.Bytes(), &fetched)).To(Succeed())
			Expect(fetched.Meta.Name).To(Equal(updatedName))
			Expect(fetched.Spec.Reference).To(Equal("harbor.local/models/phi:v2"))
			Expect(fetched.Spec.Path).To(Equal("/mnt/model"))
			Expect(*fetched.Spec.PullPolicy).To(Equal(api.IMAGEPULLPOLICY_ALWAYS))

			del := serveAsset(router, http.MethodDelete, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), nil)
			Expect(del.Code).To(Equal(http.StatusAccepted), del.Body.String())
			missing := serveAsset(router, http.MethodGet, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), nil)
			Expect(missing.Code).To(Equal(http.StatusNotFound))
			Expect(ociAssetCount(router, randoms, updatedName)).To(Equal(int64(0)))
		})
	})

	Context("shared docker-registry credential binding", func() {
		It("creates a project OCI asset that references a shared docker-registry credential in the same project", func() {
			cred, _, _ := createDockerRegistry(&randoms.ClusterId, buildRandomProjectDockerRegistry(randoms), router, headerForAdmin(randoms))
			createOciAsset(router, headerForAdmin(randoms), projectOci(randoms, &cred.Meta.Id))
		})
	})

	Context("flattening via POST /api/v1/asset/flat", func() {
		It("flattens a public OCI asset with empty imagePullSecret", func() {
			created := createOciAsset(router, headerForAdmin(randoms), tenantPublicOci(testutils.RandString(8)))
			flat := flattenAsset(router, randoms, created.Meta.Id, api.WORKLOADTYPE_INFERENCE)
			Expect(flat.Worker.Storage).NotTo(BeNil())
			Expect(flat.Worker.Storage.Oci).NotTo(BeNil())
			Expect(*flat.Worker.Storage.Oci).To(HaveLen(1))
			oci := (*flat.Worker.Storage.Oci)[0]
			Expect(oci.Reference).To(HaveValue(Equal(created.Spec.Reference)))
			Expect(oci.Path).To(HaveValue(Equal(created.Spec.Path)))
			Expect(oci.PullPolicy).To(HaveValue(Equal(api.IMAGEPULLPOLICY_IF_NOT_PRESENT)))
			Expect(convutils.Deref(oci.ImagePullSecret, "")).To(BeEmpty())
		})

		It("flattens a managed docker-registry credential to dockerregistry-<name>", func() {
			credReq := buildRandomProjectDockerRegistry(randoms)
			cred, _, _ := createDockerRegistry(&randoms.ClusterId, credReq, router, headerForAdmin(randoms))
			created := createOciAsset(router, headerForAdmin(randoms), projectOci(randoms, &cred.Meta.Id))
			flat := flattenAsset(router, randoms, created.Meta.Id, api.WORKLOADTYPE_INFERENCE)
			Expect(flat.Worker.Storage.Oci).NotTo(BeNil())
			Expect(*(*flat.Worker.Storage.Oci)[0].ImagePullSecret).To(Equal("dockerregistry-" + strings.ToLower(cred.Meta.Name)))
		})

		It("flattens a docker-registry credential with existingSecretName", func() {
			credReq := buildRandomProjectDockerRegistry(randoms)
			credReq.Spec.ExistingSecretName = convutils.Ref("existing-harbor-secret")
			credReq.Spec.User, credReq.Spec.Password, credReq.Spec.Url = nil, nil, nil
			cred, _, _ := createDockerRegistry(&randoms.ClusterId, credReq, router, headerForAdmin(randoms))
			created := createOciAsset(router, headerForAdmin(randoms), projectOci(randoms, &cred.Meta.Id))
			flat := flattenAsset(router, randoms, created.Meta.Id, api.WORKLOADTYPE_INFERENCE)
			Expect(flat.Worker.Storage.Oci).NotTo(BeNil())
			Expect(*(*flat.Worker.Storage.Oci)[0].ImagePullSecret).To(Equal("existing-harbor-secret"))
		})
	})

	Context("credential validation errors", func() {
		It("rejects a credentialId from a different project", func() {
			cred, _, _ := createDockerRegistry(&differentProject.ClusterId, buildRandomProjectDockerRegistry(differentProject), router, headerForAdmin(differentProject))
			resp := serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), projectOci(randoms, &cred.Meta.Id))
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
		})

		It("returns 404 for a nonexistent credentialId", func() {
			// Prove the OCI route is mounted; otherwise a missing endpoint 404 would look like a missing credential.
			createOciAsset(router, headerForAdmin(randoms), tenantPublicOci(testutils.RandString(8)))
			resp := serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), projectOci(randoms, convutils.Ref(uuid.NewString())))
			Expect(resp.Code).To(Equal(http.StatusNotFound), resp.Body.String())
		})

		It("rejects a credential of the wrong kind", func() {
			password, _, _ := createPassword(&randoms.ClusterId, buildRandomProjectPassword(randoms), router, headerForAdmin(randoms))
			resp := serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), projectOci(randoms, &password.Meta.Id))
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())

			accessKey, _, _ := createAccessKey(&randoms.ClusterId, buildRandomProjectAccessKey(randoms), router, headerForAdmin(randoms))
			resp = serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), projectOci(randoms, &accessKey.Meta.Id))
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
		})

		It("rejects a personal private docker-registry credential", func() {
			priv := buildRandomTenantDockerRegistry()
			priv.Meta.Private = convutils.Ref(true)
			cred, _, _ := createDockerRegistry(&randoms.ClusterId, priv, router, headerForAdmin(randoms))
			resp := serveAsset(router, http.MethodPost, urlOci, headerForAdmin(randoms), projectOci(randoms, &cred.Meta.Id))
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
		})

		It("rejects updating a public project OCI asset to a wrong-kind or private credential", func() {
			created := createOciAsset(router, headerForAdmin(randoms), projectOci(randoms, nil))
			update := api.OciUpdateRequest{
				Meta: api.AssetUpdateRequest{Name: created.Meta.Name},
				Spec: api.OciAssetSpec{
					Reference:  created.Spec.Reference,
					Path:       created.Spec.Path,
					PullPolicy: created.Spec.PullPolicy,
				},
			}

			password, _, _ := createPassword(&randoms.ClusterId, buildRandomProjectPassword(randoms), router, headerForAdmin(randoms))
			update.Spec.CredentialId = &password.Meta.Id
			resp := serveAsset(router, http.MethodPut, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), update)
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())

			accessKey, _, _ := createAccessKey(&randoms.ClusterId, buildRandomProjectAccessKey(randoms), router, headerForAdmin(randoms))
			update.Spec.CredentialId = &accessKey.Meta.Id
			resp = serveAsset(router, http.MethodPut, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), update)
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())

			priv := buildRandomTenantDockerRegistry()
			priv.Meta.Private = convutils.Ref(true)
			privateCred, _, _ := createDockerRegistry(&randoms.ClusterId, priv, router, headerForAdmin(randoms))
			update.Spec.CredentialId = &privateCred.Meta.Id
			resp = serveAsset(router, http.MethodPut, fmt.Sprintf("%s/%s", urlOci, created.Meta.Id), headerForAdmin(randoms), update)
			Expect(resp.Code).To(Equal(http.StatusBadRequest), resp.Body.String())
		})
	})
})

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

func (c *OciTestFactory) marshalCreationReq(meta api.AssetCreationRequest) string {
	req := tenantPublicOci(meta.Name)
	req.Meta = meta
	payload, err := json.Marshal(req)
	Expect(err).To(Succeed())
	return string(payload)
}

func (c *OciTestFactory) marshalUpdateReq(origPayload []byte) string {
	var orig api.OciAsset
	Expect(json.Unmarshal(origPayload, &orig)).To(Succeed())
	orig.Spec.Reference = "harbor.local/models/phi:v2"
	payload, err := json.Marshal(api.OciUpdateRequest{Meta: api.AssetUpdateRequest{Name: testutils.RandString(5)}, Spec: orig.Spec})
	Expect(err).To(Succeed())
	return string(payload)
}

func (c *OciTestFactory) create(header *http.Header, meta api.AssetCreationRequest) (api.AssetMeta, []byte, []byte) {
	meta.Name = testutils.RandString(8)
	req := tenantPublicOci(meta.Name)
	req.Meta = meta
	asset, payload := postOciAsset(c.router, header, req)
	return asset.Meta, payload, nil
}

func (c *OciTestFactory) createSystemBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	return c.create(header, api.AssetCreationRequest{Scope: api.SCOPE_SYSTEM})
}

func (c *OciTestFactory) createTenantBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	return c.create(header, api.AssetCreationRequest{Scope: api.SCOPE_TENANT})
}

func (c *OciTestFactory) createProjectBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	return c.create(header, api.AssetCreationRequest{Scope: api.SCOPE_PROJECT, ProjectId: convutils.Ref(int32(randoms.ProjectId))})
}

func (c *OciTestFactory) createClusterBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	return c.create(header, api.AssetCreationRequest{Scope: api.SCOPE_CLUSTER, ClusterId: convutils.Ref(randoms.ClusterId)})
}

func (c *OciTestFactory) createDepartmentBasedAsset(randoms *testutils.RandomValues, header *http.Header) (api.AssetMeta, []byte, []byte) {
	return c.create(header, api.AssetCreationRequest{Scope: api.SCOPE_DEPARTMENT, DepartmentId: convutils.Ref(randoms.DepartmentId)})
}

func (c *OciTestFactory) validateListContent(listRequest *http.Request, expectedUsedBy datastructs.Set[string], createdSpecs ...[]byte) {
	tg := GenericTest[api.OciAssetSpec]{}
	tg.validateListContent(c.router, listRequest, expectedUsedBy, createdSpecs)
}
