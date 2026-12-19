/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package oci

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestOCI(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "OCI volume parser")
}

var _ = Describe("NewList", func() {
	It("keeps references in order and applies pull policies independently", func() {
		volumes, err := NewList([]string{
			"path=/a,reference=registry.local:5000/a:v1,pull-policy=Always",
			"reference=registry.local/b:v2,path=/b,pull-policy=Never",
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(volumes).To(HaveLen(2))
		Expect(volumes[0].GetReference()).To(Equal("registry.local:5000/a:v1"))
		Expect(string(volumes[0].GetPullPolicy())).To(Equal("Always"))
		Expect(volumes[1].GetReference()).To(Equal("registry.local/b:v2"))
		Expect(string(volumes[1].GetPullPolicy())).To(Equal("Never"))
	})

	DescribeTable("rejects malformed attributes", func(value string) {
		_, err := NewList([]string{value})
		Expect(err).To(HaveOccurred())
	},
		Entry("empty reference", "reference=,path=/models"),
		Entry("empty path", "reference=model,path="),
		Entry("empty secret", "reference=model,path=/models,image-pull-secret="),
		Entry("bare name", "reference=model,path=/models,name"),
		Entry("unknown bare key", "reference=model,path=/models,unknown"),
		Entry("duplicate path", "reference=model,path=/models,path=/other"),
	)
})
