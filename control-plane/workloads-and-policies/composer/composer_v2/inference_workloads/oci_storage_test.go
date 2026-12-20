/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package inference_workloads

import (
	"context"
	"fmt"
	"net/http"

	"github.com/dsx-ai-factory/run-ai/control-plane/workloads-and-policies/composer"
	"github.com/ghodss/yaml"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	workloadsApi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/convutils"
	"github.com/dsx-ai-factory/run-ai/runai-application-packages/testutils"
	corev1 "k8s.io/api/core/v1"
)

type ociComposerCase struct {
	composerCase
	mutate func(*workloadsApi.InferenceSpecSpec)
}

var _ = Describe("InferenceToKnativeComposer OCI image volumes", func() {
	DescribeTable("translates storage.oci into a Knative ImageVolume",
		func(tc ociComposerCase) {
			runOciCase(tc)
		},
		Entry("mounts a named OCI image volume read-only", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					container := &podSpec.Containers[0]

					Expect(podSpec.Volumes).To(ContainElement(corev1.Volume{
						Name: "oci-weights",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4:v1",
								PullPolicy: corev1.PullAlways,
							},
						},
					}))
					Expect(container.VolumeMounts).To(ContainElement(corev1.VolumeMount{
						Name:      "oci-weights",
						MountPath: "/models/phi-4",
						ReadOnly:  true,
					}))
					Expect(podSpec.ImagePullSecrets).To(ContainElement(corev1.LocalObjectReference{Name: "harbor-shared"}))

					Expect(podSpec.InitContainers).To(BeEmpty())
					Expect(podSpec.Containers).To(HaveLen(1))
					Expect(container.Args).To(BeEmpty())
					for _, volume := range podSpec.Volumes {
						Expect(volume.EmptyDir).To(BeNil())
					}
					for _, envVar := range container.Env {
						Expect(envVar.Name).NotTo(Equal("NIM_MODEL_NAME"))
						Expect(envVar.Name).NotTo(Equal("HF_HOME"))
					}
				},
			},
		}),
		Entry("defaults pullPolicy and names an unnamed OCI volume", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_defaults",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.Volumes).To(ContainElement(corev1.Volume{
						Name: "oci",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4:v1",
								PullPolicy: corev1.PullIfNotPresent,
							},
						},
					}))
					Expect(podSpec.Containers[0].VolumeMounts).To(ContainElement(corev1.VolumeMount{
						Name:      "oci",
						MountPath: "/models/phi-4",
						ReadOnly:  true,
					}))
					for _, secret := range podSpec.ImagePullSecrets {
						Expect(secret.Name).NotTo(BeEmpty())
					}
				},
			},
		}),
		Entry("defaults pullPolicy to Always for a :latest OCI reference", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_latest",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.Volumes).To(ContainElement(corev1.Volume{
						Name: "oci",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4:latest",
								PullPolicy: corev1.PullAlways,
							},
						},
					}))
				},
			},
		}),
		Entry("defaults pullPolicy to Always for an untagged OCI reference", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_untagged",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.Volumes).To(ContainElement(corev1.Volume{
						Name: "oci",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4",
								PullPolicy: corev1.PullAlways,
							},
						},
					}))
				},
			},
		}),
		Entry("defaults pullPolicy to IfNotPresent for a digest OCI reference", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_digest",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.Volumes).To(ContainElement(corev1.Volume{
						Name: "oci",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
								PullPolicy: corev1.PullIfNotPresent,
							},
						},
					}))
				},
			},
		}),
		Entry("deduplicates OCI imagePullSecrets with spec.imagePullSecrets", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_pull_secrets",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.ImagePullSecrets).To(ConsistOf(
						corev1.LocalObjectReference{Name: "harbor-shared"},
						corev1.LocalObjectReference{Name: "runtime-only"},
						corev1.LocalObjectReference{Name: "model-only"},
					))
					Expect(podSpec.Volumes).To(ContainElements(
						HaveField("Name", "oci-weights"),
						HaveField("Name", "oci-adapters"),
					))
					Expect(podSpec.Containers[0].VolumeMounts).To(ContainElements(
						corev1.VolumeMount{Name: "oci-weights", MountPath: "/models/phi-4", ReadOnly: true},
						corev1.VolumeMount{Name: "oci-adapters", MountPath: "/models/adapters", ReadOnly: true},
					))
				},
			},
		}),
		Entry("skips an excluded OCI volume even when required fields are missing", ociComposerCase{
			composerCase: composerCase{
				specFile: "storage_oci_exclude",
				assert: func(target *KnativeServiceTarget) {
					podSpec := &target.Service.Spec.Template.Spec.PodSpec
					Expect(podSpec.Volumes).To(ConsistOf(corev1.Volume{
						Name: "oci-weights",
						VolumeSource: corev1.VolumeSource{
							Image: &corev1.ImageVolumeSource{
								Reference:  "harbor.example.com/models/phi-4:v1",
								PullPolicy: corev1.PullIfNotPresent,
							},
						},
					}))
					Expect(podSpec.Containers[0].VolumeMounts).To(ConsistOf(corev1.VolumeMount{
						Name:      "oci-weights",
						MountPath: "/models/phi-4",
						ReadOnly:  true,
					}))
					Expect(podSpec.ImagePullSecrets).To(ConsistOf(corev1.LocalObjectReference{Name: "harbor-shared"}))
					Expect(podSpec.ImagePullSecrets).NotTo(ContainElement(corev1.LocalObjectReference{Name: "excluded-only"}))
				},
			},
		}),
		Entry("rejects a missing OCI reference", ociComposerCase{
			composerCase: composerCase{
				specFile:  "storage_oci_missing_reference",
				expectErr: "storage.oci.reference is mandatory",
			},
		}),
		Entry("rejects an empty OCI reference", ociComposerCase{
			composerCase: composerCase{
				specFile:  "storage_oci_empty_reference",
				expectErr: "storage.oci.reference is mandatory",
			},
		}),
		Entry("rejects a missing OCI path", ociComposerCase{
			composerCase: composerCase{
				specFile:  "storage_oci_missing_path",
				expectErr: "storage.oci.path is mandatory",
			},
		}),
		Entry("rejects an empty OCI path", ociComposerCase{
			composerCase: composerCase{
				specFile:  "storage_oci_empty_path",
				expectErr: "storage.oci.path is mandatory",
			},
		}),
		Entry("rejects an invalid OCI pullPolicy", ociComposerCase{
			composerCase: composerCase{
				specFile:  "storage_oci",
				expectErr: "invalid storage.oci.pullPolicy",
			},
			mutate: func(src *workloadsApi.InferenceSpecSpec) {
				storage := src.GetStorage()
				invalid := workloadsApi.ImagePullPolicy("InvalidPolicy")
				storage.Oci[0].SetPullPolicy(invalid)
				src.SetStorage(storage)
			},
		}),
	)
})

func runOciCase(tc ociComposerCase) {
	specYaml, err := testutils.LoadInputFile(tc.specFile, ".")
	Expect(err).To(BeNil(), fmt.Sprintf("load %s.yaml", tc.specFile))

	var src workloadsApi.InferenceSpecSpec
	Expect(yaml.Unmarshal(specYaml, &src)).To(Succeed())
	if tc.mutate != nil {
		tc.mutate(&src)
	}

	infComposer := NewInferenceToKnativeComposer(
		"my-llm",
		"team-a",
		"runai-team-a",
		"tester",
		tc.assetsMapping,
		composer.FieldsComposerOptions{
			UserCredentialsSupported:             true,
			NodeAffinitySupported:                true,
			PreemptibilitySupported:              true,
			EmptyDirAsVolumeSupported:            true,
			GpuMemoryLimitAnnotationsSupported:   true,
			GpuMemoryRequestAnnotationsSupported: true,
			WorkloadV2ServiceSpecLabelsSupported: true,
		},
	)
	target := NewMinimalKnativeServiceTarget()
	composerErr := infComposer.Compose(context.Background(), convutils.Ref(src), target)()

	if tc.expectErr != "" {
		Expect(composerErr).NotTo(BeNil(), "expected error: "+tc.expectErr)
		Expect(composerErr.Message).To(ContainSubstring(tc.expectErr))
		Expect(composerErr.Code).To(Equal(int32(http.StatusBadRequest)))
		return
	}

	Expect(composerErr).To(BeNil(), "unexpected composer error")
	if tc.assert != nil {
		tc.assert(target)
	}
}
