/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package spec

import (
	"context"
	"encoding/json"

	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

func inferenceCmdWithOciFlags() (*GeneralSpec, *cobra.Command) {
	project := "p301"
	gs := NewInferenceSpec()
	cmd := &cobra.Command{Use: "submit"}
	gs.SetFlags(cmd, &project)
	return gs, cmd
}

func inferenceStorageJSON(gs *GeneralSpec) map[string]interface{} {
	infwSpec, err := gs.GenerateInferenceSpec(context.Background(), "cluster-id", nil)
	Expect(err).To(BeNil())
	raw, err := json.Marshal(infwSpec)
	Expect(err).To(Succeed())
	var decoded map[string]interface{}
	Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
	storage, _ := decoded["storage"].(map[string]interface{})
	return storage
}

var _ = Describe("OCI submit flags", func() {
	It("registers a repeatable --oci flag only for Standard Inference", func() {
		project := "p301"
		inferenceCmd := &cobra.Command{Use: "inference"}
		NewInferenceSpec().SetFlags(inferenceCmd, &project)
		ociFlag := inferenceCmd.Flags().Lookup("oci")
		Expect(ociFlag).NotTo(BeNil())
		Expect(ociFlag.Value.Type()).To(Equal("stringArray"))

		for _, gs := range []*GeneralSpec{NewTrainingSpec(), NewWorkspaceSpec(), NewDistributedSpec(api.LWS)} {
			cmd := &cobra.Command{Use: "other"}
			gs.SetFlags(cmd, &project)
			Expect(cmd.Flags().Lookup("oci")).To(BeNil())
		}
	})

	It("serializes a full --oci flag into storage.oci", func() {
		gs, cmd := inferenceCmdWithOciFlags()
		Expect(cmd.Flags().Lookup("oci")).NotTo(BeNil())
		Expect(cmd.ParseFlags([]string{"--oci", "reference=harbor.local/models/phi:image-volume,path=/models,pull-policy=IfNotPresent,image-pull-secret=harbor-secret,name=phi4"})).To(Succeed())

		storage := inferenceStorageJSON(gs)
		Expect(storage).NotTo(BeNil())
		oci, ok := storage["oci"].([]interface{})
		Expect(ok).To(BeTrue())
		Expect(oci).To(HaveLen(1))
		entry := oci[0].(map[string]interface{})
		Expect(entry["reference"]).To(Equal("harbor.local/models/phi:image-volume"))
		Expect(entry["path"]).To(Equal("/models"))
		Expect(entry["pullPolicy"]).To(Equal("IfNotPresent"))
		Expect(entry["imagePullSecret"]).To(Equal("harbor-secret"))
		Expect(entry["name"]).To(Equal("phi4"))
	})

	It("serializes a minimal --oci flag with optional fields omitted", func() {
		gs, cmd := inferenceCmdWithOciFlags()
		Expect(cmd.Flags().Lookup("oci")).NotTo(BeNil())
		Expect(cmd.ParseFlags([]string{"--oci", "reference=harbor.local/models/phi:image-volume,path=/models"})).To(Succeed())

		storage := inferenceStorageJSON(gs)
		oci := storage["oci"].([]interface{})
		Expect(oci).To(HaveLen(1))
		entry := oci[0].(map[string]interface{})
		Expect(entry["reference"]).To(Equal("harbor.local/models/phi:image-volume"))
		Expect(entry["path"]).To(Equal("/models"))
		Expect(entry).NotTo(HaveKey("pullPolicy"))
		Expect(entry).NotTo(HaveKey("imagePullSecret"))
		Expect(entry).NotTo(HaveKey("name"))
	})

	It("serializes multiple --oci flags", func() {
		gs, cmd := inferenceCmdWithOciFlags()
		Expect(cmd.Flags().Lookup("oci")).NotTo(BeNil())
		Expect(cmd.ParseFlags([]string{
			"--oci", "reference=harbor.local/models/a:image-volume,path=/models/a",
			"--oci", "reference=harbor.local/models/b:image-volume,path=/models/b",
		})).To(Succeed())

		oci := inferenceStorageJSON(gs)["oci"].([]interface{})
		Expect(oci).To(HaveLen(2))
	})

	DescribeTable("rejects invalid --oci values",
		func(flagValue string) {
			gs, cmd := inferenceCmdWithOciFlags()
			Expect(cmd.Flags().Lookup("oci")).NotTo(BeNil())
			Expect(cmd.ParseFlags([]string{"--oci", flagValue})).To(Succeed())
			_, err := gs.GenerateInferenceSpec(context.Background(), "cluster-id", nil)
			Expect(err).To(HaveOccurred())
		},
		Entry("missing reference", "path=/models"),
		Entry("missing path", "reference=harbor.local/models/phi:image-volume"),
		Entry("invalid pull-policy", "reference=harbor.local/models/phi:image-volume,path=/models,pull-policy=Sometimes"),
		Entry("unknown key", "reference=harbor.local/models/phi:image-volume,path=/models,foo=bar"),
	)
})
