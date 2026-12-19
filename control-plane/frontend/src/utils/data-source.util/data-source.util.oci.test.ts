/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { describe, expect, it } from "vitest";
import { AssetKind } from "@/swagger-models/assets-service-client";
import type { SupersetRulesAllOfStorage } from "@/swagger-models/policy-service-client";
import { dataSourceUtil } from "./data-source.util";

describe("data-source.util OCI", () => {
  describe("isDataSource", () => {
    it("should treat AssetKind.Oci as a data source", () => {
      expect(dataSourceUtil.isDataSource(AssetKind.Oci)).toBe(true);
    });
  });

  describe("isTDataSourceKinds", () => {
    it("should treat AssetKind.Oci as a TDataSourceKinds value", () => {
      expect(dataSourceUtil.isTDataSourceKinds(AssetKind.Oci)).toBe(true);
    });
  });

  describe("filterDataSourcesByPolicyRules", () => {
    it("should filter out AssetKind.Oci when rules.oci.instances.canAdd is false", () => {
      const inputSet = new Set([AssetKind.Pvc, AssetKind.Oci]);
      const rules: SupersetRulesAllOfStorage = {
        oci: { instances: { canAdd: false } },
        pvc: { instances: { canAdd: true } },
      };

      const result = dataSourceUtil.filterDataSourcesByPolicyRules(inputSet, rules);
      expect(result).toEqual(new Set([AssetKind.Pvc]));
    });

    it("should keep AssetKind.Oci when rules.oci.instances.canAdd is true", () => {
      const inputSet = new Set([AssetKind.Pvc, AssetKind.Oci]);
      const rules: SupersetRulesAllOfStorage = {
        oci: { instances: { canAdd: true } },
        pvc: { instances: { canAdd: true } },
      };

      const result = dataSourceUtil.filterDataSourcesByPolicyRules(inputSet, rules);
      expect(result).toEqual(new Set([AssetKind.Pvc, AssetKind.Oci]));
    });
  });
});
