/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package iw_tw_workloads

import (
	"context"

	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/composer"
	workloadsApi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/testutils"
	"github.com/ghodss/yaml"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
)

var _ = Describe("Training composer OCI isolation", func() {
	It("drops storage.oci instead of mounting an ImageVolume", func() {
		specYaml, err := testutils.LoadInputFile("storage_oci_training", ".")
		Expect(err).NotTo(HaveOccurred())

		var spec workloadsApi.SupersetSpec
		Expect(yaml.Unmarshal(specYaml, &spec)).To(Succeed())

		c := NewInterTrainJobComposer(
			string(workloadsApi.WORKLOADTYPE_TRAINING),
			"train-oci",
			"team-a",
			"runai-team-a",
			"tester",
			nil,
			composer.FieldsComposerOptions{},
			nil,
		)
		c.WithClusterStorageConfig(testClusterStorageConfig("https://mock-q7z3k.example.com", false))

		target := NewMinimalBatchJobTarget()
		Expect(c.Compose(context.Background(), convutils.Ref(spec), target)()).To(BeNil())

		podSpec := target.Job.Spec.Template.Spec
		for _, volume := range podSpec.Volumes {
			Expect(volume.Image).To(BeNil())
		}
		Expect(podSpec.ImagePullSecrets).NotTo(ContainElement(corev1.LocalObjectReference{Name: "harbor-shared"}))
	})
})
