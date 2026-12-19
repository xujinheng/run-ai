<!--
  SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
  SPDX-License-Identifier: Apache-2.0
-->

<template>
  <section class="oci-new column items-center q-pt-md">
    <oci-create-form
      v-if="!appStore.isPageLoading && model"
      :data-source-model="model"
      :submitting="submitting"
      :is-scope-selectable="!route.query.scope"
      :allowed-scopes="allowedScopes"
      @submit="onSubmit"
      @cancel="onCancel"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useQuasar } from "quasar";
import { useRoute, useRouter } from "vue-router";
import OciCreateForm from "@/components/data-source/oci/oci-create-form.vue";
import type { IUIOciCreationRequest } from "@/models/data-source.model";
import type { IScopeModel } from "@/models/global.model";
import { HttpErrorResponse } from "@/models/http-response.model";
import { dataSourceService } from "@/services/control-plane/data-source.service/data-source.service";
import { orgTreeService } from "@/services/control-plane/rbac/org-tree.service/org-tree.service";
import { requestToLeave } from "@/services/infra/router.service/router.service";
import { useAppStore } from "@/stores/app.store";
import { useAuthStore } from "@/stores/auth.store";
import { useDataSourceStore } from "@/stores/data-source.store";
import { AssetKind, Scope, type OciCreationRequest } from "@/swagger-models/assets-service-client";
import { Action, ResourceType } from "@/swagger-models/authorization-client";
import { alertUtil } from "@/utils/alert.util";
import { assetsUtil } from "@/utils/assets.util/assets.util";

const route = useRoute();
const router = useRouter();
const $q = useQuasar();
const appStore = useAppStore();
const authStore = useAuthStore();
const dataSourceStore = useDataSourceStore();
const model = ref<IUIOciCreationRequest>();
const submitting = ref(false);
const allowedScopes = computed(
  () => dataSourceStore.dataSourcesActionPermissions[ResourceType.OciAssets]?.[Action.Create],
);

onMounted(async () => {
  try {
    const initial = dataSourceService.getEmptyOciModel();
    const copyId = route.query.fromCopyId?.toString();
    if (copyId) {
      const { meta, spec } = await dataSourceService.getOciById(copyId);
      initial.meta.name = meta.name;
      initial.meta.description = meta.description;
      if (
        meta.scope !== Scope.Tenant &&
        orgTreeService.isAllowedScope(meta, allowedScopes.value, authStore.orgUnitList)
      ) {
        const { scope, clusterId, departmentId, projectId } = meta;
        Object.assign(initial.meta, { scope, clusterId, departmentId, projectId });
      }
      initial.spec = spec;
    }
    if (route.query.scope) {
      initial.meta = assetsUtil.setAssetMetaFromQuery(
        initial.meta,
        route.query as unknown as IScopeModel,
        authStore.orgUnitList,
      );
    }
    model.value = initial;
  } catch (error) {
    console.error(error);
    $q.notify(alertUtil.getError("Failed to load OCI data source"));
    appStore.setFallback(true);
  } finally {
    appStore.setPageLoading(false);
  }
});

function goBack(createdEntityId?: string) {
  const paramId = (router.options.history.state.appData as Record<string, string>)?.paramId;
  return router.push({
    name: route.meta.backPageName as string,
    query: {
      workloadFormName: route.query.workloadFormName,
      ...(createdEntityId && { createdEntityId, kind: AssetKind.Oci }),
    },
    params: paramId ? { id: paramId } : undefined,
  });
}

async function onCancel() {
  if (await requestToLeave()) await goBack();
}

async function onSubmit(request: OciCreationRequest) {
  try {
    submitting.value = true;
    const saved = await dataSourceService.createOci(request);
    $q.notify(alertUtil.getSuccess(`Data source ${saved.meta.name} created`));
    await goBack(saved.meta.id);
  } catch (error) {
    console.error(error);
    $q.notify(
      alertUtil.getError(error instanceof HttpErrorResponse ? error.message : "Failed to create OCI data source"),
    );
  } finally {
    submitting.value = false;
  }
}
</script>
