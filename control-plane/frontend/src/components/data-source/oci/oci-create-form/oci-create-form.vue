<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <section class="oci-create-form column items-center q-pt-md">
    <runai-form-wrapper ref="elOciForm" class="oci-form" :form-state="ociModel" :enter-callback="save">
      <runai-expansion-wrapper>
        <data-source-type-section data-source-kind="oci" />

        <runai-scope-section
          kind-of-asset="data source"
          :read-only="!isScopeSelectable"
          :scope-model="scopeModel"
          @changed-scope="updateScope"
          :key="selectedCluster"
          :selected-cluster-id="selectedCluster"
          :allowed-scopes="allowedScopes"
        />

        <runai-name-section
          label="Data source"
          asset-kind="oci"
          v-model="ociModel.meta.name"
          :scope-model="scopeModel"
          support-description
          :description="ociModel.meta.description"
          @update-description="updateDescription"
        />

        <transition name="fade">
          <oci-data-mount-section
            v-if="isScopeSelected"
            v-model="ociModel.spec"
            :credentials="credentials"
            :loading-credentials="loadingCredentials"
          />
        </transition>
      </runai-expansion-wrapper>

      <section class="row items-center q-mt-md">
        <q-field class="col-4 form-hint no-padding" :model-value="displayFormHint" :rules="[isFormIncomplete]"></q-field>
        <div class="buttons q-ml-auto">
          <runai-btn aid="cancel-btn" class="q-mr-md" @click="onCancel" flat color="primary" label="cancel" />
          <runai-btn
            aid="submit-btn"
            color="primary"
            @click="save"
            :loading="validating || submitting"
            label="create data source"
          />
        </div>
      </section>
    </runai-form-wrapper>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref } from "vue";
import { useQuasar } from "quasar";

// cmps
import { RunaiFormWrapper } from "@/components/common/runai-form-wrapper";
import { RunaiExpansionWrapper } from "@/components/common/runai-expansion-wrapper";
import { OciDataMountSection } from "@/components/data-source/oci/oci-data-mount-section";
import { RunaiScopeSection } from "@/components/common/runai-scope-section";
import { RunaiNameSection } from "@/components/common/runai-name-section";
import { RunaiBtn } from "@/components/common/runai-btn";
import { DataSourceTypeSection } from "../../sections/data-source-type-section";

// models
import type { PermittedScopes } from "@/swagger-models/authorization-client";
import type { DockerRegistry } from "@/swagger-models/assets-service-client";
import type { IUIOciCreationRequest } from "@/models/data-source.model";
import type { IScopeCredentialsList } from "@/models/credential.model";
import type { IScopeModel } from "@/models/global.model";

// services & utils
import { deepCopy } from "@/utils/common.util";
import { scopeUtil } from "@/utils/scope.util";
import { dataSourceService } from "@/services/control-plane/data-source.service/data-source.service";
import { alertUtil } from "@/utils/alert.util";
import { dataSourceUtil } from "@/utils/data-source.util";
import { errorMessages } from "@/common/error-message.constant";

const props = withDefaults(
  defineProps<{
    submitting?: boolean;
    dataSourceModel: IUIOciCreationRequest;
    isScopeSelectable: boolean;
    allowedScopes: PermittedScopes;
  }>(),
  {
    submitting: false,
  },
);

const emit = defineEmits<{
  submit: [request: IUIOciCreationRequest];
  cancel: [];
}>();

const $q = useQuasar();
const elOciForm = ref<InstanceType<typeof RunaiFormWrapper> | null>(null);
const ociModel = ref<IUIOciCreationRequest>(deepCopy(props.dataSourceModel));
const displayFormHint = ref(false);
const credentials = ref<DockerRegistry[]>([]);
const loadingCredentials = ref(false);
const selectedCluster = ref("");
const validating = ref(false);

let timeOutId: ReturnType<typeof setTimeout> | null = null;
let credentialsRequestId = 0;

const scopeModel = computed<IScopeModel>(() => ({
  scope: ociModel.value.meta.scope,
  projectId: ociModel.value.meta.projectId,
  departmentId: ociModel.value.meta.departmentId,
  clusterId: ociModel.value.meta.clusterId,
}));

const isScopeSelected = computed<boolean>(() => !!scopeModel.value.scope);

void loadCredentials();

function updateDescription(description: string): void {
  ociModel.value.meta.description = description;
}

function updateScope(updatedScope: IScopeModel): void {
  ociModel.value.meta = scopeUtil.updateScope(ociModel.value.meta, updatedScope);
  void loadCredentials();
}

function onCancel(): void {
  emit("cancel");
}

async function save(): Promise<void> {
  if (validating.value || props.submitting) return;
  try {
    validating.value = true;
    displayFormHint.value = false;
    if (timeOutId) {
      clearTimeout(timeOutId);
      timeOutId = null;
    }
    await nextTick();
    const success = await validate();
    if (!success) {
      showHint();
      return;
    }
    emit("submit", ociModel.value);
  } catch (e: unknown) {
    console.error(e);
  } finally {
    validating.value = false;
  }
}

async function validate(): Promise<boolean> {
  return (await elOciForm.value?.validate()) ?? false;
}

async function loadCredentials(): Promise<void> {
  const requestId = ++credentialsRequestId;
  if (!scopeModel.value.scope) {
    credentials.value = [];
    loadingCredentials.value = false;
    return;
  }
  try {
    loadingCredentials.value = true;
    const listScope: IScopeCredentialsList = dataSourceUtil.getListScopeByMeta(ociModel.value.meta);
    const registries = await dataSourceService.listDockerRegistriesByScope(listScope);
    if (requestId !== credentialsRequestId) return;
    credentials.value = registries;
    const selectedCredentialId = ociModel.value.spec.credentialId;
    if (!!selectedCredentialId && !registries.map((credential) => credential.meta.id).includes(selectedCredentialId)) {
      ociModel.value.spec.credentialId = "";
    }
  } catch (err: unknown) {
    if (requestId !== credentialsRequestId) return;
    console.error(err);
    $q.notify(alertUtil.getError("Failed to load credentials"));
  } finally {
    if (requestId === credentialsRequestId) {
      loadingCredentials.value = false;
    }
  }
}

function showHint(): void {
  displayFormHint.value = true;
  if (timeOutId) clearTimeout(timeOutId);
  timeOutId = setTimeout(() => {
    displayFormHint.value = false;
    timeOutId = null;
  }, 15000);
}

function isFormIncomplete(val: boolean): boolean | string {
  return !val ? true : errorMessages.FORM_INCOMPLETE;
}

onUnmounted(() => {
  if (timeOutId) clearTimeout(timeOutId);
});
</script>

<style lang="scss" scoped></style>
