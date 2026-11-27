<script setup lang="ts">
// Blame 视图覆盖层（PRD 3.11 逐行溯源）
import { ref, computed, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { X, Clock } from "lucide-vue-next";
import B, { tryCall, type BlameLine } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useUiStore } from "../../stores/ui";
import { relTime, fullTime } from "../../lib/format";

const { t } = useI18n();
const app = useAppStore();
const ui = useUiStore();

const lines = ref<BlameLine[]>([]);
const loading = ref(true);
const err = ref("");
const selectedHash = ref("");

async function load() {
  if (!ui.blame) return;
  loading.value = true;
  err.value = "";
  const [ls, e] = await tryCall(() => B.GetBlame(ui.blame!.ref, ui.blame!.path));
  loading.value = false;
  if (e) {
    err.value = e;
    lines.value = [];
    return;
  }
  lines.value = ls ?? [];
}

onMounted(load);

function close() {
  ui.blame = null;
}

function commitInfo(hash: string) {
  const l = lines.value.find((x) => x.hash === hash);
  return l;
}

// 颜色深浅：按提交时间新旧
function heat(l: BlameLine): string {
  const now = Date.now() / 1000;
  const age = (now - l.date) / 86400;
  if (age < 30) return "h0";
  if (age < 180) return "h1";
  if (age < 720) return "h2";
  return "h3";
}
</script>

<template>
  <div class="blame-overlay">
    <div class="blame-card">
      <div class="blame-head">
        <b>{{ t("history.blameTitle", { file: ui.blame?.path }) }}</b>
        <span class="text-faint" v-if="ui.blame?.ref">{{ t("history.blameOnRef", { ref: ui.blame.ref.slice(0, 8) }) }}</span>
        <div class="flex-1"></div>
        <button class="btn small" @click="close"><X :size="13" /> {{ t("common.close") }}</button>
      </div>
      <div v-if="loading" class="blame-body loading">{{ t("common.loading") }}</div>
      <div v-else-if="err" class="blame-body loading text-danger">{{ err }}</div>
      <div v-else class="blame-body mono selectable">
        <div
          v-for="l in lines"
          :key="l.lineNo"
          class="blame-row"
          :class="[heat(l), { active: selectedHash === l.hash }]"
          @click="selectedHash = l.hash"
          :title="`${l.short} ${l.author} ${fullTime(l.date)}`"
        >
          <span class="b-hash mono">{{ l.short }}</span>
          <span class="b-author ellipsis">{{ l.author }}</span>
          <span class="b-date">{{ relTime(l.date) }}</span>
          <span class="b-no">{{ l.lineNo }}</span>
          <span class="b-text">{{ l.lineText || " " }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.blame-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1400;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}
.blame-card {
  width: 1000px;
  max-width: calc(100vw - 80px);
  height: 84vh;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: var(--shadow);
}
.blame-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
}
.blame-body {
  flex: 1;
  overflow: auto;
  font-size: 11.5px;
  line-height: 20px;
}
.blame-body.loading { display: flex; align-items: center; justify-content: center; }
.blame-row {
  display: flex;
  gap: 0;
  min-width: max-content;
  cursor: pointer;
  border-left: 3px solid transparent;
}
.blame-row:hover { background: var(--surface-2); }
.blame-row.active { border-left-color: var(--accent); }
.h0 { background: rgba(109, 124, 245, 0.1); }
.h1 { background: rgba(109, 124, 245, 0.05); }
.h2 { background: rgba(139, 147, 165, 0.04); }
.h3 { background: transparent; }
.b-hash { width: 74px; color: var(--text-faint); padding: 0 6px; flex-shrink: 0; }
.b-author { width: 120px; color: var(--accent); padding: 0 6px; flex-shrink: 0; }
.b-date { width: 90px; color: var(--text-faint); padding: 0 6px; flex-shrink: 0; font-family: var(--sans); }
.b-no { width: 44px; text-align: right; color: var(--text-faint); padding: 0 8px; flex-shrink: 0; user-select: none; }
.b-text { white-space: pre; padding-right: 16px; }
</style>
