/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { createTestingPinia } from "@pinia/testing";
import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { Quasar } from "quasar";
import { afterEach, describe, expect, it, vi } from "vitest";
import { RunaiRadioOptions } from "@/components/common/runai-radio-options";
import { RunaiSelect } from "@/components/common/runai-select";
import { RunaiScopeSection } from "@/components/common/runai-scope-section";
import { credentialService } from "@/services/control-plane/credential.service/credential.service";
import { AssetKind, ImagePullPolicy, Scope, type OciAssetSpec } from "@/swagger-models/assets-service-client";
import OciCreateForm from "./oci-create-form.vue";

vi.mock("@/components/common/runai-scope-section", () => ({
  RunaiScopeSection: { name: "RunaiScopeSection", template: "<div />", emits: ["changed-scope"] },
}));

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

const meta = { name: "model", scope: Scope.Department, departmentId: "department-1" };
const spec = { reference: "registry/model@digest", path: "/models", pullPolicy: ImagePullPolicy.IfNotPresent };

function mountForm(overrides: Partial<OciAssetSpec> = {}) {
  return mount(OciCreateForm, {
    props: {
      dataSourceModel: { meta, spec: { ...spec, ...overrides } },
      allowedScopes: {},
      isScopeSelectable: true,
      submitting: false,
    },
    global: {
      plugins: [Quasar, createTestingPinia({ createSpy: vi.fn })],
      stubs: { "runai-name-section": true, "data-source-type-section": true },
    },
  });
}

describe("OCI data source creation", () => {
  it.each([{ reference: "  " }, { reference: "a".repeat(1025) }, { path: "" }])(
    "rejects invalid fields %o",
    async (fields) => {
      const wrapper = mountForm(fields);
      await wrapper.get('[aid="submit-btn"]').trigger("click");
      await flushPromises();
      expect(wrapper.emitted("submit")).toBeUndefined();
    },
  );

  it("requires an available registry for private images and drops it for public images", async () => {
    const list = vi
      .spyOn(credentialService, "listDockerRegistries")
      .mockResolvedValueOnce([
        {
          meta: {
            ...meta,
            id: "registry",
            kind: AssetKind.DockerRegistry,
            createdAt: "",
            createdBy: "",
            updatedAt: "",
            updatedBy: "",
          },
          spec: { keyId: 1 },
        },
      ])
      .mockResolvedValue([]);
    const wrapper = mountForm();
    const submit = async () => {
      await wrapper.vm.$nextTick();
      await wrapper.get('[aid="submit-btn"]').trigger("click");
      await flushPromises();
    };
    wrapper.getComponent(RunaiRadioOptions).vm.$emit("update:model-value", "private");
    await flushPromises();
    expect(list).toHaveBeenCalledWith({ departmentId: meta.departmentId });
    await submit();
    expect(wrapper.emitted("submit")).toBeUndefined();
    wrapper.getComponent(RunaiSelect).vm.$emit("update:model-value", "registry");
    await submit();
    expect(wrapper.emitted("submit")).toEqual([[{ meta, spec: { ...spec, credentialId: "registry" } }]]);
    wrapper.getComponent(RunaiScopeSection).vm.$emit("changed-scope", { ...meta, departmentId: "department-2" });
    await flushPromises();
    await submit();
    expect(wrapper.emitted("submit")).toHaveLength(1);
    wrapper.getComponent(RunaiRadioOptions).vm.$emit("update:model-value", "public");
    await submit();
    expect(wrapper.emitted("submit")?.[1]).toEqual([
      { meta: expect.objectContaining({ departmentId: "department-2" }), spec },
    ]);
  });
});
