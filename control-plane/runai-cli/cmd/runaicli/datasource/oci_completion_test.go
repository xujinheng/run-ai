/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package datasource_test

import (
	dsCompletion "github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/cmd/runaicli/completion/datasource"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("OCI datasource type completion", func() {
	It("includes oci in datasource type completion", func() {
		types, _ := dsCompletion.TypeFlagCompletion(nil, nil, "")
		Expect(types).To(ContainElement("oci"))
	})
})
