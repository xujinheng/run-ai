/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { beforeEach, describe, expect, it, vi } from "vitest";
import { ScopeType } from "@/swagger-models/assets-service-client";
import { credentialService } from "@/services/control-plane/credential.service/credential.service";
import { assetsServiceApi } from "@/services/infra/client-apis/assets-service-api/assets-service-api";

vi.mock("@/services/infra/client-apis/assets-service-api/assets-service-api");

describe("credential service OCI", () => {
  beforeEach(() => {
    vi.resetAllMocks();
  });

  describe("credentialService.listDockerRegistries", () => {
    it("should forward departmentId to assetsServiceApi.credentialApi.listDockerRegistries", async () => {
      vi.mocked(assetsServiceApi.credentialApi.listDockerRegistries).mockResolvedValue({
        data: { entries: [] },
      } as never);

      await credentialService.listDockerRegistries({
        scope: ScopeType.Department,
        departmentId: "dept-1",
      });

      expect(assetsServiceApi.credentialApi.listDockerRegistries).toHaveBeenCalled();
      expect(vi.mocked(assetsServiceApi.credentialApi.listDockerRegistries).mock.calls[0][3]).toBe("dept-1");
    });
  });
});
