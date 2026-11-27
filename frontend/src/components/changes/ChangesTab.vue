<script setup lang="ts">
// 变更选项卡：文件列表（三区模型）+ Diff 视图 + 提交区（PRD 3.8 / 3.9 / 3.10）
import { ref, computed, watch, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import {
  Plus, Minus, X, FileCode, FilePlus, FileMinus, FileQuestion,
  Shuffle, AlertOctagon, FolderTree, ChevronRight, ChevronDown, Eye,
} from "lucide-vue-next";
import B, { tryCall, type FileChange, type DiffResult } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore, type ChangeView } from "../../stores/ui";
import { baseName, dirOf } from "../../lib/format";
import { confirm } from "../../lib/confirm";
import DiffViewer from "./DiffViewer.vue";
import CommitBox from "./CommitBox.vue";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

// ---------------------------------------------------------------- 视图模式
const views = computed(() => [
  { key: "worktree", label: t("changes.viewWorktree") },
  { key: "staged", label: t("changes.viewStaged") },
  { key: "head", label: t("changes.viewHead") },
]);

// ---------------------------------------------------------------- 文件列表
const expandedDirs = ref(new Set<string>());

const listData = computed(() => {
  const s = repo.status;
  if (ui.changeView === "worktree") {
    return {
      groups: [
        { key: "conflicts", label: t("changes.conflictGroup"), files: s.conflicts, danger: true },
        { key: "unstaged", label: t("changes.unstagedGroup"), files: s.unstaged, danger: false },
        { key: "untracked", label: t("changes.untrackedGroup"), files: s.untracked, danger: false },
      ],
      source: "worktree" as const,
    };
  }
  if (ui.changeView === "staged") {
    return {
      groups: [{ key: "staged", label: t("changes.stagedGroup"), files: s.staged, danger: false }],
      source: "staged" as const,
    };
  }
  return {
    groups: [{ key: "head", label: t("changes.viewHead"), files: s.staged.concat(s.unstaged), danger: false }],
    source: "head" as const,
  };
});

const hasAnyFiles = computed(() => listData.value.groups.some((g) => g.files.length > 0));

// 树形分组（目录折叠）
interface FileNode {
  path: string;
  name: string;
  dir: string;
  file: FileChange;
}
const tree = computed(() => {
  const nodes: FileNode[] = [];
  for (const g of listData.value.groups) {
    for (const f of g.files) {
      nodes.push({ path: f.path, name: baseName(f.path), dir: dirOf(f.path), file: f });
    }
  }
  return nodes;
});

function dirKey(dir: string) {
  return dir;
}
function isDirExpanded(dir: string) {
  return expandedDirs.value.has(dir) || dir === "";
}
function toggleDir(dir: string) {
  const s = new Set(expandedDirs.value);
  if (s.has(dir)) s.delete(dir);
  else s.add(dir);
  expandedDirs.value = s;
}

// ---------------------------------------------------------------- Diff 加载
const diff = ref<DiffResult | null>(null);
const diffLoading = ref(false);
const diffErr = ref("");

const selectedPath = computed(() => {
  // 若当前视图下文件存在则用之，否则自动选第一个
  if (ui.selectedFile && findInGroups(ui.selectedFile)) return ui.selectedFile;
  const all = listData.value.groups.flatMap((g) => g.files);
  return all.length > 0 ? all[0].path : "";
});

function findInGroups(p: string): boolean {
  return listData.value.groups.some((g) => g.files.some((f) => f.path === p));
}

watch(
  [selectedPath, () => ui.changeView, () => repo.overview?.status],
  async () => {
    if (!selectedPath.value || ui.changeView === "head") {
      if (ui.changeView === "head") await loadHeadDiff();
      else {
        diff.value = null;
      }
      return;
    }
    await loadFileDiff(selectedPath.value);
  },
  { immediate: true }
);

async function loadFileDiff(path: string) {
  diffLoading.value = true;
  diffErr.value = "";
  const mode = ui.changeView === "staged" ? "staged" : "worktree";
  const [res, err] = await tryCall(() => B.GetDiff(mode, path, "", ""));
  diffLoading.value = false;
  if (err) {
    diffErr.value = err;
    diff.value = null;
    return;
  }
  diff.value = res;
}

async function loadHeadDiff() {
  diffLoading.value = true;
  diffErr.value = "";
  const [res, err] = await tryCall(() => B.GetDiff("head", "", "", ""));
  diffLoading.value = false;
  if (err) {
    diffErr.value = err;
    diff.value = null;
    return;
  }
  diff.value = res;
}

// ---------------------------------------------------------------- 文件操作
const fileMenu = ref<{ show: boolean; x: number; y: number; file: FileChange }>({
  show: false, x: 0, y: 0, file: { path: "", code: "", untracked: false },
});

async function stageFile(f: FileChange) {
  const [, err] = await tryCall(() => B.StagePaths([f.path]));
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}
async function stageAll() {
  const [, err] = await tryCall(() => B.StageAll());
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}
async function unstageFile(f: FileChange) {
  const [, err] = await tryCall(() => B.UnstagePaths([f.path]));
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}
async function unstageAll() {
  const [, err] = await tryCall(() => B.UnstageAll());
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}
async function discardFile(f: FileChange) {
  const total = repo.status.unstaged.length + repo.status.untracked.length;
  const ok = await confirm({
    title: t("changes.confirmDiscardTitle"),
    body: t("changes.confirmDiscardBody", { n: total }) + "\n" + t("changes.untrackedWillDelete"),
    level: 2,
    confirmWord: t("changes.confirmDiscardWord"),
    confirmText: t("changes.discard"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.DiscardPaths([f.path]));
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}
async function discardAll() {
  const total = repo.status.unstaged.length + repo.status.untracked.length;
  if (total === 0) return;
  const ok = await confirm({
    title: t("changes.confirmDiscardTitle"),
    body: t("changes.confirmDiscardBody", { n: total }) + "\n" + t("changes.discardIrreversible"),
    level: 2,
    confirmWord: t("changes.confirmDiscardWord"),
    confirmText: t("changes.discard"),
  });
  if (!ok) return;
  const paths = repo.status.unstaged.map((f) => f.path).concat(repo.status.untracked.map((f) => f.path));
  const [, err] = await tryCall(() => B.DiscardPaths(paths));
  if (err) app.toast("error", t("common.error"), err);
  await repo.refreshAll();
}

// 忽略（联动 3.9）
async function ignoreFile(f: FileChange) {
  await tryCall(() => B.AppendGitignore([f.path]));
  await repo.refreshAll();
}
async function ignoreExt(f: FileChange) {
  const ext = f.path.split(".").pop();
  if (!ext) return;
  await tryCall(() => B.AppendGitignore(["*." + ext]));
  await repo.refreshAll();
}
async function ignoreDir(f: FileChange) {
  const dir = dirOf(f.path);
  if (!dir) return;
  await tryCall(() => B.AppendGitignore([dir + "/"]));
  await repo.refreshAll();
}

async function openInEditor(f: FileChange) {
  // 通过系统默认程序打开
  const [, err] = await tryCall(() => B.OpenInExplorer(repo.path + "\\" + f.path.replace(/\//g, "\\")));
  void err;
}

// 文件状态图标
function statusIcon(f: FileChange) {
  if (f.code === "??") return FileQuestion;
  switch (f.code[0]) {
    case "A": return FilePlus;
    case "D": return FileMinus;
    case "R": case "C": return Shuffle;
    case "U": return AlertOctagon;
    default: return FileCode;
  }
}
function statusColor(code: string) {
  if (code === "??") return "var(--warning)";
  switch (code[0]) {
    case "A": return "var(--success)";
    case "D": return "var(--danger)";
    case "R": case "C": return "var(--accent)";
    case "U": return "var(--danger)";
    default: return "var(--warning)";
  }
}

function onFileMenuSelect(key: string, f: FileChange) {
  switch (key) {
    case "stage": stageFile(f); break;
    case "unstage": unstageFile(f); break;
    case "discard": discardFile(f); break;
    case "ignore": ignoreFile(f); break;
    case "ignoreExt": ignoreExt(f); break;
    case "ignoreDir": ignoreDir(f); break;
    case "blame": ui.blame = { path: f.path, ref: "" }; break;
    case "editor": openInEditor(f); break;
    case "explorer":
      tryCall(() => B.OpenInExplorer(repo.path + "/" + f.path));
      break;
  }
}

function fileMenuOpts(f: FileChange) {
  const opts: any[] = [];
  const inWorktree = ui.changeView === "worktree";
  if (inWorktree) {
    opts.push({ label: t("changes.stage"), key: "stage", icon: () => h(Plus, { size: 13 }) });
    opts.push({ label: t("changes.discard"), key: "discard", icon: () => h(X, { size: 13 }), props: { style: "color: var(--danger)" } });
    if (f.code === "??") {
      opts.push({ type: "divider", key: "d0" });
      opts.push({ label: t("changes.ignoreFile"), key: "ignore" });
      const ext = f.path.split(".").pop();
      if (ext) opts.push({ label: t("changes.ignoreExt", { ext }), key: "ignoreExt" });
      if (dirOf(f.path)) opts.push({ label: t("changes.ignoreDir"), key: "ignoreDir" });
    }
  } else {
    opts.push({ label: t("changes.unstage"), key: "unstage", icon: () => h(Minus, { size: 13 }) });
  }
  opts.push({ type: "divider", key: "d1" });
  // 逐行溯源入口（PRD 3.11）
  opts.push({ label: t("history.viewBlame"), key: "blame", icon: () => h(Eye, { size: 13 }) });
  opts.push({ label: t("changes.openExplorerFile"), key: "explorer" });
  return opts;
}

import { h } from "vue";
import { EventsOn, EventsOff } from "../../lib/api";

function onRepoUpdated() {
  // 提交等动作后由 store 统一刷新，这里负责在视图为 head 时重新加载
  if (ui.changeView === "head") loadHeadDiff();
  else if (selectedPath.value) loadFileDiff(selectedPath.value);
}

onMounted(async () => {
  EventsOn("gitool:file-refresh", onRepoUpdated);
});

// 刷新 diff 当 overview 变化
watch(
  () => repo.overview?.status.staged.length,
  () => {
    if (selectedPath.value && ui.changeView !== "head") {
      // 文件可能已消失
      if (!findInGroups(selectedPath.value)) {
        const all = listData.value.groups.flatMap((g) => g.files);
        ui.selectedFile = all.length > 0 ? all[0].path : "";
      }
      loadFileDiff(ui.selectedFile || selectedPath.value);
    }
  }
);
</script>

<template>
  <div class="changes-tab">
    <!-- 左：文件列表 -->
    <div class="files-pane">
      <div class="view-switch">
        <button
          v-for="v in views"
          :key="v.key"
          class="vs-btn"
          :class="{ active: ui.changeView === v.key }"
          @click="ui.changeView = v.key as ChangeView"
        >
          {{ v.label }}
        </button>
<div class="flex-1"></div>
        <button
          class="mini-action"
          :title="t('ignore.openBtn')"
          @click="ui.ignoreEditorOpen = true"
        >
          <Eye :size="13" />
        </button>
        <button v-if="ui.changeView === 'worktree' && (repo.status.unstaged.length + repo.status.untracked.length) > 0"
          class="mini-action danger" @click="discardAll" :title="t('changes.discard')">
          <X :size="13" />
        </button>
        <button v-if="ui.changeView === 'worktree' && (repo.status.unstaged.length + repo.status.untracked.length) > 0"
          class="mini-action" @click="stageAll" :title="t('changes.stageAll')">
          <Plus :size="13" />
        </button>
        <button v-if="ui.changeView === 'staged' && repo.status.staged.length > 0"
          class="mini-action" @click="unstageAll" :title="t('changes.unstageAll')">
          <Minus :size="13" />
        </button>
      </div>

      <div class="files-scroll">
        <!-- 冲突警示 -->
        <div v-if="repo.status.conflicts.length > 0" class="conflict-banner">
          <AlertOctagon :size="14" />
          {{ t("changes.conflictGroup") }} · {{ repo.status.conflicts.length }}
        </div>

        <div v-if="!hasAnyFiles" class="empty-state flex-1">
          <FolderTree :size="34" class="icon" />
          <div class="es-title">{{ t("changes.noChanges") }}</div>
          <div class="es-sub">{{ t("changes.noChangesHint") }}</div>
        </div>

        <template v-for="g in listData.groups" :key="g.key">
          <div v-if="g.files.length > 0" class="file-group" :class="{ danger: g.danger }">
            <div class="group-title">
              {{ g.label }}
              <span class="count">{{ g.files.length }}</span>
            </div>
            <!-- 目录分组渲染 -->
            <template v-for="dir in [...new Set(g.files.map((f) => dirOf(f.path)))]" :key="dir">
              <div v-if="dir" class="dir-row" @click="toggleDir(dir)">
                <component :is="isDirExpanded(dir) ? ChevronDown : ChevronRight" :size="12" />
                <span class="dir-name ellipsis mono">{{ dir }}/</span>
              </div>
              <template v-if="dir === '' || isDirExpanded(dir)">
                <div
                  v-for="f in g.files.filter((x) => dirOf(x.path) === dir)"
                  :key="g.key + f.path"
                  class="file-row"
                  :class="{ selected: selectedPath === f.path, danger: g.danger }"
                  @click="ui.selectedFile = f.path"
                  @contextmenu.prevent="
                    fileMenu = { show: true, x: $event.clientX, y: $event.clientY, file: f }
                  "
                >
                  <component :is="statusIcon(f)" :size="13" :style="{ color: statusColor(f.code) }" />
                  <span class="file-name ellipsis">{{ baseName(f.path) }}</span>
                  <span class="file-code" :style="{ color: statusColor(f.code) }">{{ f.code }}</span>
                  <span class="quick-actions" v-if="ui.changeView === 'worktree'">
                    <button class="qa" :title="t('changes.stage')" @click.stop="stageFile(f)">
                      <Plus :size="12" />
                    </button>
                    <button class="qa danger" :title="t('changes.discard')" @click.stop="discardFile(f)">
                      <X :size="12" />
                    </button>
                  </span>
                  <span class="quick-actions" v-else>
                    <button class="qa" :title="t('changes.unstage')" @click.stop="unstageFile(f)">
                      <Minus :size="12" />
                    </button>
                  </span>
                </div>
              </template>
            </template>
          </div>
        </template>
      </div>

      <CommitBox />
    </div>

    <!-- 右：Diff -->
    <div class="diff-pane">
      <div v-if="diffLoading" class="diff-placeholder">{{ t("common.loading") }}</div>
      <div v-else-if="diffErr" class="diff-placeholder text-danger">{{ diffErr }}</div>
      <div v-else-if="!diff" class="diff-placeholder">{{ t("common.empty") }}</div>
      <DiffViewer
        v-else-if="diff.files.length > 0"
        :file="ui.changeView === 'head' ? diff.files.find((f) => f.path === selectedPath) ?? diff.files[0] : diff.files[0]"
        :source="listData.source"
        :key="selectedPath + ui.changeView + (diff.files[0]?.adds ?? 0) + (diff.files[0]?.dels ?? 0)"
      />
      <div v-else class="empty-state flex-1">
        <FileCode :size="34" class="icon" />
        <div class="es-title">{{ t("common.empty") }}</div>
      </div>
    </div>

    <!-- 文件右键菜单 -->
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="fileMenu.x"
      :y="fileMenu.y"
      :options="fileMenuOpts(fileMenu.file)"
      :show="fileMenu.show"
      :on-clickoutside="() => (fileMenu.show = false)"
      @select="(k: string) => { fileMenu.show = false; onFileMenuSelect(k, fileMenu.file) }"
      size="small"
    />
  </div>
</template>

<style scoped>
.changes-tab {
  flex: 1;
  min-height: 0;
  display: flex;
}
.files-pane {
  width: 300px;
  flex-shrink: 0;
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--bg-soft);
}
.view-switch {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.vs-btn {
  white-space: nowrap;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-muted);
  font-size: 11.5px;
  padding: 4px 9px;
  border-radius: 6px;
  cursor: pointer;
  font-family: var(--sans);
}
.vs-btn:hover { color: var(--text); background: var(--surface-2); }
.vs-btn.active {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}
.mini-action {
  display: inline-flex;
  padding: 4px;
  border-radius: 5px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.mini-action:hover { background: var(--surface-3); color: var(--text); }
.mini-action.danger:hover { color: var(--danger); }

.files-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 6px;
}
.conflict-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 4px 6px;
  padding: 8px 10px;
  background: var(--danger-soft);
  color: var(--danger);
  border-radius: 8px;
  font-size: 12px;
  font-weight: 600;
}
.file-group { margin-bottom: 6px; }
.file-group.danger .group-title { color: var(--danger); }
.group-title {
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0.05em;
  color: var(--text-faint);
  text-transform: uppercase;
  padding: 8px 8px 4px;
}
.count {
  background: var(--surface-3);
  border-radius: 999px;
  padding: 0 6px;
  margin-left: 4px;
  font-size: 10px;
}
.dir-row {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  color: var(--text-faint);
  cursor: pointer;
  font-size: 11px;
  border-radius: 5px;
}
.dir-row:hover { color: var(--text); background: var(--surface-2); }
.dir-name { max-width: 240px; }
.file-row {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  padding: 0 8px;
  border-radius: 6px;
  cursor: pointer;
  color: var(--text);
  font-size: 12px;
}
.file-row:hover { background: var(--surface-2); }
.file-row.selected { background: var(--accent-soft); }
.file-row.danger .file-name { color: var(--danger); }
.file-name { flex: 1; min-width: 0; }
.file-code {
  font-family: var(--mono);
  font-size: 10px;
  font-weight: 700;
  width: 18px;
  text-align: center;
}
.quick-actions { display: none; gap: 2px; }
.file-row:hover .quick-actions { display: inline-flex; }
.qa {
  display: inline-flex;
  padding: 3px;
  border-radius: 4px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.qa:hover { background: var(--surface-3); color: var(--success); }
.qa.danger:hover { color: var(--danger); }

.diff-pane {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  background: var(--surface);
}
.es-title { font-size: 13px; color: var(--text-muted); margin-top: 4px; }
.es-sub { font-size: 11.5px; color: var(--text-faint); }
</style>
