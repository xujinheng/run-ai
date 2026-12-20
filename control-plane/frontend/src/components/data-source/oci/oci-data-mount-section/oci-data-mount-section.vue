<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <runai-expansion-item class="oci-data-mount" default-opened label="Data mount" should-validate>
    <template #subheader>
      <section class="summary row">
        Origin:
        <div class="ellipsis-l">&lrm;{{ referenceSummary }}</div>
        <span> > </span> Target:
        <div class="ellipsis-l">&lrm;{{ containerPathSummary }}</div>
      </section>
    </template>
    <section>
      <div class="q-mb-md">
        <div class="q-py-md">Set the data origin</div>
        <q-input
          aid="oci-reference-input"
          :model-value="modelValue.reference"
          no-error-icon
          label="Image reference"
          stack-label
          placeholder="e.g., registry.example.com/models/model-name:v1-image-volume"
          input-class="placeholder-italic"
          :rules="[validationRules.validateValueEntered]"
          @update:model-value="updateReference"
        />
      </div>

      <div class="q-mb-md">
        <div class="q-py-md">Set the registry access</div>
        <runai-radio-options
          class="q-mb-md"
          horizontal
          :model-value="isPrivate"
          :options="registryAccessOptions"
          @update:model-value="onSelectRegistryAccess"
        />
        <div v-if="isPrivate" class="credentials-section row q-mb-md">
          <runai-select
            aid="oci-credentials-select"
            class="col-8"
            :model-value="selectedCredentialId"
            @update:model-value="updateCredentialId"
            :loading="loadingCredentials"
            :options="credentialOptions"
            map-options
            label="Credentials"
            emit-value
            no-option-text="No credentials found"
            :rules="[isCredSelected]"
          />
        </div>
      </div>

      <div class="row q-mb-md">
        <runai-select
          aid="oci-pull-policy-select"
          class="col-8"
          :model-value="modelValue.pullPolicy ?? null"
          @update:model-value="updatePullPolicy"
          :options="pullPolicyOptions"
          map-options
          label="Image pull policy"
          emit-value
        />
      </div>

      <div>
        <div class="q-py-md">{{ containerPathTitle }}</div>
        <q-input
          aid="oci-path-input"
          :model-value="modelValue.path"
          no-error-icon
          label="Container path"
          stack-label
          placeholder="e.g., /models/model-name"
          input-class="placeholder-italic"
          :rules="[validationRules.validatePathNotEmpty, validationRules.validatePathFormat]"
          @update:model-value="updatePath"
        />
      </div>
    </section>
  </runai-expansion-item>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

// cmps
import { RunaiExpansionItem } from "@/components/common/runai-expansion-item";
import { RunaiRadioOptions } from "@/components/common/runai-radio-options";
import { RunaiSelect } from "@/components/common/runai-select";

// types & constants
import { errorMessages } from "@/common/error-message.constant";
import { validationRules } from "@/common/validation-rules";
import { IMAGE_PULL_POLICY_LABELS } from "@/models/environment.model";
import type { ISelectOption } from "@/models/global.model";
import { ImagePullPolicy, type DockerRegistry, type OciAssetSpec } from "@/swagger-models/assets-service-client";
import { assetsUtil } from "@/utils/assets.util/assets.util";

const props = defineProps<{
  modelValue: OciAssetSpec;
  credentials: DockerRegistry[];
  loadingCredentials: boolean;
}>();

const emit = defineEmits<{
  "update:model-value": [spec: OciAssetSpec];
}>();

const isPrivate = ref<boolean>(Boolean(props.modelValue.credentialId));

const registryAccessOptions: ISelectOption[] = [
  { label: "Public", value: false },
  { label: "Private", value: true },
];

const pullPolicyOptions: ISelectOption[] = [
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
];

const containerPathTitle = computed<string>(() => assetsUtil.containerPathTitle(true));
const referenceSummary = computed<string>(() => props.modelValue.reference || "None");
const containerPathSummary = computed<string>(() => props.modelValue.path || "None");
const selectedCredentialId = computed<string>(() => props.modelValue.credentialId || "");
const credentialOptions = computed<ISelectOption[]>(() =>
  props.credentials.map((cred: DockerRegistry) => ({
    label: cred.meta.name,
    value: cred.meta.id,
  })),
);

function updateReference(value: string | number | null): void {
  emit("update:model-value", {
    ...props.modelValue,
    reference: value === null ? "" : String(value),
  });
}

function updatePath(value: string | number | null): void {
  emit("update:model-value", {
    ...props.modelValue,
    path: value === null ? "" : String(value),
  });
}

function updateCredentialId(value: string | null): void {
  emit("update:model-value", {
    ...props.modelValue,
    credentialId: value || "",
  });
}

function updatePullPolicy(value: ImagePullPolicy | null): void {
  emit("update:model-value", {
    ...props.modelValue,
    pullPolicy: value,
  });
}

function onSelectRegistryAccess(value: boolean): void {
  isPrivate.value = value;
  emit("update:model-value", { ...props.modelValue, credentialId: "" });
}

function isCredSelected(val: string): boolean | string {
  return isCredValueValid(val) || errorMessages.SELECT_CREDENTIAL;
}

function isCredValueValid(val: string | null | undefined): boolean {
  return val === null || !!val?.length;
}
</script>

<style lang="scss" scoped>
.summary {
  white-space: pre;
}

.ellipsis-l {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100px;
  direction: rtl;
  text-align: left;
}
</style>
