/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { describe, it, expect } from "vitest";
import { workloadHybridUtil } from "./workload-hybrid.util";
import type { IUIStorageFields } from "@/models/workload.model";
import { ImagePullPolicy } from "@/swagger-models/assets-service-client";

describe("workload-hybrid.util OCI", () => {
  describe("_getCleanedStorageFieldsFromUI", () => {
    it("strips UI-only fields from OCI storage and keeps the API fields", () => {
      const storage = {
        oci: [
          {
            id: "oci-1",
            type: "oci",
            createdAt: 123,
            name: "phi4-oci",
            exclude: false,
            reference: "nvcr.io/nim/microsoft/phi-4:latest",
            path: "/models/phi4",
            pullPolicy: ImagePullPolicy.IfNotPresent,
            imagePullSecret: "ngc-secret",
          },
        ],
      } as IUIStorageFields;

      expect(workloadHybridUtil._getCleanedStorageFieldsFromUI(storage)).toEqual({
        oci: [
          {
            name: "phi4-oci",
            exclude: false,
            reference: "nvcr.io/nim/microsoft/phi-4:latest",
            path: "/models/phi4",
            pullPolicy: ImagePullPolicy.IfNotPresent,
            imagePullSecret: "ngc-secret",
          },
        ],
      });
    });

    it("returns undefined when OCI storage is an empty array", () => {
      const storage = {
        oci: [],
      } as IUIStorageFields;

      expect(workloadHybridUtil._getCleanedStorageFieldsFromUI(storage)).toBeUndefined();
    });
  });
});
