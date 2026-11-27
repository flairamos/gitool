<script setup lang="ts">
// 草稿侧滑面板：列表/应用/删除/清空（PRD 3.13）
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { X, Play, Trash2, Archive } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { relTime, fullTime } from "../../lib/format";
import { confirm } from "../../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

function stashLabel(s: { index: number; message: string }): string {
  return s.message || "stash@{" + s.index + "}";
}

async function apply(index: number, pop: boolean) {
  const [, err] = await tryCall(() => B.StashApply(index, pop));
  if (err) {
    const l = err.toLowerCase();
    if (l.includes("conflict")) app.toast("warning", t("stash.conflictWarn"), err, 9000);
    else app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("stash.applied"));
  if (pop) ui.stashPanelOpen = false;
  await repo.refreshAll();
}

async function drop(index: number) {
  const ok = await confirm({ title: t("stash.drop"), level: 1, confirmText: t("common.delete") });
  if (!ok) return;
  const [, err] = await tryCall(() => B.StashDrop(index));
  if (err) app.toast("error", t("common.error"), err);
  else await repo.refreshAll();
}

async function clearAll() {
  const n = repo.stashes.length;
  const ok = await confirm({
    title: t("stash.confirmClear"),
    body: t("stash.confirmClearBody", { n }),
    level: 2,
    confirmWord: t("stash.confirmClearWord"),
    confirmText: t("stash.clearAll"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.StashClear());
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("stash.confirmClear") + " ✓");
    await repo.refreshAll();
  }
}

function close() {
  ui.stashPanelOpen = false;
}
</script>

<template>
  <div class="stash-drawer-mask" @click.self="close">
    <div class="stash-drawer">
      <div class="sd-head">
        <Archive :size="15" class="text-accent" />
        <b>{{ t("stash.title") }}</b>
        <span class="badge neutral" v-if="repo.stashes.length">{{ repo.stashes.length }}</span>
        <div class="flex-1"></div>
        <button class="btn small danger" v-if="repo.stashes.length" @click="clearAll">
          <Trash2 :size="12" /> {{ t("stash.clearAll") }}
        </button>
        <button class="icon-x" @click="close"><X :size="15" /></button>
      </div>
      <div class="sd-body">
        <div v-if="repo.stashes.length === 0" class="empty-state flex-1">
          <Archive :size="30" class="icon" />
          <div>{{ t("stash.empty") }}</div>
        </div>
        <div v-for="s in repo.stashes" :key="s.index" class="stash-card">
          <div class="sc-head">
            <span class="sc-idx mono">#{{ s.index }}</span>
            <span class="sc-msg">{{ stashLabel(s) }}</span>
            <div class="flex-1"></div>
            <button class="btn small" @click="apply(s.index, false)">{{ t("stash.apply") }}</button>
            <button class="btn small primary" @click="apply(s.index, true)">{{ t("stash.pop") }}</button>
            <button class="icon-btn-d" :title="t('stash.drop')" @click="drop(s.index)">
              <Trash2 :size="13" />
            </button>
          </div>
          <div class="sc-meta">
            <span v-if="s.branch" class="badge accent">{{ t("stash.fromBranch", { branch: s.branch }) }}</span>
            <span class="text-faint" style="font-size: 11px" :title="fullTime(s.when)">{{ relTime(s.when) }}</span>
            <span class="text-faint" style="font-size: 11px">{{ t("history.filesChanged", { n: s.files }) }}</span>
            <span class="badge success" v-if="s.adds">+{{ s.adds }}</span>
            <span class="badge danger" v-if="s.dels">-{{ s.dels }}</span>
          </div>
          <div class="sc-files mono" v-if="s.filePaths.length > 0">
            <span v-for="p in s.filePaths.slice(0, 8)" :key="p" class="sc-file">{{ p }}</span>
            <span v-if="s.filePaths.length > 8" class="text-faint">+{{ s.filePaths.length - 8 }}…</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.stash-drawer-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 1300;
}
.stash-drawer {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  width: 480px;
  max-width: 90vw;
  background: var(--surface);
  border-left: 1px solid var(--border-strong);
  box-shadow: var(--shadow);
  display: flex;
  flex-direction: column;
  animation: slideIn 0.2s ease;
}
@keyframes slideIn {
  from { transform: translateX(30px); opacity: 0.5; }
  to { transform: none; opacity: 1; }
}
.sd-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 14px;
}
.icon-x, .icon-btn-d {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  display: inline-flex;
  padding: 4px;
  border-radius: 5px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.icon-btn-d:hover { color: var(--danger); background: var(--danger-soft); }
.sd-body { flex: 1; overflow-y: auto; padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.stash-card {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 10px 12px;
}
.sc-head { display: flex; align-items: center; gap: 8px; }
.sc-idx { color: var(--accent); font-size: 12px; font-weight: 700; }
.sc-msg { font-size: 12.5px; font-weight: 600; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.sc-meta { display: flex; align-items: center; gap: 8px; margin-top: 8px; flex-wrap: wrap; }
.sc-files { margin-top: 8px; display: flex; flex-wrap: wrap; gap: 4px; }
.sc-file {
  font-size: 10px;
  background: var(--bg-soft);
  border-radius: 4px;
  padding: 1px 6px;
  color: var(--text-faint);
}
</style>
