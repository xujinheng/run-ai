/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package manipulate

import (
	openapi "github.com/dsx-ai-factory/run-ai/runai-clients/assets-service-client/generated"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("OCI datasource list mapping", func() {
	It("maps ASSETKIND_OCI to display type OCI", func() {
		ds := newTestDatasourceEntry("my-oci-model", openapi.ASSETKIND_OCI, "Project")
		result := BriefDatasourceFromEntry(ds)
		Expect(result.Type).To(Equal("OCI"))
	})
})
