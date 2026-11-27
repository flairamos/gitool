<script setup lang="ts">
// 保存草稿对话框（PRD 3.13）
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { Archive } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const message = ref("");
const includeUntracked = ref(true);
const submitting = ref(false);

async function submit() {
  if (submitting.value) return;
  submitting.value = true;
  const [_, err] = await tryCall(() => B.StashCreate(message.value.trim(), includeUntracked.value));
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("stash.created"));
  ui.stashDialog = false;
  await repo.refreshAll();
}

function close() {
  ui.stashDialog = false;
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <Archive :size="15" class="text-accent" />
        <b>{{ t("stash.create") }}</b>
      </div>
      <div class="dlg-body">
        <label class="dlg-label">{{ t("stash.message") }}</label>
        <input class="input" v-model="message" :placeholder="t('stash.messagePlaceholder')" autofocus @keydown.enter="submit" />
        <label class="check-line">
          <input type="checkbox" v-model="includeUntracked" />
          <span>{{ t("stash.includeUntracked") }}</span>
        </label>
      </div>
      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="submitting" @click="submit">
          <Archive :size="13" /> {{ t("stash.create") }}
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
.dlg-body { margin-top: 16px; display: flex; flex-direction: column; gap: 8px; }
.dlg-label { font-size: 12px; color: var(--text-muted); }
.check-line { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-muted); cursor: pointer; }
.check-line input { accent-color: var(--accent); }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
