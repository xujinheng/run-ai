/*
 * SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

import { describe, it, expect } from "vitest";
import { EHuggingFaceEnvVariableNames, ENimEnvVariableNames, HF_HOME_DEFAULT_PATH } from "@/models/inference.model";
import type { IUIStorageFields, IUISuperWorkloadCreationRequest } from "@/models/workload.model";
import { AssetKind, type EnvironmentVariableOfAsset } from "@/swagger-models/assets-service-client";
import { inferenceWorkloadUtil } from "@/utils/inference-workload.util/inference-workload.util";

const NIM_SERVED_MODEL_NAME = "NIM_SERVED_MODEL_NAME";
const HF_HUB_OFFLINE = "HF_HUB_OFFLINE";
const TRANSFORMERS_OFFLINE = "TRANSFORMERS_OFFLINE";
const OCI_MODEL_PATH = "/models/phi4";

function ociStorage(): IUIStorageFields {
  return {
    oci: [{ path: OCI_MODEL_PATH, reference: "nvcr.io/nim/microsoft/phi-4:latest" }],
  } as IUIStorageFields;
}

function envValue(
  environmentVariables: Array<EnvironmentVariableOfAsset> | undefined,
  name: string,
): string | undefined {
  return environmentVariables?.find((env) => env.name === name)?.value ?? undefined;
}

describe("inference-workload.util OCI", () => {
  describe("getInferenceSupportedDataSources", () => {
    it("should include AssetKind.Oci when modelStoreSupportOnly is false", () => {
      const result = inferenceWorkloadUtil.getInferenceSupportedDataSources({
        isVersion219OrHigher: true,
        modelStoreSupportOnly: false,
      });

      expect(result).toContain(AssetKind.Oci);
    });

    it("should include AssetKind.Oci when modelStoreSupportOnly is true", () => {
      const result = inferenceWorkloadUtil.getInferenceSupportedDataSources({
        isVersion219OrHigher: true,
        modelStoreSupportOnly: true,
      });

      expect(result).toContain(AssetKind.Oci);
    });
  });

  describe("adjustNimWorkloadProperties", () => {
    function makeNimModel(
      overrides: Partial<IUISuperWorkloadCreationRequest["spec"]> = {},
    ): IUISuperWorkloadCreationRequest {
      return {
        spec: {
          environmentVariables: [] as EnvironmentVariableOfAsset[],
          compute: { gpuDevicesRequest: 1 },
          ...overrides,
        },
      } as IUISuperWorkloadCreationRequest;
    }

    it("should map model-specific NIM OCI storage to NIM_MODEL_NAME and drop NIM_CACHE_PATH", () => {
      const model = makeNimModel({
        storage: ociStorage(),
        environmentVariables: [{ name: ENimEnvVariableNames.NimCachePath, value: "/home" }],
      });

      const result = inferenceWorkloadUtil.adjustNimWorkloadProperties({ ...model });

      expect(envValue(result.spec.environmentVariables, ENimEnvVariableNames.NimCachePath)).toBeUndefined();
      expect(envValue(result.spec.environmentVariables, ENimEnvVariableNames.NimModelName)).toBe(OCI_MODEL_PATH);
      expect(envValue(result.spec.environmentVariables, NIM_SERVED_MODEL_NAME)).toBeUndefined();
      expect(result.spec.compute?.largeShmRequest).toBe(true);
      expect(result.spec.storage?.emptyDirVolume).toBeUndefined();
    });

    it("should map multi-LLM NIM OCI storage to served model name and local model path", () => {
      const model = makeNimModel({
        storage: ociStorage(),
        environmentVariables: [
          { name: ENimEnvVariableNames.NimCachePath, value: "/home" },
          { name: ENimEnvVariableNames.NimModelName, value: "hf://microsoft/Phi-4-mini-instruct" },
        ],
      });

      const result = inferenceWorkloadUtil.adjustNimWorkloadProperties({ ...model });

      expect(envValue(result.spec.environmentVariables, ENimEnvVariableNames.NimCachePath)).toBeUndefined();
      expect(envValue(result.spec.environmentVariables, NIM_SERVED_MODEL_NAME)).toBe("microsoft/Phi-4-mini-instruct");
      expect(envValue(result.spec.environmentVariables, ENimEnvVariableNames.NimModelName)).toBe(OCI_MODEL_PATH);
      expect(result.spec.storage?.emptyDirVolume).toBeUndefined();
    });

    it("should keep an explicit NIM_SERVED_MODEL_NAME for multi-LLM NIM OCI storage", () => {
      const model = makeNimModel({
        storage: ociStorage(),
        environmentVariables: [
          { name: ENimEnvVariableNames.NimCachePath, value: "/home" },
          { name: ENimEnvVariableNames.NimModelName, value: "hf://microsoft/Phi-4-mini-instruct" },
          { name: NIM_SERVED_MODEL_NAME, value: "custom-phi4" },
        ],
      });

      const result = inferenceWorkloadUtil.adjustNimWorkloadProperties({ ...model });

      expect(envValue(result.spec.environmentVariables, NIM_SERVED_MODEL_NAME)).toBe("custom-phi4");
      expect(envValue(result.spec.environmentVariables, ENimEnvVariableNames.NimModelName)).toBe(OCI_MODEL_PATH);
    });

    it("should still set NIM_CACHE_PATH from pvc or hostPath storage", () => {
      const pvcResult = inferenceWorkloadUtil.adjustNimWorkloadProperties(
        makeNimModel({
          storage: { pvc: [{ path: "/mnt/pvc" }] },
        }),
      );
      const hostPathResult = inferenceWorkloadUtil.adjustNimWorkloadProperties(
        makeNimModel({
          storage: { hostPath: [{ path: "/mnt/host" }] },
        }),
      );

      expect(envValue(pvcResult.spec.environmentVariables, ENimEnvVariableNames.NimCachePath)).toBe("/mnt/pvc");
      expect(envValue(pvcResult.spec.environmentVariables, ENimEnvVariableNames.NimModelName)).toBeUndefined();
      expect(envValue(hostPathResult.spec.environmentVariables, ENimEnvVariableNames.NimCachePath)).toBe("/mnt/host");
      expect(envValue(hostPathResult.spec.environmentVariables, ENimEnvVariableNames.NimModelName)).toBeUndefined();
    });
  });

  describe("adjustHFWorkloadProperties", () => {
    const makeHfModel = (
      storage: IUIStorageFields | undefined,
      args?: string,
      envs: EnvironmentVariableOfAsset[] = [{ name: EHuggingFaceEnvVariableNames.HF_HOME, value: HF_HOME_DEFAULT_PATH }],
    ): IUISuperWorkloadCreationRequest => ({
      name: "test",
      projectId: "1",
      clusterId: "cluster-1",
      spec: {
        storage,
        args,
        environmentVariables: envs,
      },
    });

    it("should rewrite HF args to the OCI mount path and keep HF_HOME at the default path", () => {
      const model = makeHfModel(ociStorage(), "--model microsoft/Phi-4-mini-instruct --dtype auto");
      const result = inferenceWorkloadUtil.adjustHFWorkloadProperties(model);

      expect(result.spec.args).toContain(`--model ${OCI_MODEL_PATH}`);
      expect(result.spec.args).toContain("--served-model-name microsoft/Phi-4-mini-instruct");
      expect(result.spec.args).toContain("--dtype auto");
      expect(result.spec.args).not.toContain("--model microsoft/Phi-4-mini-instruct");
      expect(envValue(result.spec.environmentVariables, EHuggingFaceEnvVariableNames.HF_HOME)).toBe(
        HF_HOME_DEFAULT_PATH,
      );
      expect(envValue(result.spec.environmentVariables, HF_HUB_OFFLINE)).toBe("1");
      expect(envValue(result.spec.environmentVariables, TRANSFORMERS_OFFLINE)).toBe("1");
      expect(result.spec.storage?.emptyDirVolume).toBeUndefined();
    });

    it("should set --model from the OCI path when the form has no model ID", () => {
      const model = makeHfModel(ociStorage(), "");
      const result = inferenceWorkloadUtil.adjustHFWorkloadProperties(model);

      expect(result.spec.args).toContain(`--model ${OCI_MODEL_PATH}`);
      expect(result.spec.args ?? "").not.toContain("--served-model-name");
      expect(envValue(result.spec.environmentVariables, EHuggingFaceEnvVariableNames.HF_HOME)).toBe(
        HF_HOME_DEFAULT_PATH,
      );
      expect(envValue(result.spec.environmentVariables, HF_HUB_OFFLINE)).toBe("1");
      expect(envValue(result.spec.environmentVariables, TRANSFORMERS_OFFLINE)).toBe("1");
    });

    it("should still set HF_HOME from pvc or hostPath storage without injecting HF_HUB_OFFLINE", () => {
      const pvcResult = inferenceWorkloadUtil.adjustHFWorkloadProperties(
        makeHfModel({ pvc: [{ path: "/mnt/pvc", id: "pvc1", type: AssetKind.Pvc }] }),
      );
      const hostPathResult = inferenceWorkloadUtil.adjustHFWorkloadProperties(
        makeHfModel({ hostPath: [{ path: "/mnt/host", id: "host1", type: AssetKind.HostPath }] }),
      );

      expect(envValue(pvcResult.spec.environmentVariables, EHuggingFaceEnvVariableNames.HF_HOME)).toBe("/mnt/pvc");
      expect(envValue(pvcResult.spec.environmentVariables, HF_HUB_OFFLINE)).toBeUndefined();
      expect(envValue(hostPathResult.spec.environmentVariables, EHuggingFaceEnvVariableNames.HF_HOME)).toBe("/mnt/host");
      expect(envValue(hostPathResult.spec.environmentVariables, HF_HUB_OFFLINE)).toBeUndefined();
    });
  });
});
