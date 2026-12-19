/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package inference_test

import (
	"context"
	"encoding/json"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	internalApi "github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/api"
	cpworkloadmocks "github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/autogenerate/mocks/controlplane/workload"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/api"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/workload/describe"
	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/workload/describe/displayer"
	openapi "github.com/dsx-ai-factory/run-ai/control-plane/workloads/pkg/client/generated"
	"github.com/golang/mock/gomock"
)

var _ = Describe("Standard Inference OCI storage describe", func() {
	It("includes storage.oci reference and mount path in rendered storage output", func() {
		mockCtrl := gomock.NewController(GinkgoT())
		defer mockCtrl.Finish()
		mockWorkloadClient := cpworkloadmocks.NewMockWorkloadClient(mockCtrl)
		mockPodsClient := cpworkloadmocks.NewMockPodsClient(mockCtrl)
		mockEventClient := cpworkloadmocks.NewMockEventClient(mockCtrl)
		service := describe.NewService(mockWorkloadClient, cpworkloadmocks.NewMockWorkloadV2Getter(mockCtrl), mockPodsClient, mockEventClient)

		oci := openapi.NewOciInstance()
		oci.SetReference("harbor.local/models/phi:image-volume")
		oci.SetPath("/models")
		storage := openapi.NewInferenceSpecSpecAllOfStorage()
		storage.SetOci([]openapi.OciInstance{*oci})
		inference := &openapi.Inference{Name: "inf-oci", WorkloadId: "wl-oci", Spec: openapi.NewInferenceSpecSpec()}
		inference.Spec.SetStorage(*storage)

		mockWorkloadClient.EXPECT().GetWorkload(gomock.Any(), "wl-oci").Return(&openapi.WorkloadDetailed{
			Id: "wl-oci", Name: "inf-oci", Type: internalApi.Inference.String(), Phase: openapi.PHASE_RUNNING,
			ProjectName: "p301", CreatedAt: time.Now(),
		}, nil)
		mockWorkloadClient.EXPECT().GetInference(gomock.Any(), "wl-oci").Return(inference, nil)
		mockPodsClient.EXPECT().ListByLimit(gomock.Any(), gomock.Any(), int32(10)).Return([]openapi.Pod{}, nil)
		mockEventClient.EXPECT().ListByLimit(gomock.Any(), gomock.Any(), int32(20)).Return([]openapi.Event{}, nil)

		result, err := service.GetWorkload(context.Background(), &api.Workload{ID: "wl-oci"}, 10, 20)
		Expect(err).To(BeNil())
		Expect(result.Storage).NotTo(BeNil())

		raw, err := json.Marshal(result.Storage)
		Expect(err).To(Succeed())
		Expect(string(raw)).To(ContainSubstring("harbor.local/models/phi:image-volume"))
		Expect(string(raw)).To(ContainSubstring("/models"))

		rows := displayer.NewStorageSection(result.Storage).Displayer.Data()
		flat := ""
		for _, row := range rows {
			for _, cell := range row {
				flat += cell + " "
			}
		}
		Expect(flat).To(ContainSubstring("harbor.local/models/phi:image-volume"))
		Expect(flat).To(ContainSubstring("/models"))
	})
})
