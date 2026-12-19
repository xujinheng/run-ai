/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { describe, it, expect, beforeEach, vi } from "vitest";
import { inferenceDataSourceRestrictionsUtil } from "./inference-data-source-restrictions.util";
import type { IDrawerListItem } from "@/models/workload-creation-drawer-model";
import { AssetKind } from "@/swagger-models/assets-service-client";
import { useClusterStore } from "@/stores/cluster.store";

vi.mock("@/stores/cluster.store", () => ({
  useClusterStore: vi.fn(),
}));

describe("inference-data-source-restrictions.util OCI", () => {
  const clusterId = "test-cluster-id";
  const mockClusterStore = {
    isClusterVersionSufficient: vi.fn(),
  };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useClusterStore).mockReturnValue(mockClusterStore as unknown as ReturnType<typeof useClusterStore>);
    mockClusterStore.isClusterVersionSufficient.mockReturnValue(false);
  });

  describe("applyInferenceDataSourceRestrictions", () => {
    it("should allow OCI in data source context without a 2.19 cluster version check", () => {
      const items: IDrawerListItem[] = [
        {
          id: "1",
          name: "test-oci",
          kind: AssetKind.Oci,
          details: [],
        },
      ];

      const result = inferenceDataSourceRestrictionsUtil.applyInferenceDataSourceRestrictions(items, clusterId, false);

      expect(result[0].disabled).toBeUndefined();
      expect(result[0].disabledInfo).toBeUndefined();
      expect(mockClusterStore.isClusterVersionSufficient).not.toHaveBeenCalled();
    });

    it("should allow OCI in model store context without a 2.19 cluster version check", () => {
      const items: IDrawerListItem[] = [
        {
          id: "1",
          name: "test-oci",
          kind: AssetKind.Oci,
          details: [],
        },
      ];

      const result = inferenceDataSourceRestrictionsUtil.applyInferenceDataSourceRestrictions(items, clusterId, true);

      expect(result[0].disabled).toBeUndefined();
      expect(result[0].disabledInfo).toBeUndefined();
      expect(mockClusterStore.isClusterVersionSufficient).not.toHaveBeenCalled();
    });

    it("should still disable Git in model store context", () => {
      const items: IDrawerListItem[] = [
        {
          id: "1",
          name: "test-git",
          kind: AssetKind.Git,
          details: [],
        },
      ];

      const result = inferenceDataSourceRestrictionsUtil.applyInferenceDataSourceRestrictions(items, clusterId, true);

      expect(result[0].disabled).toBe(true);
      expect(result[0].disabledInfo).toBe(
        "This setup cannot be selected because the Inference model store does not support data sources of type Git",
      );
    });

    it("should still disable ConfigMap in model store context", () => {
      const items: IDrawerListItem[] = [
        {
          id: "1",
          name: "test-configmap",
          kind: AssetKind.ConfigMap,
          details: [],
        },
      ];

      const result = inferenceDataSourceRestrictionsUtil.applyInferenceDataSourceRestrictions(items, clusterId, true);

      expect(result[0].disabled).toBe(true);
      expect(result[0].disabledInfo).toBe(
        "This setup cannot be selected because the Inference model store does not support data sources of type ConfigMap",
      );
    });
  });
});
