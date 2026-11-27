<script setup lang="ts">
// .gitignore 可视化规则管理（PRD 3.9）：规则增删改、模板插入、命中预览、冲突说明
import { ref, computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { X, Eye, FileWarning, Plus, Trash2 } from "lucide-vue-next";
import B, { tryCall, type FileChange } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const content = ref("");
const templates = ref<string[]>([]);
const templateContent = ref("");
const previewRule = ref("");
const previewHits = ref<string[]>([]);
const previewing = ref(false);
const saving = ref(false);
const trackedConflict = ref<FileChange | null>(null);

onInit();
async function onInit() {
  const [c] = await tryCall(() => B.ReadGitignore());
  content.value = c ?? "";
  templates.value = (await B.GetGitignoreTemplates()) ?? [];
}

// 规则命中预览（防抖）
let previewTimer: any = null;
watch(previewRule, (rule) => {
  clearTimeout(previewTimer);
  if (!rule.trim()) {
    previewHits.value = [];
    return;
  }
  previewTimer = setTimeout(async () => {
    previewing.value = true;
    const [hits] = await tryCall(() => B.PreviewIgnoreRule(rule.trim()));
    previewHits.value = hits ?? [];
    previewing.value = false;
    // 已跟踪冲突检测
    trackedConflict.value = null;
    for (const h of previewHits.value) {
      const clean = h.replace(/\/$/, "");
      const found =
        repo.status.staged.find((f) => f.path === clean) ||
        repo.status.unstaged.find((f) => f.path === clean);
      if (found) {
        trackedConflict.value = found;
        break;
      }
    }
  }, 350);
});

async function insertTemplate(name: string) {
  const tpl = await B.GetGitignoreTemplateContent(name);
  if (!tpl) return;
  content.value = content.value.replace(/\s*$/, "") + "\n\n" + tpl + "\n";
  templateContent.value = "";
}

async function removeRuleLine(idx: number) {
  const lines = content.value.split("\n");
  lines.splice(idx, 1);
  content.value = lines.join("\n");
}

async function save() {
  saving.value = true;
  const [, err] = await tryCall(() => B.WriteGitignore(content.value));
  saving.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("ignore.saved"));
  await repo.refreshAll();
}

async function untrackConflicted() {
  const f = trackedConflict.value;
  if (!f) return;
  const [, err] = await tryCall(() => B.UntrackFile(f.path));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", "✓");
    trackedConflict.value = null;
    await repo.refreshAll();
  }
}

function close() {
  ui.ignoreEditorOpen = false;
}

const ruleLines = computed(() =>
  content.value.split("\n").map((l, i) => ({ text: l, idx: i }))
  .filter((l) => l.text.trim() !== "" && !l.text.trim().startsWith("#"))
);
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <Eye :size="15" class="text-accent" />
        <b>{{ t("ignore.editorTitle") }}</b>
        <div class="flex-1"></div>
        <button class="icon-x" @click="close"><X :size="15" /></button>
      </div>

      <!-- 模板插入 -->
      <div class="tpl-row">
        <select class="input" v-model="templateContent" style="width: 200px">
          <option value="">{{ t("ignore.templateInsert") }}</option>
          <option v-for="tpl in templates" :key="tpl" :value="tpl">{{ tpl }}</option>
        </select>
        <button class="btn small" :disabled="!templateContent" @click="insertTemplate(templateContent)">
          <Plus :size="12" /> {{ t("common.add") }}
        </button>
      </div>

      <!-- 规则列表 + 编辑区 -->
      <div class="editor-grid">
        <div class="rules-pane">
          <div class="pane-label">{{ t("ignore.contentLabel") }}</div>
          <div class="rule-list">
            <div v-for="l in ruleLines" :key="l.idx" class="rule-row">
              <span class="mono rule-text ellipsis">{{ l.text }}</span>
              <button class="icon-btn-d" :title="t('common.delete')" @click="removeRuleLine(l.idx)">
                <Trash2 :size="12" />
              </button>
            </div>
            <div v-if="ruleLines.length === 0" class="empty-line">{{ t("common.empty") }}</div>
          </div>
        </div>
        <div class="raw-pane">
          <textarea class="input mono raw-editor" v-model="content" rows="16" spellcheck="false"></textarea>
        </div>
      </div>

      <!-- 命中预览 -->
      <div class="preview-section">
        <div class="pane-label">{{ t("ignore.rulePreview") }}</div>
        <input class="input mono" v-model="previewRule" :placeholder="t('ignore.rulePreviewPlaceholder')" spellcheck="false" />
        <div class="preview-body" v-if="previewRule.trim()">
          <div class="preview-stat">
            <template v-if="previewing">…</template>
            <template v-else-if="previewHits.length > 0">
              <span class="badge warning">{{ t("ignore.previewHits", { n: previewHits.length }) }}</span>
            </template>
            <template v-else>
              <span class="badge neutral">{{ t("ignore.previewNone") }}</span>
            </template>
          </div>
          <div class="preview-list mono">
            <div v-for="h in previewHits.slice(0, 100)" :key="h" class="preview-file">{{ h }}</div>
          </div>
          <!-- 已跟踪冲突说明（PRD 3.9） -->
          <div class="conflict-note" v-if="trackedConflict">
            <FileWarning :size="14" class="text-warning" />
            <span>
              <b class="mono">{{ trackedConflict.path }}</b> —
              {{ t("ignore.hintTracked") }}
            </span>
            <button class="btn small danger" @click="untrackConflicted">git rm --cached</button>
          </div>
        </div>
      </div>

      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="saving" @click="save">{{ t("common.save") }}</button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 760px;
  max-width: calc(100vw - 60px);
  max-height: 86vh;
  overflow-y: auto;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 18px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.icon-x {
  border: none; background: transparent; color: var(--text-faint);
  cursor: pointer; display: inline-flex; padding: 4px; border-radius: 6px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.tpl-row { display: flex; gap: 8px; margin-top: 14px; align-items: center; }
.editor-grid {
  display: grid;
  grid-template-columns: 1fr 1.2fr;
  gap: 12px;
  margin-top: 14px;
}
.pane-label { font-size: 11.5px; color: var(--text-muted); margin-bottom: 6px; }
.rule-list {
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 6px;
  max-height: 260px;
  overflow-y: auto;
}
.rule-row {
  display: flex; align-items: center; gap: 6px;
  padding: 3px 8px; border-radius: 6px; font-size: 11.5px;
  color: var(--text-muted);
}
.rule-row:hover { background: var(--surface-2); }
.rule-text { flex: 1; min-width: 0; }
.icon-btn-d {
  border: none; background: transparent; color: var(--text-faint);
  cursor: pointer; display: inline-flex; padding: 3px; border-radius: 4px;
  opacity: 0;
}
.rule-row:hover .icon-btn-d { opacity: 1; }
.icon-btn-d:hover { color: var(--danger); }
.empty-line { color: var(--text-faint); font-size: 11.5px; padding: 8px; }
.raw-editor { font-size: 11.5px; line-height: 1.6; height: 260px; resize: vertical; }
.preview-section { margin-top: 14px; }
.preview-body { margin-top: 8px; }
.preview-stat { margin-bottom: 6px; }
.preview-list {
  max-height: 140px; overflow-y: auto;
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 6px 10px;
  font-size: 11px;
  color: var(--text-muted);
}
.preview-file { padding: 1px 0; }
.conflict-note {
  margin-top: 10px;
  display: flex; align-items: center; gap: 8px;
  padding: 9px 12px;
  background: var(--warning-soft);
  border-radius: 8px;
  font-size: 11.5px;
  color: var(--text-muted);
  line-height: 1.5;
}
.conflict-note span { flex: 1; }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 16px; }
</style>
