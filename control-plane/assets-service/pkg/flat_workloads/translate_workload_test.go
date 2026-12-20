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
	ociAsset := func(credentialId *string) dbmodel.AssetsContainedInWorkload {
		return dbmodel.AssetsContainedInWorkload{
			AssetMetaRec: dbmodel.AssetMetaRec{AssetMeta: dbmodel.AssetMeta{Id: "model", Kind: api.ASSETKIND_OCI}},
			AssetsOci: &dbmodel.OciAssetRec{OciAssetSpec: api.OciAssetSpec{
				Reference:    convutils.Ref("registry/model:v1"),
				Path:         convutils.Ref("/models"),
				CredentialId: credentialId,
			}},
		}
	}

	It("overrides only the mount path", func() {
		asset := ociAsset(nil)
		overrides := map[string]*api.DataSourceOverrides{"model": {ContainerPath: convutils.Ref("/custom")}}
		payload, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{asset}, nil, nil, overrides, nil)
		Expect(err).To(BeNil())
		Expect(payload["storage"]).To(HaveKeyWithValue("oci", []map[string]interface{}{{"reference": "registry/model:v1", "path": "/custom"}}))
		Expect(*asset.AssetsOci.Path).To(Equal("/models"))
	})

	It("translates OCI when workloadType is omitted", func() {
		payload, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), "", []dbmodel.AssetsContainedInWorkload{ociAsset(nil)}, nil, nil, nil, nil)
		Expect(err).To(BeNil())
		Expect(payload["storage"]).To(HaveKeyWithValue("oci", []map[string]interface{}{{"reference": "registry/model:v1", "path": "/models"}}))
	})

	It("rejects OCI datasources on non-inference workloads", func() {
		_, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeWorkspace, []dbmodel.AssetsContainedInWorkload{ociAsset(nil)}, nil, nil, nil, nil)
		Expect(err).NotTo(BeNil())
		Expect(err.Code).To(Equal(int32(400)))
		Expect(err.Message).To(Equal("Workspace workload cannot use data-source asset of type oci"))
	})

	It("maps a managed docker-registry credential to dockerregistry-<name>", func() {
		credentialId := "cred-managed"
		credentials := map[string]dbmodel.CredentialsAssetSpecs{
			credentialId: {
				AssetMetaRec: dbmodel.AssetMetaRec{AssetMeta: dbmodel.AssetMeta{
					Id:   credentialId,
					Name: "Harbor",
					Kind: api.ASSETKIND_DOCKER_REGISTRY,
				}},
				AssetsDockerRegistry: &dbmodel.DockerRegistryRecord{},
			},
		}
		payload, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{ociAsset(convutils.Ref(credentialId))}, credentials, nil, nil, nil)
		Expect(err).To(BeNil())
		Expect(payload["storage"]).To(HaveKeyWithValue("oci", []map[string]interface{}{{
			"reference":       "registry/model:v1",
			"path":            "/models",
			"imagePullSecret": "dockerregistry-harbor",
		}}))
	})

	It("maps a docker-registry credential with existingSecretName", func() {
		credentialId := "cred-existing"
		credentials := map[string]dbmodel.CredentialsAssetSpecs{
			credentialId: {
				AssetMetaRec: dbmodel.AssetMetaRec{AssetMeta: dbmodel.AssetMeta{
					Id:   credentialId,
					Name: "harbor",
					Kind: api.ASSETKIND_DOCKER_REGISTRY,
				}},
				AssetsDockerRegistry: &dbmodel.DockerRegistryRecord{
					DockerRegistrySpec: api.DockerRegistrySpec{ExistingSecretName: convutils.Ref("existing-harbor-secret")},
				},
			},
		}
		payload, _, err := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{ociAsset(convutils.Ref(credentialId))}, credentials, nil, nil, nil)
		Expect(err).To(BeNil())
		Expect(payload["storage"]).To(HaveKeyWithValue("oci", []map[string]interface{}{{
			"reference":       "registry/model:v1",
			"path":            "/models",
			"imagePullSecret": "existing-harbor-secret",
		}}))
	})

	It("rejects a missing or invalid docker-registry credential", func() {
		_, _, missingErr := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{ociAsset(convutils.Ref("missing-cred"))}, map[string]dbmodel.CredentialsAssetSpecs{}, nil, nil, nil)
		Expect(missingErr).NotTo(BeNil())
		Expect(missingErr.Message).To(Equal("OCI requires a shared docker-registry credential"))

		privateId := "cred-private"
		privateCredentials := map[string]dbmodel.CredentialsAssetSpecs{
			privateId: {
				AssetMetaRec: dbmodel.AssetMetaRec{AssetMeta: dbmodel.AssetMeta{
					Id:      privateId,
					Name:    "private-harbor",
					Kind:    api.ASSETKIND_DOCKER_REGISTRY,
					Private: convutils.Ref(true),
				}},
				AssetsDockerRegistry: &dbmodel.DockerRegistryRecord{},
			},
		}
		_, _, privateErr := TranslateToFlatWorkload(auth.MockAuthInfo(), auth.WorkloadTypeInference, []dbmodel.AssetsContainedInWorkload{ociAsset(convutils.Ref(privateId))}, privateCredentials, nil, nil, nil)
		Expect(privateErr).NotTo(BeNil())
		Expect(privateErr.Message).To(Equal("OCI requires a shared docker-registry credential"))
	})
})
