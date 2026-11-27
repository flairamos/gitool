<script setup lang="ts">
// 工作台：三栏布局（工具栏 / 侧栏 / 内容选项卡 / 状态栏）PRD 4.1
import { ref, computed, onMounted, onBeforeUnmount, watch } from "vue";
import { useI18n } from "vue-i18n";
import { GitCompareArrows, History, Cloud, GitBranch, Archive } from "lucide-vue-next";
import ToolBar from "../components/workbench/ToolBar.vue";
import SideBar from "../components/workbench/SideBar.vue";
import StatusBar from "../components/layout/StatusBar.vue";
import ChangesTab from "../components/changes/ChangesTab.vue";
import HistoryTab from "../components/history/HistoryTab.vue";
import RemotesTab from "../components/remotes/RemotesTab.vue";
import NewBranchDialog from "../components/dialogs/NewBranchDialog.vue";
import RenameDialog from "../components/dialogs/RenameDialog.vue";
import TagDialog from "../components/dialogs/TagDialog.vue";
import RemoteDialog from "../components/remotes/RemoteDialog.vue";
import StashDialog from "../components/dialogs/StashDialog.vue";
import StashPanel from "../components/dialogs/StashPanel.vue";
import PullStrategyModal from "../components/dialogs/PullStrategyModal.vue";
import BranchQuickModal from "../components/dialogs/BranchQuickModal.vue";
import GitignoreEditorDialog from "../components/dialogs/GitignoreEditorDialog.vue";
import AuthPickerDialog from "../components/dialogs/AuthPickerDialog.vue";
import OutputDrawer from "../components/dialogs/OutputDrawer.vue";
import BlameOverlay from "../components/history/BlameOverlay.vue";
import { useUiStore, type WbTab } from "../stores/ui";
import { useRepoStore } from "../stores/repo";
import { useAppStore } from "../stores/app";

const { t } = useI18n();
const ui = useUiStore();
const repo = useRepoStore();
const app = useAppStore();

const tabs = computed(() => [
  { key: "changes", label: t("workbench.changes"), icon: GitCompareArrows, badge: repo.status.unstaged.length + repo.status.untracked.length },
  { key: "history", label: t("workbench.history"), icon: History, badge: 0 },
  { key: "remotes", label: t("workbench.remotesTab"), icon: Cloud, badge: 0 },
]);

// 引导事件（初始化后提示绑定远程）
function onGuide(e: Event) {
  const detail = (e as CustomEvent).detail;
  if (detail === "bind-remote") {
    if (repo.remotes.length === 0) {
      ui.tab = "remotes";
      ui.remoteDialog = { open: true, editName: "", url: "" };
    }
  }
}
onMounted(() => window.addEventListener("gitool:guide", onGuide));
onBeforeUnmount(() => window.removeEventListener("gitool:guide", onGuide));

// 打开仓库时若没有提交，切到变更页
watch(
  () => repo.noCommits,
  (v) => {
    if (v) ui.tab = "changes";
  },
  { immediate: true }
);
</script>

<template>
  <div class="wb">
    <ToolBar />
    <div class="wb-main">
      <SideBar />
      <div class="wb-content">
        <div class="wb-tabs">
          <button
            v-for="tb in tabs"
            :key="tb.key"
            class="tab-btn"
            :class="{ active: ui.tab === tb.key }"
            @click="ui.tab = tb.key as WbTab"
          >
            <component :is="tb.icon" :size="14" />
            {{ tb.label }}
            <span class="tab-badge" v-if="tb.badge > 0">{{ tb.badge }}</span>
          </button>
          <div class="flex-1"></div>
          <button class="mini-btn" @click="ui.stashDialog = true" :title="t('stash.create')">
            <Archive :size="13" /> {{ t("stash.create") }}
          </button>
        </div>
        <div class="wb-tab-body">
          <ChangesTab v-show="ui.tab === 'changes'" />
          <HistoryTab v-show="ui.tab === 'history'" />
          <RemotesTab v-show="ui.tab === 'remotes'" />
        </div>
      </div>
    </div>
    <StatusBar />

    <!-- 弹窗层 -->
    <NewBranchDialog v-if="ui.newBranchDialog.open" />
    <RenameDialog v-if="ui.renameDialog.open" />
    <TagDialog v-if="ui.tagDialog.open" />
    <RemoteDialog v-if="ui.remoteDialog.open" />
    <StashDialog v-if="ui.stashDialog" />
    <StashPanel v-if="ui.stashPanelOpen" />
    <PullStrategyModal v-if="ui.pullStrategyOpen" />
    <BranchQuickModal v-if="ui.branchQuickOpen" />
    <GitignoreEditorDialog v-if="ui.ignoreEditorOpen" />
    <AuthPickerDialog v-if="ui.authPicker.open" />
    <OutputDrawer v-if="ui.outputOpen" />
    <BlameOverlay v-if="ui.blame" />
  </div>
</template>

<style scoped>
.wb {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.wb-main {
  flex: 1;
  min-height: 0;
  display: flex;
}
.wb-content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.wb-tabs {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 4px 10px 0;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.tab-badge {
  font-size: 10px;
  background: var(--accent-soft);
  color: var(--accent);
  border-radius: 999px;
  padding: 0 6px;
  line-height: 15px;
  font-weight: 600;
}
.mini-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--text-muted);
  background: transparent;
  border: 1px solid var(--border-strong);
  border-radius: 6px;
  padding: 3px 9px;
  cursor: pointer;
  margin-bottom: 5px;
}
.mini-btn:hover { color: var(--text); background: var(--surface-2); }
.wb-tab-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
</style>
