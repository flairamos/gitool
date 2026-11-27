<script setup lang="ts">
// 重命名对话框（分支 / 标签）
import { ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { Pencil } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { validBranchName } from "../../lib/format";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const newName = ref(ui.renameDialog.name);
const submitting = ref(false);
const valid = computed(() => validBranchName(newName.value.trim()));
const canSubmit = computed(() => valid.value && newName.value.trim() !== ui.renameDialog.name && !submitting.value);

async function submit() {
  if (!canSubmit.value) return;
  submitting.value = true;
  const [_, err] = ui.renameDialog.isTag
    ? await tryCall(() => Promise.reject("tag rename unsupported"))
    : await tryCall(() => B.RenameBranch(ui.renameDialog.name, newName.value.trim()));
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("branches.renamed"));
  ui.renameDialog = { open: false, name: "", isTag: false };
  await repo.refreshAll();
}

function close() {
  ui.renameDialog = { open: false, name: "", isTag: false };
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <Pencil :size="15" class="text-accent" />
        <b>{{ t("branches.rename") }}</b>
        <span class="mono text-faint" style="font-size: 12px">{{ ui.renameDialog.name }}</span>
      </div>
      <div class="dlg-body">
        <label class="dlg-label">{{ t("branches.branchName") }}</label>
        <input class="input mono" v-model="newName" spellcheck="false" autofocus @keydown.enter="submit" />
      </div>
      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="!canSubmit" @click="submit">{{ t("common.confirm") }}</button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 420px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 20px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.dlg-body { margin-top: 16px; display: flex; flex-direction: column; gap: 6px; }
.dlg-label { font-size: 12px; color: var(--text-muted); margin-top: 6px; }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
