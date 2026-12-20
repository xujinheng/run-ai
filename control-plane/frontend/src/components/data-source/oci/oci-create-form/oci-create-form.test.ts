/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { createTestingPinia } from "@pinia/testing";
import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { Notify, Quasar } from "quasar";
import { afterEach, describe, expect, it, vi } from "vitest";
import { errorMessages } from "@/common/error-message.constant";
import { RunaiRadioOptions } from "@/components/common/runai-radio-options";
import { RunaiSelect } from "@/components/common/runai-select";
import { RunaiScopeSection } from "@/components/common/runai-scope-section";
import { IMAGE_PULL_POLICY_LABELS } from "@/models/environment.model";
import { dataSourceService } from "@/services/control-plane/data-source.service/data-source.service";
import { AssetKind, ImagePullPolicy, Scope, type OciAssetSpec } from "@/swagger-models/assets-service-client";
import { assetsUtil } from "@/utils/assets.util/assets.util";
import { OciCreateForm } from ".";

vi.mock("@/components/common/runai-scope-section", () => ({
  RunaiScopeSection: { name: "RunaiScopeSection", template: "<div />", emits: ["changed-scope"] },
}));

enableAutoUnmount(afterEach);
afterEach(() => {
  vi.restoreAllMocks();
});

const meta = { name: "model", scope: Scope.Department, departmentId: "department-1", clusterId: "cluster-1" };
const spec: OciAssetSpec = {
  reference: "registry/model@digest",
  path: "/models",
  pullPolicy: ImagePullPolicy.IfNotPresent,
};

function mountForm(overrides: Partial<OciAssetSpec> = {}) {
  return mount(OciCreateForm, {
    props: {
      dataSourceModel: { meta, spec: { ...spec, ...overrides } },
      allowedScopes: {},
      isScopeSelectable: true,
    },
    global: {
      plugins: [[Quasar, { plugins: { Notify } }], createTestingPinia({ createSpy: vi.fn })],
      stubs: { "runai-name-section": true, "data-source-type-section": true },
    },
  });
}

describe("OCI data source creation", () => {
  it.each([{ reference: "  " }, { path: "" }])(
    "rejects invalid fields %o and shows form incomplete hint",
    async (fields) => {
      vi.spyOn(dataSourceService, "listDockerRegistriesByScope").mockResolvedValue([]);
      const wrapper = mountForm(fields);
      await flushPromises();
      await wrapper.get('[aid="submit-btn"]').trigger("click");
      await flushPromises();
      expect(wrapper.emitted("submit")).toBeUndefined();
      expect(wrapper.text()).toContain(errorMessages.FORM_INCOMPLETE);
    },
  );

  it("requires an available registry for private images and drops it for public images", async () => {
    const list = vi
      .spyOn(dataSourceService, "listDockerRegistriesByScope")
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
    await flushPromises();
    expect(list).toHaveBeenCalledWith({ departmentId: meta.departmentId });

    const submit = async () => {
      await wrapper.vm.$nextTick();
      await wrapper.get('[aid="submit-btn"]').trigger("click");
      await flushPromises();
    };

    wrapper.getComponent(RunaiRadioOptions).vm.$emit("update:model-value", true);
    await flushPromises();
    await submit();
    expect(wrapper.emitted("submit")).toBeUndefined();

    const credentialSelect = wrapper.findAllComponents(RunaiSelect)[0];
    credentialSelect.vm.$emit("update:model-value", "registry");
    await submit();
    expect(wrapper.emitted("submit")).toEqual([[{ meta, spec: { ...spec, credentialId: "registry" } }]]);

    wrapper.getComponent(RunaiScopeSection).vm.$emit("changed-scope", { ...meta, departmentId: "department-2" });
    await flushPromises();
    expect(list).toHaveBeenLastCalledWith({ departmentId: "department-2" });
    await submit();
    expect(wrapper.emitted("submit")).toHaveLength(1);

    wrapper.getComponent(RunaiRadioOptions).vm.$emit("update:model-value", false);
    await submit();
    expect(wrapper.emitted("submit")?.[1]).toEqual([
      { meta: expect.objectContaining({ departmentId: "department-2" }), spec: { ...spec, credentialId: "" } },
    ]);
  });

  it("shows empty credentials message, neutral placeholders, override container path title, and formatted pull policy options", async () => {
    vi.spyOn(dataSourceService, "listDockerRegistriesByScope").mockResolvedValue([]);
    const wrapper = mountForm();
    await flushPromises();
    wrapper.getComponent(RunaiRadioOptions).vm.$emit("update:model-value", true);
    await flushPromises();

    const selects = wrapper.findAllComponents(RunaiSelect);
    const credentialSelect = selects[0];
    const pullPolicySelect = selects[1];

    expect(credentialSelect.props("noOptionText")).toBe("No credentials found");
    expect(pullPolicySelect.props("label")).toBe("Image pull policy");
    expect(pullPolicySelect.props("options")).toEqual([
      {
        label: `${IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.IfNotPresent]} (recommended)`,
        value: ImagePullPolicy.IfNotPresent,
      },
      {
        label: IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.Always],
        value: ImagePullPolicy.Always,
      },
      {
        label: `${IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.Never]} (if the image is already present on the host, it will be used)`,
        value: ImagePullPolicy.Never,
      },
    ]);

    expect(wrapper.text()).toContain(assetsUtil.containerPathTitle(true));
    expect(wrapper.get('[aid="oci-path-input"]').attributes("placeholder")).toBe("e.g., /models/model-name");
    expect(wrapper.get('[aid="oci-reference-input"]').attributes("placeholder")).toBe(
      "e.g., registry.example.com/models/model-name:v1-image-volume",
    );
  });

  it("notifies with peer error message when loading credentials fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    vi.spyOn(dataSourceService, "listDockerRegistriesByScope")
      .mockResolvedValueOnce([])
      .mockRejectedValueOnce(new Error("network error"));

    const wrapper = mountForm();
    await flushPromises();
    const notifySpy = vi.fn();
    wrapper.vm.$q.notify = notifySpy;

    wrapper.getComponent(RunaiScopeSection).vm.$emit("changed-scope", { ...meta, departmentId: "department-2" });
    await flushPromises();

    expect(notifySpy).toHaveBeenCalledWith(expect.objectContaining({ message: "Failed to load credentials" }));
  });
});
