/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import type { IUISuperWorkloadSpec } from "@/models/workload.model";
import { policyUtil } from "./policy.util";
import type { UnifiedPolicyInfoPerReplicaType } from "@/swagger-models/workloads-client";
import { describe, expect, it } from "vitest";

describe("cleanupFlatItemizeBeforeSubmission OCI", () => {
  it("should remove locked OCI storage items and keep unlocked ones", () => {
    const flatSpec = {
      storage: {
        oci: [{ name: "oci-locked" }, { name: "oci-kept" }],
      },
    } as unknown as IUISuperWorkloadSpec;

    const policy: Partial<UnifiedPolicyInfoPerReplicaType> = {
      rules: {
        storage: {
          oci: { instances: { locked: ["oci-locked"] } },
        },
      },
    };

    const result = policyUtil.cleanupFlatItemizeBeforeSubmission(flatSpec, policy as UnifiedPolicyInfoPerReplicaType);

    expect((result.storage as { oci?: Array<{ name?: string }> } | undefined)?.oci).toEqual([{ name: "oci-kept" }]);
  });
});
