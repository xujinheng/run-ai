<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <section class="oci-new column items-center q-pt-md">
    <oci-create-form
      v-if="!isPageLoading && dataSourceModel"
      @submit="onSubmit"
      @cancel="onCancel"
      :submitting="submitting"
      :data-source-model="dataSourceModel"
      :is-scope-selectable="!route.query.scope"
      :allowed-scopes="allowedCreateScopes"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useQuasar } from "quasar";
import { useRoute, useRouter } from "vue-router";

// services
import { alertUtil } from "@/utils/alert.util";
import { orgTreeService } from "@/services/control-plane/rbac/org-tree.service/org-tree.service";
import { dataSourceService } from "@/services/control-plane/data-source.service/data-source.service";
import { deepCopy } from "@/utils/common.util";
import { requestToLeave } from "@/services/infra/router.service/router.service";
import { assetsUtil } from "@/utils/assets.util/assets.util";

// cmps
import { OciCreateForm } from "@/components/data-source/oci/oci-create-form";

// stores
import { useDataSourceStore } from "@/stores/data-source.store";
import { useAuthStore } from "@/stores/auth.store";
import { useAppStore } from "@/stores/app.store";

// models
import type { IUIOciCreationRequest } from "@/models/data-source.model";
import type { IScopeModel } from "@/models/global.model";
import { type OciAsset, type OciCreationRequest, AssetKind, Scope } from "@/swagger-models/assets-service-client";
import type { PermittedScopes } from "@/swagger-models/authorization-client";
import { Action, ResourceType } from "@/swagger-models/authorization-client";
import { HttpErrorResponse } from "@/models/http-response.model";

const route = useRoute();
const router = useRouter();
const $q = useQuasar();

const authStore = useAuthStore();
const dataSourceStore = useDataSourceStore();
const appStore = useAppStore();

const workloadFormName = route.query.workloadFormName ? route.query.workloadFormName : null;
const dataSourceModel = ref<IUIOciCreationRequest | null>(null);
const submitting = ref(false);

const isPageLoading = computed<boolean>(() => appStore.isPageLoading);
const allowedCreateScopes = computed<PermittedScopes>(
  () => dataSourceStore.dataSourcesActionPermissions[ResourceType.OciAssets]?.[Action.Create],
);

onMounted(async () => {
  await init();
});

async function init(): Promise<void> {
  try {
    dataSourceModel.value = dataSourceService.getEmptyOciModel();
    const fromCopyId = route.query.fromCopyId?.toString() || "";
    if (fromCopyId) await loadFromExistingDS(fromCopyId);
    if (route.query.scope) {
      dataSourceModel.value.meta = assetsUtil.setAssetMetaFromQuery(
        dataSourceModel.value.meta,
        route.query as unknown as IScopeModel,
        authStore.orgUnitList,
      );
    }
  } catch (err: unknown) {
    $q.notify(alertUtil.getError("Failed to load OCI by ID"));
    console.error(err);
    appStore.setFallback(true);
  } finally {
    appStore.setPageLoading(false);
  }
}

async function onCancel(): Promise<void> {
  const allowToLeave = await requestToLeave();
  const paramId = (router.options.history.state.appData as Record<string, string>)?.paramId;
  if (allowToLeave) {
    await router.push({
      name: route.meta.backPageName as string,
      query: { workloadFormName },
      params: paramId ? { id: paramId } : undefined,
    });
  }
}

async function onSubmit(uiOci: IUIOciCreationRequest): Promise<void> {
  try {
    submitting.value = true;
    const ociRequest: OciCreationRequest = readyDataForBackend(uiOci);
    const savedOci: OciAsset = await dataSourceService.createOci(ociRequest);
    $q.notify(alertUtil.getSuccess(`Data source ${savedOci.meta.name} created`));

    const paramId = (router.options.history.state.appData as Record<string, string>)?.paramId;
    router.push({
      name: route.meta.backPageName as string,
      query: { createdEntityId: savedOci.meta.id, kind: AssetKind.Oci, workloadFormName },
      params: paramId ? { id: paramId } : undefined,
    });
  } catch (error: unknown) {
    if (error instanceof HttpErrorResponse) {
      console.error(error.serialize());
      $q.notify(alertUtil.getError(error.message));
    } else {
      console.error(error);
      $q.notify(alertUtil.getError("Failed to create oci"));
    }
  } finally {
    dataSourceStore.clearSelectedOci();
    submitting.value = false;
  }
}

function readyDataForBackend(uiModel: IUIOciCreationRequest): OciCreationRequest {
  const { meta, spec } = uiModel;
  if (meta.scope !== Scope.Cluster) delete meta.clusterId;
  return {
    meta: meta as OciCreationRequest["meta"],
    spec: {
      ...spec,
      reference: spec.reference || null,
      path: spec.path || null,
      credentialId: spec.credentialId || null,
    },
  };
}

function getOciCreationRequestFromAsset(fromOciAsset: OciAsset): IUIOciCreationRequest {
  const { meta } = fromOciAsset;
  const isAllowedScope = orgTreeService.isAllowedScope(meta, allowedCreateScopes.value, authStore.orgUnitList);
  return {
    meta: {
      name: meta.name,
      description: meta.description,
      scope: isAllowedScope ? meta.scope : null,
      projectId: isAllowedScope ? meta.projectId : null,
      departmentId: isAllowedScope ? meta.departmentId : null,
      clusterId: isAllowedScope ? meta.clusterId : null,
    },
    spec: deepCopy(fromOciAsset.spec),
  };
}

async function loadFromExistingDS(fromCopyId: string): Promise<void> {
  const loadedDS: OciAsset = await dataSourceStore.loadOciById(fromCopyId);
  dataSourceModel.value = getOciCreationRequestFromAsset(loadedDS);

  if (dataSourceModel.value.meta.scope === Scope.Tenant) dataSourceModel.value.meta.scope = null;
}
</script>

<style lang="scss" scoped></style>
