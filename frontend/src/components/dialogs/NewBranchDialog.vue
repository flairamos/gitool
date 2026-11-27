<script setup lang="ts">
// 新建分支对话框（PRD 3.7：名称校验/起点/立即切换/上游跟踪）
import { ref, computed, onMounted, onMounted as _om } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { GitBranch } from "lucide-vue-next";
import B, { tryCall, type BranchInfo } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { validBranchName } from "../../lib/format";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const name = ref("");
const startPoint = ref(ui.newBranchDialog.startPoint || "");
const checkout = ref(true);
const trackUpstream = ref(false);
const submitting = ref(false);
const nameTouched = ref(false);

const allRefs = computed(() => [
  { value: "", label: t("branches.startPointHead") },
  ...repo.localBranches.map((b) => ({ value: b.name, label: b.name })),
  ...repo.remoteBranches.map((rb) => ({ value: rb.name, label: rb.name })),
]);

const valid = computed(() => validBranchName(name.value.trim()));
const exists = computed(() =>
  repo.localBranches.some((b) => b.name === name.value.trim()) ||
  repo.tags.some((tag) => tag.name === name.value.trim())
);
const canSubmit = computed(() => valid.value && !exists.value && !submitting.value);

// 远程分支来源时默认建立跟踪
if (ui.newBranchDialog.remote) {
  trackUpstream.value = true;
  if (!startPoint.value) startPoint.value = ui.newBranchDialog.startPoint;
}

async function submit() {
  if (!canSubmit.value) return;
  submitting.value = true;
  const [_, err] = await tryCall(() =>
    B.CreateBranch(name.value.trim(), startPoint.value, checkout.value, trackUpstream.value ? startPoint.value : "")
  );
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("branches.created", { name: name.value.trim() }));
  ui.newBranchDialog = { open: false, startPoint: "", remote: "" };
  await repo.refreshAll();
}

function close() {
  ui.newBranchDialog = { open: false, startPoint: "", remote: "" };
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <GitBranch :size="15" class="text-accent" />
        <b>{{ t("branches.newBranch") }}</b>
      </div>
      <div class="dlg-body">
        <label class="dlg-label">{{ t("branches.branchName") }}</label>
        <input
          class="input mono"
          v-model="name"
          :placeholder="t('branches.branchNamePlaceholder')"
          spellcheck="false"
          autofocus
          @keydown.enter="submit"
        />
        <div class="dlg-err" v-if="nameTouched && name && !valid">{{ t("branches.invalidName") }}</div>
        <div class="dlg-err" v-else-if="nameTouched && exists">{{ t("branches.nameExists") }}</div>

        <label class="dlg-label">{{ t("branches.startPoint") }}</label>
        <select class="input mono" v-model="startPoint">
          <option v-for="r in allRefs" :key="r.value" :value="r.value">{{ r.label }}</option>
        </select>

        <label class="check-line" style="margin-top: 12px">
          <input type="checkbox" v-model="checkout" />
          <span>{{ t("branches.checkoutNow") }}</span>
        </label>
        <label class="check-line" v-if="startPoint && startPoint.includes('/')">
          <input type="checkbox" v-model="trackUpstream" />
          <span>{{ t("branches.trackUpstream") }} ({{ startPoint }})</span>
        </label>
      </div>
      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="!canSubmit" @click="submit">
          <GitBranch :size="13" /> {{ t("branches.newBranch") }}
        </button>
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
.dlg-err { font-size: 11px; color: var(--danger); }
.check-line { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-muted); cursor: pointer; }
.check-line input { accent-color: var(--accent); }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
