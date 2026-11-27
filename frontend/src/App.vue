<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount } from "vue";
import { NConfigProvider, NDialogProvider, darkTheme, zhCN, dateZhCN, enUS, dateEnUS } from "naive-ui";
import { useAppStore } from "./stores/app";
import { useRepoStore } from "./stores/repo";
import TitleBar from "./components/layout/TitleBar.vue";
import ToastCenter from "./components/layout/ToastCenter.vue";
import ConfirmDialog from "./components/dialogs/ConfirmDialog.vue";
import HomeView from "./views/HomeView.vue";
import WorkbenchView from "./views/WorkbenchView.vue";
import SettingsModal from "./components/dialogs/SettingsModal.vue";
import CommandPalette from "./components/dialogs/CommandPalette.vue";
import { EventsOn, EventsOff } from "./lib/api";

const app = useAppStore();
const repo = useRepoStore();

// Naive UI 主题
const naiveTheme = computed(() => (app.isDark ? darkTheme : null));
const naiveLocale = computed(() => (app.locale === "zh-CN" ? zhCN : enUS));
const naiveDateLocale = computed(() => (app.locale === "zh-CN" ? dateZhCN : dateEnUS));

const overrides = computed(() => ({
  common: app.isDark
    ? {
        primaryColor: "#6d7cf5",
        primaryColorHover: "#8290ff",
        primaryColorPressed: "#5865f2",
        primaryColorSuppl: "#6d7cf5",
        infoColor: "#38d3e8",
        successColor: "#3ecf9a",
        warningColor: "#f5a623",
        errorColor: "#f4696e",
        bodyColor: "#0d0f14",
        cardColor: "#14171f",
        modalColor: "#171b24",
        popoverColor: "#1f2431",
        inputColor: "#11141a",
        tableColor: "#14171f",
        borderColor: "#303748",
        borderRadius: "8px",
        fontSize: "13px",
      }
    : {
        primaryColor: "#5865f2",
        primaryColorHover: "#6e79ff",
        primaryColorPressed: "#4350e8",
        primaryColorSuppl: "#5865f2",
        borderRadius: "8px",
        fontSize: "13px",
      },
  Card: { borderRadius: "12px" },
  Modal: { borderRadius: "14px" },
}));

// 全局键盘快捷键（PRD 4.1 表12）
function onKeydown(e: KeyboardEvent) {
  const ctrl = e.ctrlKey || e.metaKey;
  if (ctrl && e.key.toLowerCase() === "k") {
    e.preventDefault();
    app.paletteOpen = !app.paletteOpen;
    return;
  }
  if (ctrl && e.key === "Enter") {
    e.preventDefault();
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: "commit" }));
    return;
  }
  if (ctrl && e.shiftKey && e.key.toLowerCase() === "p") {
    e.preventDefault();
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: "push" }));
    return;
  }
  if (ctrl && e.shiftKey && e.key.toLowerCase() === "f") {
    e.preventDefault();
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: "pull" }));
    return;
  }
  if (ctrl && e.key.toLowerCase() === "b") {
    e.preventDefault();
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: "branches" }));
    return;
  }
  if (e.key === "F5") {
    e.preventDefault();
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: "refresh" }));
  }
}

// 仓库文件变动事件（后端 watcher）
function onRepoChanged() {
  if (repo.open) repo.refreshAll();
}

// 后台任务进度统一分发：
// App.vue 是 Wails task:progress 的唯一消费者 —— 转 DOM 事件供各组件精确监听，
// 避免组件各自 EventsOn/EventsOff 造成的堆叠与误删（Wails EventsOff 按事件名全删）。
const doneTaskIds = new Set<string>();
function onTaskProgress(p: any) {
  if (!p?.taskId) return;
  // 同一任务完成只广播一次（防御监听器堆叠）
  if (p.done) {
    if (doneTaskIds.has(p.taskId)) return;
    doneTaskIds.add(p.taskId);
    if (doneTaskIds.size > 200) {
      for (const k of doneTaskIds) {
        doneTaskIds.delete(k);
        if (doneTaskIds.size <= 100) break;
      }
    }
  }
  window.dispatchEvent(new CustomEvent("gitool:task-progress", { detail: p }));
  if (!p.done) return;
  app.toast(
    p.failed ? "error" : "success",
    `${p.kind} ${p.failed ? "✕" : "✓"}`,
    p.failed ? p.error : p.text
  );
}

onMounted(async () => {
  await app.init();
  window.addEventListener("keydown", onKeydown);
  // 先注销再注册：防止 HMR / 重复挂载导致的监听器堆叠
  EventsOff("repo:changed");
  EventsOff("task:progress");
  EventsOn("repo:changed", onRepoChanged);
  EventsOn("task:progress", onTaskProgress);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKeydown);
  EventsOff("repo:changed");
  EventsOff("task:progress");
});
</script>

<template>
  <n-config-provider
    :theme="naiveTheme"
    :theme-overrides="overrides"
    :locale="naiveLocale"
    :date-locale="naiveDateLocale"
    style="height: 100%"
  >
    <n-dialog-provider>
      <div class="app-root">
        <TitleBar />
        <div class="app-body">
          <HomeView v-if="app.view === 'home'" />
          <WorkbenchView v-else />
        </div>
        <ToastCenter />
        <ConfirmDialog />
        <SettingsModal v-if="app.settingsOpen" />
        <CommandPalette v-if="app.paletteOpen" />
      </div>
    </n-dialog-provider>
  </n-config-provider>
</template>

<style scoped>
.app-root {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--bg);
}
.app-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
</style>
