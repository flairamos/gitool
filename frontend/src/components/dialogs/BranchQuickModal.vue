<script setup lang="ts">
// 分支快速切换面板（Ctrl+B，PRD 4.1）
import { ref, computed, onMounted, nextTick } from "vue";
import { useI18n } from "vue-i18n";
import { GitBranch, Search, Plus } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const q = ref("");
const inputEl = ref<HTMLInputElement | null>(null);
const selectedIdx = ref(0);

const items = computed(() => {
  const all = [
    ...repo.localBranches.map((b) => ({ name: b.name, current: b.current, remote: false, subject: b.subject })),
    ...repo.remoteBranches.map((rb) => ({ name: rb.name, current: false, remote: true, subject: rb.subject })),
  ];
  const query = q.value.toLowerCase();
  if (!query) return all;
  return all.filter((b) => b.name.toLowerCase().includes(query));
});

async function pick(name: string, remote: boolean) {
  if (remote) {
    const short = name.split("/").slice(1).join("/") || name;
    ui.branchQuickOpen = false;
    ui.openNewBranch(name, short);
    return;
  }
  const [, err] = await tryCall(() => B.SwitchBranch(name));
  ui.branchQuickOpen = false;
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("branches.switched", { name }));
    repo.refreshAll();
  }
}

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape") ui.branchQuickOpen = false;
  else if (e.key === "ArrowDown") {
    e.preventDefault();
    selectedIdx.value = Math.min(selectedIdx.value + 1, items.value.length - 1);
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    selectedIdx.value = Math.max(selectedIdx.value - 1, 0);
  } else if (e.key === "Enter") {
    const it = items.value[selectedIdx.value];
    if (it) pick(it.name, it.remote);
  }
}

onMounted(() => nextTick(() => inputEl.value?.focus()));
</script>

<template>
  <div class="bq-mask" @click.self="ui.branchQuickOpen = false" @keydown="onKey">
    <div class="bq-card">
      <div class="bq-search">
        <Search :size="14" class="text-faint" />
        <input ref="inputEl" class="bq-input" v-model="q" :placeholder="t('workbench.branchPanel')" spellcheck="false" />
      </div>
      <div class="bq-list">
        <div
          v-for="(b, i) in items"
          :key="b.name"
          class="bq-row"
          :class="{ selected: i === selectedIdx, current: b.current }"
          @mouseenter="selectedIdx = i"
          @click="pick(b.name, b.remote)"
        >
          <GitBranch :size="13" />
          <span class="mono ellipsis bq-name">{{ b.name }}</span>
          <span class="text-faint ellipsis bq-subject">{{ b.subject }}</span>
          <span class="badge accent" v-if="b.current">{{ t("workbench.currentBranch") }}</span>
        </div>
        <div v-if="items.length === 0" class="bq-empty">{{ t("history.noResult") }}</div>
      </div>
      <div class="bq-foot">
        <button class="link-btn" @click="ui.branchQuickOpen = false; ui.openNewBranch()">
          <Plus :size="12" /> {{ t("branches.newBranch") }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bq-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1700;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 12vh;
}
.bq-card {
  width: 560px;
  max-width: calc(100vw - 60px);
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  overflow: hidden;
  box-shadow: var(--shadow);
}
.bq-search {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.bq-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 13.5px;
}
.bq-list { max-height: 380px; overflow-y: auto; padding: 6px; }
.bq-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 12.5px;
  color: var(--text-muted);
}
.bq-row:hover, .bq-row.selected { background: var(--surface-2); }
.bq-row.selected { outline: 1px solid var(--accent); }
.bq-row.current { color: var(--accent); }
.bq-name { flex-shrink: 0; }
.bq-subject { flex: 1; min-width: 0; font-size: 11px; }
.bq-empty { padding: 30px; text-align: center; color: var(--text-faint); font-size: 12px; }
.bq-foot { padding: 10px 16px; border-top: 1px solid var(--border); }
</style>
