/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package displayer_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/dsx-ai-factory/run-ai/control-plane/runai-cli/internal/controlplane/workload/describe/displayer"
)

var _ = Describe("StorageDisplayer", func() {
	It("emits an OCI row with dashes in trailing columns", func() {
		storage := &displayer.Storage{
			OCIs: []displayer.StorageVolume{
				{Name: "harbor.local/models/phi:image-volume", MountPath: "/models"},
			},
		}

		rows := displayer.NewStorageSection(storage).Displayer.Data()

		Expect(rows).To(HaveLen(1))
		Expect(rows[0]).To(Equal([]string{"OCI", "harbor.local/models/phi:image-volume", "/models", "-", "-", "-", "-", "-"}))
	})

	It("omits OCI rows when the OCI list is empty", func() {
		storage := &displayer.Storage{
			PVCs: []displayer.StorageVolume{
				{Name: "models", MountPath: "/models"},
			},
		}

		rows := displayer.NewStorageSection(storage).Displayer.Data()

		Expect(rows).To(HaveLen(1))
		Expect(rows[0][0]).To(Equal("PVC"))
		for _, row := range rows {
			Expect(row[0]).NotTo(Equal("OCI"))
		}
	})
})
