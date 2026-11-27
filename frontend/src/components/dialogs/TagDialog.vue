<script setup lang="ts">
// 创建标签对话框（PRD 3.12：附注/轻量、目标提交）
import { ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { Tag as TagIcon } from "lucide-vue-next";
import B, { tryCall, type Commit } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { validTagName } from "../../lib/format";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const name = ref("");
const target = ref(ui.tagDialog.ref);
const annotated = ref(true);
const message = ref("");
const submitting = ref(false);

const valid = computed(() => validTagName(name.value.trim()));
const exists = computed(() => repo.tags.some((tag) => tag.name === name.value.trim()));
const messageOk = computed(() => !annotated.value || message.value.trim().length > 0);
const canSubmit = computed(() => valid.value && !exists.value && messageOk.value && !submitting.value);

async function submit() {
  if (!canSubmit.value) return;
  submitting.value = true;
  const [_, err] = await tryCall(() =>
    B.CreateTag(name.value.trim(), target.value, message.value.trim(), annotated.value)
  );
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("tags.created", { name: name.value.trim() }));
  ui.tagDialog = { open: false, ref: "" };
  await repo.refreshAll();
}

function close() {
  ui.tagDialog = { open: false, ref: "" };
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <TagIcon :size="15" class="text-accent" />
        <b>{{ t("tags.create") }}</b>
      </div>
      <div class="dlg-body">
        <label class="dlg-label">{{ t("tags.tagName") }}</label>
        <input class="input mono" v-model="name" :placeholder="t('tags.tagNamePlaceholder')" spellcheck="false" autofocus @keydown.enter="submit" />
        <div class="dlg-err" v-if="name && !valid">✕</div>
        <div class="dlg-err" v-else-if="exists">{{ t("errors.tagExists") }}</div>

        <label class="dlg-label">{{ t("tags.target") }}</label>
        <select class="input mono" v-model="target">
          <option value="">{{ t("tags.targetDefault") }}</option>
          <option v-for="b in repo.localBranches" :key="b.name" :value="b.name">{{ b.name }}</option>
        </select>

        <label class="dlg-label">{{ t("tags.tagType") }}</label>
        <div class="type-row">
          <label class="type-opt" :class="{ active: annotated }">
            <input type="radio" :value="true" v-model="annotated" />
            <div>
              <b>{{ t("tags.annotated") }}</b>
            </div>
          </label>
          <label class="type-opt" :class="{ active: !annotated }">
            <input type="radio" :value="false" v-model="annotated" />
            <div>
              <b>{{ t("tags.lightweight") }}</b>
            </div>
          </label>
        </div>

        <template v-if="annotated">
          <label class="dlg-label">{{ t("tags.message") }} *</label>
          <textarea class="input" rows="3" v-model="message"></textarea>
        </template>
      </div>
      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="!canSubmit" @click="submit">
          <TagIcon :size="13" /> {{ t("tags.create") }}
        </button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 440px;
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
.type-row { display: flex; gap: 8px; }
.type-opt {
  flex: 1;
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  padding: 8px 10px;
  cursor: pointer;
  font-size: 11.5px;
  color: var(--text-muted);
  display: flex;
  gap: 8px;
  align-items: center;
}
.type-opt.active { border-color: var(--accent); color: var(--text); background: var(--accent-soft); }
.type-opt input { accent-color: var(--accent); }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
