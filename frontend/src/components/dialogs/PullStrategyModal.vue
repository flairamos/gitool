<script setup lang="ts">
// 首次拉取策略选择（PRD 3.15）
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { GitMerge, GitPullRequestArrow } from "lucide-vue-next";
import { useAppStore } from "../../stores/app";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const ui = useUiStore();

function pick(v: "merge" | "rebase") {
  ui.settlePullStrategy(v);
  app.saveSettings({ pullStrategy: v, confirmStrategyAsked: true });
}
function cancel() {
  ui.settlePullStrategy(null);
}
</script>

<template>
  <n-modal :show="true" :mask-closable="false" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <GitPullRequestArrow :size="15" class="text-accent" />
        <b>{{ t("settings.pullStrategy") }}</b>
      </div>
      <p class="dlg-desc">{{ t("settings.pullStrategyAsk") }}</p>
      <div class="strategy-row">
        <button class="strategy-opt" @click="pick('merge')">
          <GitMerge :size="18" class="text-accent" />
          <b>{{ t("settings.pullMerge") }}</b>
        </button>
        <button class="strategy-opt" @click="pick('rebase')">
          <GitPullRequestArrow :size="18" class="text-success" />
          <b>{{ t("settings.pullRebase") }}</b>
        </button>
      </div>
      <div class="dlg-actions">
        <button class="btn ghost" @click="cancel">{{ t("common.cancel") }}</button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 480px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 22px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.dlg-desc { color: var(--text-muted); font-size: 12.5px; margin: 10px 0 16px; line-height: 1.6; }
.strategy-row { display: flex; gap: 10px; }
.strategy-opt {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  padding: 14px;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  cursor: pointer;
  color: var(--text);
  font-family: var(--sans);
  font-size: 12px;
  text-align: left;
  transition: all 0.15s;
}
.strategy-opt:hover { border-color: var(--accent); background: var(--accent-soft); }
.dlg-actions { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
