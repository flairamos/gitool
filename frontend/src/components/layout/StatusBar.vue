<script setup lang="ts">
// 底部状态栏：作用域、git 版本、状态摘要（PRD 2.2）
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { GitBranch, Archive, AlertCircle, RefreshCw, ChevronUp } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const snap = computed(() => repo.status);
const refreshing = computed(() => repo.refreshing);

const summary = computed(() => {
  const s = snap.value;
  const parts: string[] = [];
  const total = s.unstaged.length + s.untracked.length + s.staged.length;
  if (s.conflicts.length > 0) parts.push(t("workbench.statusConflict", { n: s.conflicts.length }));
  if (total > 0) parts.push(t("workbench.statusChanged", { n: total }));
  if (s.stashCount > 0) parts.push(t("workbench.stashBadge", { n: s.stashCount }));
  return parts.join(" · ") || (s.noCommits ? t("workbench.noCommitsHint") : "✓");
});

async function unshallow() {
  const [, err] = await tryCall(() => B.Unshallow());
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("history.unshallow"));
    repo.refreshAll();
  }
}
</script>

<template>
  <div class="statusbar">
    <span class="sb-item scope">
      <GitBranch :size="11" />
      {{ t("workbench.scopeLocal") }}
    </span>
    <span class="sb-item mono text-faint">git {{ app.gitVersion.version || "?" }}</span>
    <span
      class="sb-item"
      :class="{ danger: snap.conflicts.length > 0 }"
    >
      <RefreshCw :size="11" :class="{ spin: refreshing }" />
      {{ summary }}
    </span>
    <span class="sb-item warning" v-if="snap.noCommits"> ⚠ {{ t("workbench.noCommitsHint") }}</span>
    <div class="flex-1"></div>
    <button class="sb-item as-btn" @click="ui.outputOpen = true" :title="t('output.title')">
      ⌨ {{ t("output.title") }}
    </button>
    <button class="sb-item as-btn" @click="app.settingsOpen = true" :title="t('settings.title')">
      {{ t("settings.title") }}
    </button>
  </div>
</template>

<style scoped>
.statusbar {
  height: var(--statusbar-h);
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 0 12px;
  background: var(--bg-soft);
  border-top: 1px solid var(--border);
  font-size: 11px;
  color: var(--text-muted);
  flex-shrink: 0;
}
.sb-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}
.sb-item.scope { color: var(--accent); }
.sb-item.danger { color: var(--danger); }
.sb-item.warning { color: var(--warning); }
.as-btn {
  border: none;
  background: none;
  cursor: pointer;
  font-family: var(--sans);
  color: var(--text-muted);
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
}
.as-btn:hover { background: var(--surface-2); color: var(--text); }
</style>
