<script setup lang="ts">
// 轻提示中心（成功绿 / 失败红 / 警告黄）
import { useAppStore } from "../../stores/app";
import { CheckCircle2, XCircle, AlertTriangle, Info, X } from "lucide-vue-next";

const app = useAppStore();

const icons = { success: CheckCircle2, error: XCircle, warning: AlertTriangle, info: Info };
const colors: Record<string, string> = {
  success: "var(--success)",
  error: "var(--danger)",
  warning: "var(--warning)",
  info: "var(--accent)",
};
</script>

<template>
  <transition-group name="toast" tag="div" class="toast-center">
    <div
      v-for="t in app.toasts"
      :key="t.id"
      class="toast-item"
      :style="{ '--toast-color': colors[t.kind] }"
    >
      <component :is="icons[t.kind]" :size="16" class="toast-icon" />
      <div class="toast-body">
        <div class="toast-title">{{ t.title }}</div>
        <div class="toast-detail selectable" v-if="t.detail">{{ t.detail }}</div>
      </div>
      <button class="toast-close" @click="app.dismissToast(t.id)">
        <X :size="13" />
      </button>
    </div>
  </transition-group>
</template>

<style scoped>
.toast-center {
  position: fixed;
  top: 48px;
  right: 14px;
  z-index: 2000;
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 380px;
  max-width: calc(100vw - 28px);
  pointer-events: none;
}
.toast-item {
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  background: var(--surface-2);
  border: 1px solid var(--border-strong);
  border-left: 3px solid var(--toast-color);
  border-radius: 10px;
  padding: 10px 12px;
  box-shadow: var(--shadow);
}
.toast-icon { color: var(--toast-color); margin-top: 1px; flex-shrink: 0; }
.toast-body { flex: 1; min-width: 0; }
.toast-title { font-size: 12.5px; font-weight: 600; }
.toast-detail {
  font-size: 11.5px;
  color: var(--text-muted);
  margin-top: 3px;
  word-break: break-all;
  max-height: 90px;
  overflow: auto;
  user-select: text;
}
.toast-close {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  padding: 2px;
  border-radius: 4px;
  flex-shrink: 0;
}
.toast-close:hover { color: var(--text); background: var(--surface-3); }
.toast-enter-active, .toast-leave-active { transition: all 0.22s ease; }
.toast-enter-from { opacity: 0; transform: translateX(24px); }
.toast-leave-to { opacity: 0; transform: translateY(-8px); }
</style>
