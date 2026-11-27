<script setup lang="ts">
// 命令执行记录面板（PRD 4.3 / 3.4 高级）：已脱敏的 git 命令审计
import { ref, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { X, TerminalSquare } from "lucide-vue-next";
import B, { tryCall, type CommandLogEntry } from "../../lib/api";
import { useUiStore } from "../../stores/ui";
import { useAppStore } from "../../stores/app";
import { copyText } from "../../lib/format";

const { t } = useI18n();
const ui = useUiStore();
const app = useAppStore();

const entries = ref<CommandLogEntry[]>([]);

async function load() {
  const [es] = await tryCall(() => B.GetCommandLog());
  entries.value = (es ?? []).slice().reverse();
}
onMounted(load);

function close() {
  ui.outputOpen = false;
}

async function copyEntry(e: CommandLogEntry) {
  const text = `$ ${e.cmd}\n${e.output}`;
  if (await copyText(text)) app.toast("success", t("common.copied"));
}
</script>

<template>
  <div class="output-mask" @click.self="close">
    <div class="output-drawer">
      <div class="od-head">
        <TerminalSquare :size="15" class="text-accent" />
        <b>{{ t("output.title") }}</b>
        <div class="flex-1"></div>
        <button class="btn small" @click="load">{{ t("common.refresh") }}</button>
        <button class="icon-x" @click="close"><X :size="15" /></button>
      </div>
      <div class="od-body">
        <div v-if="entries.length === 0" class="empty-state">{{ t("output.empty") }}</div>
        <div v-for="(e, i) in entries" :key="i" class="cmd-block" @dblclick="copyEntry(e)">
          <div class="cb-line1">
            <span class="cb-time">{{ new Date(e.when * 1000).toLocaleTimeString() }}</span>
            <span class="mono cb-cmd" :class="{ fail: !e.ok }">$ {{ e.cmd }}</span>
            <span class="badge" :class="e.ok ? 'success' : 'danger'">{{ e.ok ? "✓" : "✕" }}</span>
          </div>
          <div class="cb-output mono selectable" v-if="e.output">{{ e.output }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.output-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 1350;
}
.output-drawer {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  width: 560px;
  max-width: 92vw;
  background: var(--surface);
  border-left: 1px solid var(--border-strong);
  box-shadow: var(--shadow);
  display: flex;
  flex-direction: column;
  animation: slideIn 0.18s ease;
}
@keyframes slideIn {
  from { transform: translateX(24px); opacity: 0.6; }
  to { transform: none; opacity: 1; }
}
.od-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 13px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 14px;
}
.icon-x {
  border: none; background: transparent; color: var(--text-faint);
  cursor: pointer; display: inline-flex; padding: 4px; border-radius: 6px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.od-body { flex: 1; overflow-y: auto; padding: 10px; }
.cmd-block {
  padding: 8px 10px;
  border-radius: 8px;
  margin-bottom: 6px;
  background: var(--bg-soft);
  border: 1px solid var(--border);
  cursor: pointer;
}
.cmd-block:hover { border-color: var(--border-strong); }
.cb-line1 { display: flex; align-items: center; gap: 8px; }
.cb-time { font-size: 10.5px; color: var(--text-faint); flex-shrink: 0; }
.cb-cmd { flex: 1; min-width: 0; font-size: 11px; color: var(--text); word-break: break-all; }
.cb-cmd.fail { color: var(--danger); }
.cb-output {
  margin-top: 6px;
  font-size: 10.5px;
  color: var(--text-faint);
  max-height: 120px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
  border-top: 1px dashed var(--border);
  padding-top: 6px;
}
</style>
