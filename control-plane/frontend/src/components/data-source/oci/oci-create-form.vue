<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <runai-form-wrapper ref="form" :form-state="model" :enter-callback="save">
    <runai-expansion-wrapper>
      <data-source-type-section data-source-kind="oci" />
      <runai-scope-section
        kind-of-asset="data source"
        :read-only="!isScopeSelectable"
        :scope-model="scopeModel"
        selected-cluster-id=""
        :allowed-scopes="allowedScopes"
        @changed-scope="updateScope"
      />
      <runai-name-section
        label="Data source"
        asset-kind="oci"
        v-model="model.meta.name"
        :scope-model="scopeModel"
        support-description
        :description="model.meta.description"
        @update-description="model.meta.description = $event"
      />
      <runai-expansion-item v-if="scopeModel.scope" label="Data mount" default-opened should-validate>
        <template #subheader>{{ model.spec.path || "None" }}</template>
        <runai-radio-options
          title="Registry access"
          horizontal
          v-model="access"
          :options="[
            { label: 'Public', value: 'public' },
            { label: 'Private', value: 'private' },
          ]"
        />
        <runai-select
          v-if="access === 'private'"
          aid="oci-credentials-select"
          label="Docker Registry credentials"
          :model-value="model.spec.credentialId ?? null"
          @update:model-value="model.spec.credentialId = $event"
          :options="credentials"
          :loading="loadingCredentials"
          :rules="[validateCredential]"
          emit-value
          map-options
        />
        <runai-input
          aid="oci-reference-input"
          label="Image reference"
          v-model="model.spec.reference"
          default-value=""
          stack-label
        />
        <q-field
          class="form-hint no-padding"
          :model-value="model.spec.reference"
          :rules="[validationRules.validateValueEntered, validateReferenceLength]"
        />
        <runai-input
          aid="oci-path-input"
          label="Container path"
          v-model="model.spec.path"
          default-value=""
          placeholder="/models"
          stack-label
        />
        <q-field
          class="form-hint no-padding"
          :model-value="model.spec.path"
          :rules="[validationRules.validatePathNotEmpty, validationRules.validatePathFormat]"
        />
        <runai-select
          aid="oci-pull-policy-select"
          label="Pull policy (optional)"
          :model-value="model.spec.pullPolicy ?? null"
          @update:model-value="model.spec.pullPolicy = $event"
          :options="pullPolicies"
          emit-value
          map-options
          clear-icon="ph-bold ph-x"
        />
      </runai-expansion-item>
    </runai-expansion-wrapper>
    <section class="row items-center q-mt-md">
      <span v-if="incomplete" class="text-negative">{{ errorMessages.FORM_INCOMPLETE }}</span>
      <div class="q-ml-auto">
        <runai-btn aid="cancel-btn" class="q-mr-md" flat color="primary" label="cancel" @click="emit('cancel')" />
        <runai-btn
          aid="submit-btn"
          color="primary"
          label="create data source"
          :loading="validating || submitting"
          @click="save"
        />
      </div>
    </section>
  </runai-form-wrapper>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useQuasar } from "quasar";
import { errorMessages } from "@/common/error-message.constant";
import { validationRules } from "@/common/validation-rules";
import { RunaiBtn } from "@/components/common/runai-btn";
import { RunaiExpansionItem } from "@/components/common/runai-expansion-item";
import { RunaiExpansionWrapper } from "@/components/common/runai-expansion-wrapper";
import { RunaiFormWrapper } from "@/components/common/runai-form-wrapper";
import { RunaiInput } from "@/components/common/runai-input";
import { RunaiNameSection } from "@/components/common/runai-name-section";
import { RunaiRadioOptions } from "@/components/common/runai-radio-options";
import { RunaiScopeSection } from "@/components/common/runai-scope-section";
import { RunaiSelect } from "@/components/common/runai-select";
import { DataSourceTypeSection } from "@/components/data-source/sections/data-source-type-section";
import type { IUIOciCreationRequest } from "@/models/data-source.model";
import type { IScopeModel, ISelectOption } from "@/models/global.model";
import { credentialService } from "@/services/control-plane/credential.service/credential.service";
import { ImagePullPolicy, type OciCreationRequest } from "@/swagger-models/assets-service-client";
import type { PermittedScopes } from "@/swagger-models/authorization-client";
import { alertUtil } from "@/utils/alert.util";
import { assetsUtil } from "@/utils/assets.util/assets.util";
import { deepCopy } from "@/utils/common.util";
import { dataSourceUtil } from "@/utils/data-source.util";
import { scopeUtil } from "@/utils/scope.util";

const props = defineProps<{
  dataSourceModel: IUIOciCreationRequest;
  submitting: boolean;
  isScopeSelectable: boolean;
  allowedScopes: PermittedScopes;
}>();
const emit = defineEmits<{ submit: [request: OciCreationRequest]; cancel: [] }>();
const $q = useQuasar();
const model = reactive<IUIOciCreationRequest>(deepCopy(props.dataSourceModel));
const form = ref<InstanceType<typeof RunaiFormWrapper>>();
const access = ref(model.spec.credentialId ? "private" : "public");
const credentials = ref<ISelectOption[]>([]);
const loadingCredentials = ref(false);
const validating = ref(false);
const incomplete = ref(false);
const pullPolicies = Object.values(ImagePullPolicy).map((value) => ({ label: value, value }));
const scopeModel = computed(() => {
  const { scope, clusterId, departmentId, projectId } = model.meta;
  return { scope, clusterId, departmentId, projectId };
});

function updateScope(scope: IScopeModel) {
  model.meta = scopeUtil.updateScope(model.meta, scope);
}

watch(
  [scopeModel, access],
  async ([scope, mode], _, onCleanup) => {
    let current = true;
    onCleanup(() => {
      current = false;
    });
    credentials.value = [];
    loadingCredentials.value = false;
    if (mode === "public") {
      delete model.spec.credentialId;
      return;
    }
    if (!scope.scope) return;
    try {
      loadingCredentials.value = true;
      const registries = await credentialService.listDockerRegistries(dataSourceUtil.getListScopeByMeta(model.meta));
      if (!current) return;
      credentials.value = registries.map(({ meta }) => ({ label: meta.name, value: meta.id }));
      if (!credentials.value.some(({ value }) => value === model.spec.credentialId)) {
        delete model.spec.credentialId;
      }
    } catch (error) {
      if (!current) return;
      console.error(error);
      $q.notify(alertUtil.getError("Failed to load Docker Registry credentials"));
    } finally {
      if (current) loadingCredentials.value = false;
    }
  },
  { immediate: true },
);

function validateCredential(id: string) {
  return credentials.value.some(({ value }) => value === id) || errorMessages.SELECT_CREDENTIAL;
}

function validateReferenceLength(value: string) {
  return value.length <= 1024 || "Image reference must be at most 1024 characters";
}

async function save() {
  if (validating.value || props.submitting) return;
  validating.value = true;
  try {
    const valid = await form.value?.validate();
    const meta = assetsUtil.prepareAssetMetaToCreationRequest({ ...model.meta });
    incomplete.value = !valid || !meta;
    if (valid && meta) emit("submit", { meta, spec: { ...model.spec } });
  } finally {
    validating.value = false;
  }
}
</script>
