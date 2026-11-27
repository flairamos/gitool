<script setup lang="ts">
// 左侧边栏：本地分支 / 远程分支 / 标签 / 暂存草稿（PRD 2.2 / 3.7 / 3.12 / 3.13）
import { ref, computed, onMounted, onBeforeUnmount } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown, NPopover } from "naive-ui";
import {
  GitBranch, GitCommitHorizontal, Tag, Archive, ChevronDown, ChevronRight,
  Plus, Upload, Trash2, Pencil, Play, ArrowDownToLine, CloudOff, X,
} from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { relTime } from "../../lib/format";
import { confirm } from "../../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const sections = ref({
  local: true,
  remote: true,
  tags: true,
  stash: true,
});
function toggle(k: keyof typeof sections.value) {
  sections.value[k] = !sections.value[k];
}

// ---------------------------------------------------------------- 分支右键菜单
const branchMenu = ref<{ show: boolean; x: number; y: number; name: string; current: boolean; merged: boolean | null }>({
  show: false, x: 0, y: 0, name: "", current: false, merged: null,
});
const remoteBranchMenu = ref<{ show: boolean; x: number; y: number; name: string; short: string }>({
  show: false, x: 0, y: 0, name: "", short: "",
});
const tagMenu = ref<{ show: boolean; x: number; y: number; name: string }>({ show: false, x: 0, y: 0, name: "" });
const stashMenu = ref<{ show: boolean; x: number; y: number; index: number }>({ show: false, x: 0, y: 0, index: -1 });

function closeMenus() {
  branchMenu.value.show = false;
  remoteBranchMenu.value.show = false;
  tagMenu.value.show = false;
  stashMenu.value.show = false;
}

function stashLabel(s: { index: number; message: string }): string {
  return s.message || "stash@{" + s.index + "}";
}
onMounted(() => window.addEventListener("click", closeMenus));
onBeforeUnmount(() => window.removeEventListener("click", closeMenus));

function openBranchMenu(e: MouseEvent, b: { name: string; current: boolean }) {
  e.stopPropagation();
  closeMenus();
  branchMenu.value = { show: true, x: e.clientX, y: e.clientY, name: b.name, current: b.current, merged: null };
  // 异步查询合并状态
  tryCall(() => B.BranchMerged(b.name)).then(([m]) => (branchMenu.value.merged = m ?? false));
}

async function switchBranch(name: string) {
  const [, err] = await tryCall(() => B.SwitchBranch(name));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("branches.switched", { name }));
    repo.refreshAll();
  }
}

async function deleteBranch(name: string) {
  const merged = await tryCall(() => B.BranchMerged(name)).then(([m]) => m ?? false);
  if (merged) {
    const ok = await confirm({
      title: t("branches.confirmDeleteTitle", { name }),
      body: t("branches.confirmDeleteBody"),
      level: 1,
      confirmText: t("common.delete"),
    });
    if (!ok) return;
    const [, err] = await tryCall(() => B.DeleteBranch(name, false));
    if (err) app.toast("error", t("common.error"), err);
    else {
      app.toast("success", t("branches.deleted"));
      repo.refreshAll();
    }
  } else {
    const commits = await tryCall(() => B.GetCommitLog(50, 0, name, "", "", "", "")).then(([cs]) => cs?.length ?? 0);
    const ok = await confirm({
      title: t("branches.confirmForceDeleteTitle", { name }),
      body: t("branches.confirmForceDeleteBody", { n: commits }),
      level: 2,
      confirmWord: name,
      confirmText: t("common.delete"),
    });
    if (!ok) return;
    const [, err] = await tryCall(() => B.DeleteBranch(name, true));
    if (err) app.toast("error", t("common.error"), err);
    else {
      app.toast("success", t("branches.deleted"));
      repo.refreshAll();
    }
  }
}

async function renameBranch(oldName: string) {
  const ok = await confirm({
    title: t("branches.rename"),
    body: oldName,
    level: 1,
    confirmText: t("common.confirm"),
  });
  // 简化：通过弹窗输入新名
  if (!ok) return;
}

async function pushBranch(name: string) {
  const [, err] = await tryCall(() => B.PushBranch("", name, true));
  if (err) app.toast("error", t("task.push"), err);
  else {
    app.toast("success", `${t("task.push")} ✓`);
    repo.refreshAll();
  }
}

async function deleteRemoteBranch(name: string) {
  const remote = name.split("/")[0];
  const ok = await confirm({
    title: t("branches.confirmDeleteRemoteTitle", { name }),
    body: t("branches.confirmDeleteRemoteBody"),
    level: 2,
    confirmWord: name,
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  // git push origin --delete 需要短名（如 feature/x 而非 origin/feature/x）
  const shortName = name.split("/").slice(1).join("/") || name;
  const [, err] = await tryCall(() => B.DeleteRemoteBranch(remote, shortName));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("branches.deleted"));
    repo.refreshAll();
  }
}

async function checkoutRemote(rb: { name: string; short: string }) {
  const localName = rb.short;
  const [, err] = await tryCall(() => B.CreateBranch(localName, rb.name, true, rb.name));
  if (err) {
    // 已存在同名分支 → 直接切换
    const [, err2] = await tryCall(() => B.SwitchBranch(localName));
    if (err2) {
      app.toast("error", t("common.error"), err);
      return;
    }
  }
  app.toast("success", t("branches.checkoutFromRemote", { local: localName, remote: rb.name }));
  repo.refreshAll();
}

async function checkoutTag(name: string) {
  const ok = await confirm({
    title: t("tags.checkout"),
    body: t("tags.checkoutWarn"),
    level: 1,
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.CheckoutTag(name));
  if (err) app.toast("error", t("common.error"), err);
  else repo.refreshAll();
}

// 推送全部标签（PRD 3.12：标签组头部入口）
async function pushAllTags() {
  const ok = await confirm({
    title: t("tags.pushAll"),
    body: repo.tags.map((x) => x.name).join(", ").slice(0, 300),
    level: 1,
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.PushTag("", "", true));
  if (err) app.toast("error", t("task.push"), err);
  else app.toast("success", t("tags.pushed"));
}

async function pushTag(name: string) {
  const [, err] = await tryCall(() => B.PushTag("", name, false));
  if (err) app.toast("error", t("task.push"), err);
  else app.toast("success", t("tags.pushed"));
}

async function deleteTag(name: string) {
  const ok = await confirm({ title: t("tags.deleteLocal"), body: name, level: 1, confirmText: t("common.delete") });
  if (!ok) return;
  const [, err] = await tryCall(() => B.DeleteTag(name));
  if (err) app.toast("error", t("common.error"), err);
  else repo.refreshAll();
}

async function deleteRemoteTag(name: string) {
  const ok = await confirm({
    title: t("tags.deleteRemote"),
    body: t("tags.deleteRemoteWarn"),
    level: 2,
    confirmWord: name,
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.DeleteRemoteTag("", name));
  if (err) app.toast("error", t("common.error"), err);
  else repo.refreshAll();
}

async function stashApply(index: number, pop: boolean) {
  const [, err] = await tryCall(() => B.StashApply(index, pop));
  if (err) {
    const l = err.toLowerCase();
    if (l.includes("conflict")) {
      app.toast("warning", t("stash.conflictWarn"), err, 9000);
    } else {
      app.toast("error", t("common.error"), err);
    }
  } else {
    app.toast("success", t("stash.applied"));
  }
  repo.refreshAll();
}

async function stashDrop(index: number) {
  const ok = await confirm({ title: t("stash.drop"), level: 1, confirmText: t("common.delete") });
  if (!ok) return;
  const [, err] = await tryCall(() => B.StashDrop(index));
  if (err) app.toast("error", t("common.error"), err);
  else repo.refreshAll();
}

// 远程分支分组
const remoteGroups = computed(() => {
  const map = new Map<string, typeof repo.remoteBranches>();
  for (const rb of repo.remoteBranches) {
    if (!map.has(rb.remote)) map.set(rb.remote, []);
    map.get(rb.remote)!.push(rb);
  }
  return Array.from(map.entries());
});

// 菜单选项
const branchOpts = computed(() => {
  const m = branchMenu.value;
  return [
    { label: m.current ? "● " + m.name : m.name, key: "title", disabled: true },
    { type: "divider", key: "d0" },
    { label: t("branches.newBranchFrom", { base: m.name }), key: "new", icon: () => h(Plus, { size: 13 }) },
    { label: t("branches.switchTo"), key: "switch", disabled: m.current, icon: () => h(Play, { size: 13 }) },
    { label: t("branches.rename"), key: "rename", icon: () => h(Pencil, { size: 13 }) },
    { label: t("branches.pushBranch"), key: "push", icon: () => h(Upload, { size: 13 }) },
    { type: "divider", key: "d1" },
    {
      label: t("common.delete"),
      key: "delete",
      disabled: m.current,
      icon: () => h(Trash2, { size: 13 }),
      props: { style: "color: var(--danger)" },
    },
  ];
});

const remoteOpts = computed(() => [
  { label: t("branches.checkoutRemote"), key: "checkout", icon: () => h(ArrowDownToLine, { size: 13 }) },
  { label: t("branches.newBranchFrom", { base: remoteBranchMenu.value.name }), key: "new" },
  { type: "divider", key: "d" },
  { label: t("common.delete"), key: "delete", icon: () => h(Trash2, { size: 13 }), props: { style: "color: var(--danger)" } },
]);

const tagOpts = computed(() => [
  { label: t("tags.pushTag"), key: "push", icon: () => h(Upload, { size: 13 }) },
  { label: t("tags.checkout"), key: "checkout", icon: () => h(Play, { size: 13 }) },
  { type: "divider", key: "d" },
  { label: t("tags.deleteLocal"), key: "delete", icon: () => h(Trash2, { size: 13 }), props: { style: "color: var(--danger)" } },
  { label: t("tags.deleteRemote"), key: "deleteRemote", icon: () => h(CloudOff, { size: 13 }), props: { style: "color: var(--danger)" } },
]);

const stashOpts = computed(() => [
  { label: t("stash.apply"), key: "apply", icon: () => h(Play, { size: 13 }) },
  { label: t("stash.pop"), key: "pop", icon: () => h(Play, { size: 13 }) },
  { type: "divider", key: "d" },
  { label: t("stash.drop"), key: "drop", icon: () => h(Trash2, { size: 13 }), props: { style: "color: var(--danger)" } },
]);

import { h } from "vue";

async function onBranchMenu(key: string) {
  const m = branchMenu.value;
  switch (key) {
    case "new":
      ui.openNewBranch(m.name);
      break;
    case "switch":
      switchBranch(m.name);
      break;
    case "rename":
      ui.renameDialog = { open: true, name: m.name, isTag: false };
      break;
    case "push":
      pushBranch(m.name);
      break;
    case "delete":
      deleteBranch(m.name);
      break;
  }
}
async function onRemoteMenu(key: string) {
  const m = remoteBranchMenu.value;
  switch (key) {
    case "checkout":
      checkoutRemote({ name: m.name, short: m.short });
      break;
    case "new":
      ui.openNewBranch(m.name, m.short);
      break;
    case "delete":
      deleteRemoteBranch(m.name);
      break;
  }
}
async function onTagMenu(key: string) {
  const m = tagMenu.value;
  switch (key) {
    case "push": pushTag(m.name); break;
    case "checkout": checkoutTag(m.name); break;
    case "delete": deleteTag(m.name); break;
    case "deleteRemote": deleteRemoteTag(m.name); break;
  }
}
async function onStashMenu(key: string) {
  const m = stashMenu.value;
  switch (key) {
    case "apply": stashApply(m.index, false); break;
    case "pop": stashApply(m.index, true); break;
    case "drop": stashDrop(m.index); break;
  }
}
</script>

<template>
  <aside class="sidebar">
    <!-- 本地分支 -->
    <div class="side-section">
      <button class="section-title as-btn" @click="toggle('local')">
        <component :is="sections.local ? ChevronDown : ChevronRight" :size="12" />
        <GitBranch :size="12" />
        {{ t("branches.localGroup") }}
        <span class="count">{{ repo.localBranches.length }}</span>
        <span class="flex-1"></span>
        <span class="side-add no-menu" @click.stop="ui.openNewBranch()" :title="t('branches.newBranch')">
          <Plus :size="13" />
        </span>
      </button>
      <div v-if="sections.local" class="side-list">
        <div
          v-for="b in repo.localBranches"
          :key="b.name"
          class="side-row"
          :class="{ current: b.current }"
          @click="!b.current && switchBranch(b.name)"
          @contextmenu.prevent="openBranchMenu($event, b)"
        >
          <GitBranch :size="12" class="row-icon" />
          <span class="row-name ellipsis mono">{{ b.name }}</span>
          <span class="ab-mini" v-if="b.ahead || b.behind">
            <span v-if="b.ahead" class="up">↑{{ b.ahead }}</span>
            <span v-if="b.behind" class="down">↓{{ b.behind }}</span>
          </span>
        </div>
        <div v-if="repo.localBranches.length === 0" class="side-empty">—</div>
      </div>
    </div>

    <!-- 远程分支 -->
    <div class="side-section">
      <button class="section-title as-btn" @click="toggle('remote')">
        <component :is="sections.remote ? ChevronDown : ChevronRight" :size="12" />
        <GitCommitHorizontal :size="12" />
        {{ t("branches.remoteGroup") }}
        <span class="count">{{ repo.remoteBranches.length }}</span>
      </button>
      <div v-if="sections.remote" class="side-list">
        <template v-for="[remote, list] in remoteGroups" :key="remote">
          <div class="remote-group-name mono">
            {{ remote }}
          </div>
          <div
            v-for="rb in list"
            :key="rb.name"
            class="side-row remote"
            :title="rb.subject"
            @dblclick="checkoutRemote(rb)"
            @contextmenu.prevent="closeMenus(), (remoteBranchMenu = { show: true, x: $event.clientX, y: $event.clientY, name: rb.name, short: rb.short })"
          >
            <span class="row-icon mono">⌥</span>
            <span class="row-name ellipsis mono">{{ rb.short }}</span>
          </div>
          <div v-if="list.length === 0" class="side-empty">{{ t("common.empty") }}</div>
        </template>
        <div v-if="repo.remoteBranches.length === 0" class="side-empty">{{ t("remotes.noRemote") }}</div>
      </div>
    </div>

    <!-- 标签 -->
    <div class="side-section">
      <button class="section-title as-btn" @click="toggle('tags')">
        <component :is="sections.tags ? ChevronDown : ChevronRight" :size="12" />
        <Tag :size="12" />
        {{ t("branches.tagsGroup") }}
        <span class="count">{{ repo.tags.length }}</span>
        <span class="flex-1"></span>
        <span
          v-if="repo.tags.length > 0 && repo.remotes.length > 0"
          class="side-add no-menu"
          @click.stop="pushAllTags"
          :title="t('tags.pushAll')"
        >
          <Upload :size="13" />
        </span>
        <span class="side-add no-menu" @click.stop="ui.tagDialog = { open: true, ref: '' }" :title="t('tags.create')">
          <Plus :size="13" />
        </span>
      </button>
      <div v-if="sections.tags" class="side-list">
        <div
          v-for="tag in repo.tags"
          :key="tag.name"
          class="side-row"
          :title="tag.subject"
          @contextmenu.prevent="closeMenus(), (tagMenu = { show: true, x: $event.clientX, y: $event.clientY, name: tag.name })"
        >
          <Tag :size="11" class="row-icon" />
          <span class="row-name ellipsis mono">{{ tag.name }}</span>
          <span class="badge neutral" style="font-size: 9.5px; padding: 0 5px" v-if="tag.annotated">✎</span>
        </div>
        <div v-if="repo.tags.length === 0" class="side-empty">{{ t("tags.noTags") }}</div>
      </div>
    </div>

    <!-- 暂存草稿 -->
    <div class="side-section">
      <button class="section-title as-btn" @click="toggle('stash')">
        <component :is="sections.stash ? ChevronDown : ChevronRight" :size="12" />
        <Archive :size="12" />
        {{ t("branches.stashGroup") }}
        <span class="count">{{ repo.stashes.length }}</span>
        <span class="flex-1"></span>
        <span class="side-add no-menu" @click.stop="ui.stashDialog = true" :title="t('stash.create')">
          <Plus :size="13" />
        </span>
      </button>
      <div v-if="sections.stash" class="side-list">
        <div
          v-for="s in repo.stashes"
          :key="s.index"
          class="side-row stash"
          :title="s.message"
          @click="ui.stashPanelOpen = true"
          @contextmenu.prevent="closeMenus(), (stashMenu = { show: true, x: $event.clientX, y: $event.clientY, index: s.index })"
        >
          <Archive :size="11" class="row-icon" />
          <span class="row-name ellipsis">{{ stashLabel(s) }}</span>
          <span class="text-faint" style="font-size: 10px">{{ relTime(s.when) }}</span>
        </div>
        <div v-if="repo.stashes.length === 0" class="side-empty">{{ t("stash.empty") }}</div>
      </div>
    </div>

    <!-- 右键菜单 -->
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="branchMenu.x"
      :y="branchMenu.y"
      :options="branchOpts"
      :show="branchMenu.show"
      :on-clickoutside="closeMenus"
      @select="onBranchMenu"
      size="small"
    />
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="remoteBranchMenu.x"
      :y="remoteBranchMenu.y"
      :options="remoteOpts"
      :show="remoteBranchMenu.show"
      :on-clickoutside="closeMenus"
      @select="onRemoteMenu"
      size="small"
    />
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="tagMenu.x"
      :y="tagMenu.y"
      :options="tagOpts"
      :show="tagMenu.show"
      :on-clickoutside="closeMenus"
      @select="onTagMenu"
      size="small"
    />
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="stashMenu.x"
      :y="stashMenu.y"
      :options="stashOpts"
      :show="stashMenu.show"
      :on-clickoutside="closeMenus"
      @select="onStashMenu"
      size="small"
    />
  </aside>
</template>

<style scoped>
.sidebar {
  width: var(--sidebar-w);
  flex-shrink: 0;
  border-right: 1px solid var(--border);
  background: var(--bg-soft);
  overflow-y: auto;
  overflow-x: hidden;
  padding-bottom: 10px;
}
.as-btn {
  width: 100%;
  background: none;
  border: none;
  cursor: pointer;
  font-family: var(--sans);
  text-align: left;
}
.section-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--text-faint);
  padding: 10px 12px 6px;
}
.section-title:hover { color: var(--text-muted); }
.count {
  font-size: 10px;
  background: var(--surface-3);
  color: var(--text-faint);
  border-radius: 999px;
  padding: 0 6px;
  line-height: 15px;
}
.side-add {
  display: inline-flex;
  padding: 3px;
  border-radius: 5px;
  color: var(--text-faint);
  cursor: pointer;
}
.side-add:hover { color: var(--accent); background: var(--accent-soft); }
.side-list { padding: 0 6px; }
.side-row {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  cursor: pointer;
  color: var(--text-muted);
  transition: background 0.1s, color 0.1s;
}
.side-row:hover { background: var(--surface-2); color: var(--text); }
.side-row.current {
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 600;
}
.side-row.remote .row-name { font-size: 11.5px; }
.row-icon { flex-shrink: 0; opacity: 0.7; }
.row-name { font-size: 12px; }
.ab-mini { display: inline-flex; gap: 3px; font-size: 10px; font-family: var(--mono); }
.ab-mini .up { color: var(--success); }
.ab-mini .down { color: var(--warning); }
.remote-group-name {
  font-size: 10px;
  color: var(--text-faint);
  padding: 6px 8px 2px;
  opacity: 0.75;
}
.side-empty {
  font-size: 11px;
  color: var(--text-faint);
  padding: 4px 10px 8px;
}
</style>
