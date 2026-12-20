/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package displayer_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/workload/describe/displayer"
	openapi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
)

var _ = Describe("BuildStorageFromWorkloadSpec OCI volumes", func() {
	It("builds an OCI volume from reference and path", func() {
		oci := openapi.NewOciInstance()
		oci.SetReference("harbor.local/models/phi:image-volume")
		oci.SetPath("/models")

		storage := displayer.BuildStorageFromWorkloadSpec(nil, nil, nil, nil, nil, nil, nil, []openapi.OciInstance{*oci})

		Expect(storage).NotTo(BeNil())
		Expect(storage.OCIs).To(HaveLen(1))
		Expect(storage.OCIs[0].Name).To(Equal("harbor.local/models/phi:image-volume"))
		Expect(storage.OCIs[0].MountPath).To(Equal("/models"))
	})

	It("falls back to name when reference is unset", func() {
		oci := openapi.NewOciInstance()
		oci.SetName("phi-volume")
		oci.SetPath("/models")

		storage := displayer.BuildStorageFromWorkloadSpec(nil, nil, nil, nil, nil, nil, nil, []openapi.OciInstance{*oci})

		Expect(storage).NotTo(BeNil())
		Expect(storage.OCIs).To(HaveLen(1))
		Expect(storage.OCIs[0].Name).To(Equal("phi-volume"))
		Expect(storage.OCIs[0].MountPath).To(Equal("/models"))
	})

	It("returns nil when the OCI list is empty", func() {
		storage := displayer.BuildStorageFromWorkloadSpec(nil, nil, nil, nil, nil, nil, nil, []openapi.OciInstance{})
		Expect(storage).To(BeNil())
	})
})
