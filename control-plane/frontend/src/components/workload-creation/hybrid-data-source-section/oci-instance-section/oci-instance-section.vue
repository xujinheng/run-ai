<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <section class="oci-instance-section">
    <div class="q-mb-md">
      <div class="q-py-md">Set the data origin</div>
      <runai-tooltip-wrapper
        :display-tooltip="allowOnlyContainerPath"
        tooltip-text="This was defined when the setup was created and can't be modified"
        anchor="bottom middle"
        self="bottom middle"
      >
        <policy-string-field
          :disable="allowOnlyContainerPath || disable"
          :tooltip="disableInfo"
          aid="oci-reference-input"
          :model-value="modelValue.reference ?? null"
          no-error-icon
          label="Image reference"
          stack-label
          placeholder="e.g., registry.example.com/models/model-name:v1-image-volume"
          input-class="placeholder-italic"
          :rules="[validationRules.validateValueEntered]"
          :policy-rules="policyRules?.reference"
          @update:model-value="updateReference"
        />
      </runai-tooltip-wrapper>
    </div>

    <div class="row q-mb-md justify-between">
      <runai-tooltip-wrapper
        :display-tooltip="allowOnlyContainerPath"
        tooltip-text="This was defined when the setup was created and can't be modified"
        anchor="bottom middle"
        self="bottom middle"
        class="col-6 q-mr-md"
      >
        <runai-select
          :disable="allowOnlyContainerPath || disable"
          aid="oci-pull-policy-select"
          :model-value="modelValue.pullPolicy ?? null"
          :options="pullPolicyOptions"
          map-options
          label="Image pull policy"
          emit-value
          stack-label
          :policy-rules="pullPolicySelectRules"
          @update:model-value="updatePullPolicy"
        />
      </runai-tooltip-wrapper>
      <runai-tooltip-wrapper
        :display-tooltip="allowOnlyContainerPath"
        tooltip-text="This was defined when the setup was created and can't be modified"
        anchor="bottom middle"
        self="bottom middle"
        class="col"
      >
        <runai-select
          :disable="allowOnlyContainerPath || disable"
          aid="oci-image-pull-secret-select"
          :model-value="modelValue.imagePullSecret || null"
          :options="secretOptions"
          map-options
          label="Secret"
          emit-value
          :rules="[isSecretSelected]"
          @update:model-value="updateImagePullSecret"
        />
      </runai-tooltip-wrapper>
    </div>

    <div>
      <div class="q-py-md">{{ containerPathTitle }}</div>
      <div class="row">
        <policy-string-field
          :disable="disable"
          :tooltip="disableInfo"
          class="col-6"
          aid="oci-container-path-input"
          :model-value="modelValue.path"
          no-error-icon
          label="Container path"
          stack-label
          placeholder="e.g., /models/model-name"
          input-class="placeholder-italic"
          :rules="[validationRules.validatePathNotEmpty, validationRules.validatePathFormat]"
          :policy-rules="policyRules?.path"
          @update:model-value="updatePath"
        />
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from "vue";
// Components
import { RunaiSelect } from "@/components/common/runai-select";
import { RunaiTooltipWrapper } from "@/components/common/runai-tooltip-wrapper";
import { PolicyStringField } from "@/components/common/policy-string-field";
// Models
import type { IUIOciInstance } from "@/models/workload.model";
import { IMAGE_PULL_POLICY_LABELS } from "@/models/environment.model";
import type { ISelectOption } from "@/models/global.model";
import { ImagePullPolicy } from "@/swagger-models/assets-service-client";
import type { OciRules } from "@/swagger-models/policy-service-client";
import type { IGenericSelectPolicyRules } from "@/models/policy.model";
// Utils
import { assetsUtil } from "@/utils/assets.util/assets.util";
// Constants
import { errorMessages } from "@/common/error-message.constant";
import { validationRules } from "@/common/validation-rules";

defineOptions({ name: "oci-instance-section" });

const props = withDefaults(
  defineProps<{
    modelValue: IUIOciInstance;
    secrets: string[];
    allowOnlyContainerPath?: boolean;
    policyRules?: OciRules | null;
    disable?: boolean;
    disableInfo?: string;
  }>(),
  {
    allowOnlyContainerPath: false,
    policyRules: null,
    disable: false,
    disableInfo: undefined,
  },
);

const emit = defineEmits<{
  "update:model-value": [value: IUIOciInstance];
}>();

const containerPathTitle = computed<string>(() => assetsUtil.containerPathTitle());

const pullPolicySelectRules = computed<IGenericSelectPolicyRules | undefined>(
  () => props.policyRules?.pullPolicy as IGenericSelectPolicyRules | undefined,
);

const pullPolicyOptions: ISelectOption[] = [
  {
    label: `${IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.IfNotPresent]} (recommended)`,
    value: ImagePullPolicy.IfNotPresent,
  },
  { label: IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.Always], value: ImagePullPolicy.Always },
  {
    label: `${IMAGE_PULL_POLICY_LABELS[ImagePullPolicy.Never]} (if the image is already present on the host, it will be used)`,
    value: ImagePullPolicy.Never,
  },
];

const secretOptions = computed<ISelectOption[]>(() => {
  const options: ISelectOption[] = props.secrets.map((secret) => ({ label: secret, value: secret }));
  options.unshift({ label: "None (for public images)", value: null });
  return options;
});

function updateReference(reference: string | null): void {
  emit("update:model-value", { ...props.modelValue, reference });
}

function updatePullPolicy(pullPolicy: ImagePullPolicy | null): void {
  emit("update:model-value", { ...props.modelValue, pullPolicy });
}

function updateImagePullSecret(imagePullSecret: string | null): void {
  emit("update:model-value", { ...props.modelValue, imagePullSecret });
}

function updatePath(path: string | null): void {
  emit("update:model-value", { ...props.modelValue, path });
}

function isSecretSelected(val: string): boolean | string {
  return isSecretValueValid(val) || errorMessages.SELECT_A_VALUE;
}

function isSecretValueValid(val: string | null | undefined): boolean {
  return val === null || !!val?.length;
}
</script>
