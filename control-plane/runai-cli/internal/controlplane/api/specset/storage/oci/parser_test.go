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

const (
	NewFullExample    = "reference=REF,path=PATH,pull-policy=Always,image-pull-secret=SECRET,name=NAME"
	NewMinimalExample = "reference=REF,path=PATH"
)

func TestJobs(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "OCI Parser Validation Tests")
}

var _ = Describe("Parser Tests", func() {
	Context("Sanity validation", func() {
		It("Set everything", func() {
			ap := NewParser(NewFullExample)
			err := ap.Parse()
			Expect(err).To(BeNil())
			Expect(*ap.Get(Reference)).To(Equal("REF"))
			Expect(*ap.Get(Path)).To(Equal("PATH"))
			Expect(*ap.Get(PullPolicy)).To(Equal("Always"))
			Expect(*ap.Get(ImagePullSecret)).To(Equal("SECRET"))
			Expect(*ap.Get(Name)).To(Equal("NAME"))
		})
	})

	Context("New OCI validation", func() {
		It("Set everything", func() {
			volume, err := NewOci(NewFullExample)
			Expect(err).To(BeNil())
			Expect(volume.GetReference()).To(Equal("REF"))
			Expect(volume.GetPath()).To(Equal("PATH"))
			Expect(string(volume.GetPullPolicy())).To(Equal("Always"))
			Expect(volume.GetImagePullSecret()).To(Equal("SECRET"))
			Expect(volume.GetName()).To(Equal("NAME"))
		})

		It("Set minimal", func() {
			volume, err := NewOci(NewMinimalExample)
			Expect(err).To(BeNil())
			Expect(volume.GetReference()).To(Equal("REF"))
			Expect(volume.GetPath()).To(Equal("PATH"))
			Expect(volume.HasPullPolicy()).To(Equal(false))
			Expect(volume.HasImagePullSecret()).To(Equal(false))
			Expect(volume.GetName()).To(Equal(""))
		})

		It("Multiple volumes preserve order and independent pull policies", func() {
			volumes, err := NewList([]string{
				"path=/a,reference=registry.local:5000/a:v1,pull-policy=Always",
				"reference=registry.local/b:v2,path=/b,pull-policy=Never",
			})
			Expect(err).To(BeNil())
			Expect(volumes).To(HaveLen(2))
			Expect(volumes[0].GetReference()).To(Equal("registry.local:5000/a:v1"))
			Expect(volumes[0].GetPath()).To(Equal("/a"))
			Expect(string(volumes[0].GetPullPolicy())).To(Equal("Always"))
			Expect(volumes[1].GetReference()).To(Equal("registry.local/b:v2"))
			Expect(volumes[1].GetPath()).To(Equal("/b"))
			Expect(string(volumes[1].GetPullPolicy())).To(Equal("Never"))
		})

		It("Missing reference", func() {
			volume, err := NewOci("path=PATH")
			Expect(err).To(HaveOccurred())
			Expect(volume).To(BeNil())
		})

		It("Missing path", func() {
			volume, err := NewOci("reference=REF")
			Expect(err).To(HaveOccurred())
			Expect(volume).To(BeNil())
		})

		It("Unknown key", func() {
			volume, err := NewOci("reference=REF,path=PATH,foo=bar")
			Expect(err).To(HaveOccurred())
			Expect(volume).To(BeNil())
		})

		It("Invalid pull-policy", func() {
			volume, err := NewOci("reference=REF,path=PATH,pull-policy=Sometimes")
			Expect(err).To(HaveOccurred())
			Expect(volume).To(BeNil())
		})

		It("Lowercase pull-policy", func() {
			volume, err := NewOci("reference=REF,path=PATH,pull-policy=always")
			Expect(err).To(HaveOccurred())
			Expect(volume).To(BeNil())
		})
	})
})
