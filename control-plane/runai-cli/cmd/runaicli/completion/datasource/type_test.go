/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package datasource

import (
	"testing"

	"github.com/spf13/cobra"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDatasourceCompletion(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Datasource Completion Suite")
}

var _ = Describe("TypeFlagCompletion", func() {
	It("should return all available datasource types", func() {
		completions, directive := TypeFlagCompletion(nil, nil, "")

		Expect(directive).To(Equal(cobra.ShellCompDirectiveNoFileComp))
		Expect(completions).To(Equal([]string{"nfs", "pvc", "s3", "oci", "git", "hostPath", "configMap", "secretVolume", "dataVolume"}))
		Expect(completions).To(ContainElement("oci"))
	})
})
