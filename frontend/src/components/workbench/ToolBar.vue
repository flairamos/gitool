<script setup lang="ts">
// 顶部工具栏：分支选择、认证徽标、同步按钮组（PRD 2.2 / 3.15）
import { ref, computed, onMounted, onBeforeUnmount, h } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import {
  CloudDownload, CloudUpload, RefreshCw, GitBranch, GitPullRequestArrow,
  ChevronDown, KeyRound, ShieldCheck, ShieldAlert, CircleAlert, Undo2, Eraser, FolderOpen,
} from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { confirm } from "../../lib/confirm";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const busy = ref<"" | "fetch" | "pull" | "push">("");
const branchMenu = ref(false);

const snap = computed(() => repo.status);
const ahead = computed(() => snap.value.ahead);
const behind = computed(() => snap.value.behind);
const canPush = computed(() => ahead.value > 0 || !snap.value.upstream);
const canPull = computed(() => behind.value > 0);
const auth = computed(() => repo.auth);
const inProgress = computed(() => snap.value.inMerge || snap.value.inRebase || snap.value.inCherry);

async function doFetch() {
  if (busy.value) return;
  busy.value = "fetch";
  const [, err] = await tryCall(() => B.Fetch("", false));
  busy.value = "";
  if (err) app.toast("error", t("task.fetch"), err);
  else {
    app.toast("success", `${t("task.fetch")} ✓`);
    repo.refreshAll();
  }
}

async function doPull(strategy?: "merge" | "rebase") {
  if (busy.value) return;
  let s: "merge" | "rebase" | undefined = strategy;
  if (!s) {
    const preset = app.settings.pullStrategy;
    if (preset === "merge" || preset === "rebase") {
      s = preset;
    } else {
      // 首次拉取弹出策略选择（PRD 3.15）
      const picked = await ui.askPullStrategy();
      if (!picked) return;
      s = picked;
      await app.saveSettings({ pullStrategy: picked, confirmStrategyAsked: true });
    }
  }
  const strat = s;
  busy.value = "pull";
  const [, err] = await tryCall(() => B.Pull("", "", strat));
  busy.value = "";
  if (err) {
    const l = err.toLowerCase();
    if (l.includes("conflict") || l.includes("CONFLICT")) {
      app.toast("warning", t("errors.pullConflict"), err, 8000);
    } else {
      app.toast("error", t("task.pull"), err);
    }
  } else {
    app.toast("success", `${t("task.pull")} ✓`);
  }
  repo.refreshAll();
}

async function doPush() {
  if (busy.value) return;
  const branch = repo.currentBranch;
  if (!branch) {
    app.toast("warning", t("workbench.detachedHead"));
    return;
  }
  if (app.settings.confirmPush) {
    const ok = await import("../../lib/confirm").then((m) =>
      m.confirm({
        title: t("workbench.push"),
        body: `${branch} → ${snap.value.upstream || "origin/" + branch}`,
        level: 1,
        confirmText: t("workbench.push"),
      })
    );
    if (!ok) return;
  }
  busy.value = "push";
  const upstream = !!snap.value.upstream;
  const [, err] = await tryCall(() => B.PushBranch("", branch, !upstream));
  busy.value = "";
  if (err) {
    const l = err.toLowerCase();
    if (l.includes("rejected") || l.includes("non-fast-forward")) {
      app.toast("warning", t("errors.rejectedPush"), err, 8000);
    } else if (l.includes("authentication") || l.includes("403") || l.includes("permission")) {
      app.toast("error", t("errors.authFailed"), err);
    } else {
      app.toast("error", t("task.push"), err);
    }
  } else {
    app.toast("success", `${t("task.push")} ✓ → ${snap.value.upstream || "origin/" + branch}`);
  }
  repo.refreshAll();
}

// 获取下拉（PRD 3.6：fetch 可选自动清理）
const fetchOptions = computed(() => [
  { label: t("workbench.fetch"), key: "fetch", icon: () => h(RefreshCw, { size: 13 }) },
  { label: t("sync.fetchPrune"), key: "fetchPrune", icon: () => h(Eraser, { size: 13 }) },
  { label: t("remotes.fetchNow") + " (--all)", key: "fetchAll" },
]);

async function onFetchSelect(key: string) {
  if (busy.value) return;
  const prune = key === "fetchPrune";
  busy.value = "fetch";
  let err: string | null = null;
  if (key === "fetchAll") {
    [, err] = await tryCall(() => B.FetchAll(prune));
  } else {
    [, err] = await tryCall(() => B.Fetch("", prune));
  }
  busy.value = "";
  if (err) app.toast("error", t("task.fetch"), err);
  else {
    app.toast("success", `${t("task.fetch")} ✓`);
    repo.refreshAll();
  }
}

// 分支下拉菜单（快速切换 + 高级操作收纳）
const branchOptions = computed(() => {
  const opts: any[] = repo.localBranches.map((b) => ({
    label: (b.current ? "● " : "") + b.name + (b.ahead || b.behind ? ` (↑${b.ahead} ↓${b.behind})` : ""),
    key: "b:" + b.name,
    disabled: b.current,
  }));
  opts.push({ type: "divider", key: "d1" });
  for (const rb of repo.remoteBranches.slice(0, 30)) {
    opts.push({ label: rb.name, key: "r:" + rb.name });
  }
  opts.push({ type: "divider", key: "d2" });
  opts.push({ label: "＋ " + t("branches.newBranch"), key: "new" });
  // 高级：强制对齐远端（PRD 3.14，收纳于高级入口，L3 确认）
  if (snap.value.upstream) {
    opts.push({
      label: t("sync.alignRemote"),
      key: "alignRemote",
      props: { style: "color: var(--danger)" },
    });
  }
  return opts;
});

async function alignToRemote() {
  const branch = repo.currentBranch;
  const ref = snap.value.upstream || `origin/${branch}`;
  const ok = await confirm({
    title: t("sync.alignConfirmTitle"),
    body: t("sync.alignConfirmBody", { branch, ref, n: ahead.value }),
    level: 3,
    checkboxText: t("dialog.riskCheckbox"),
    confirmWord: "RESET",
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.ResetHardToRemote(ref));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("sync.alignDone", { ref }));
    repo.refreshAll();
    window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
  }
}

async function onBranchSelect(key: string) {
  if (key === "new") {
    ui.openNewBranch();
    return;
  }
  if (key === "alignRemote") {
    alignToRemote();
    return;
  }
  if (key.startsWith("b:")) {
    const name = key.slice(2);
    const [, err] = await tryCall(() => B.SwitchBranch(name));
    if (err) app.toast("error", t("common.error"), err);
    else {
      app.toast("success", t("branches.switched", { name }));
      repo.refreshAll();
    }
    return;
  }
  if (key.startsWith("r:")) {
    const full = key.slice(2);
    const short = full.split("/").slice(1).join("/") || full;
    ui.openNewBranch(full, short);
  }
}

// 认证徽标下拉（PRD 3.2 三选项）
const authOptions = computed(() => {
  const a = auth.value;
  const opts: any[] = [];
  if (a.mode === "local") {
    // 本地远程无需认证
    return [{ label: t("workbench.authLocal"), key: "current", disabled: true }];
  }
  if (a.mode === "https") {
    opts.push({ label: `${t("auth.modeHttps")} · ${a.credLabel || t("workbench.authNone")}`, key: "current", disabled: true });
  } else if (a.mode === "ssh") {
    opts.push({ label: `${t("auth.modeSsh")} · ${a.keyName || "ssh"}`, key: "current", disabled: true });
  } else {
    opts.push({ label: t("workbench.authNone"), key: "current", disabled: true });
  }
  opts.push({ type: "divider", key: "d" });
  opts.push({
    label: (a.source === "repo" ? "✓ " : "") + t("auth.useRepo"),
    key: "repo",
  });
  opts.push({
    label: (a.source === "global" ? "✓ " : "") + t("auth.useGlobal"),
    key: "global",
  });
  opts.push({ label: t("auth.useOnce"), key: "once" });
  opts.push({ type: "divider", key: "d2" });
  opts.push({ label: t("settings.navSecurity") + " →", key: "settings" });
  return opts;
});

async function onAuthSelect(key: string) {
  if (key === "settings") {
    app.settingsOpen = true;
    return;
  }
  if (key === "repo") {
    ui.openAuthPicker("repo");
    return;
  }
  if (key === "once") {
    ui.openAuthPicker("once");
    return;
  }
  if (key === "global") {
    await tryCall(() => B.SetRepoCredentialOverride(""));
    await tryCall(() => B.SetRepoSSHKeyOverride(""));
    repo.refreshAll();
  }
}

// 快捷键监听
function onCmd(e: Event) {
  const detail = (e as CustomEvent).detail;
  if (detail === "push") doPush();
  else if (detail === "pull") doPull();
  else if (detail === "refresh") repo.refreshAll();
  else if (detail === "branches") ui.branchQuickOpen = true;
}
onMounted(() => window.addEventListener("gitool:cmd", onCmd));
onBeforeUnmount(() => window.removeEventListener("gitool:cmd", onCmd));

// F5 刷新后自动恢复 busy 状态
</script>

<template>
  <div class="toolbar">
    <!-- 分支选择 -->
    <n-dropdown
      trigger="click"
      :options="branchOptions"
      @select="onBranchSelect"
      size="small"
      style="max-height: 420px"
      v-model:show="branchMenu"
    >
      <button class="tb-group branch-btn no-drag" :title="t('workbench.currentBranch')">
        <GitBranch :size="14" class="text-accent" />
        <span class="branch-name ellipsis mono">
          {{ snap.detached ? t("workbench.detachedHead") : repo.currentBranch || (snap.noCommits ? "—" : "") }}
        </span>
        <span class="ab-badges" v-if="ahead || behind">
          <span class="badge accent" v-if="ahead">↑{{ ahead }}</span>
          <span class="badge warning" v-if="behind">↓{{ behind }}</span>
        </span>
        <ChevronDown :size="12" class="text-faint" />
      </button>
    </n-dropdown>

    <!-- 进行中状态 -->
    <span class="badge warning" v-if="snap.inMerge">{{ t("workbench.inMerge") }}</span>
    <span class="badge warning" v-if="snap.inRebase">{{ t("workbench.inRebase") }} {{ snap.rebaseStep }}</span>
    <span class="badge danger" v-if="snap.conflicts.length">
      {{ t("workbench.statusConflict", { n: snap.conflicts.length }) }}
    </span>

    <div class="flex-1"></div>

    <!-- 认证徽标 -->
    <n-dropdown trigger="click" :options="authOptions" @select="onAuthSelect" size="small">
      <button class="tb-group auth-badge no-drag" :title="t('auth.badgeTitle')">
        <ShieldCheck v-if="auth.mode === 'https' || auth.mode === 'ssh'" :size="13" class="text-success" />
        <ShieldAlert v-else-if="auth.mode === 'http'" :size="13" class="text-danger" />
        <FolderOpen v-else-if="auth.mode === 'local'" :size="13" class="text-faint" />
        <CircleAlert v-else :size="13" class="text-warning" />
        <span v-if="auth.mode === 'https'" class="auth-label mono">{{ auth.credLabel || "HTTPS" }}</span>
        <span v-else-if="auth.mode === 'ssh'" class="auth-label mono">SSH · {{ auth.keyName || "id" }}</span>
        <span v-else-if="auth.mode === 'http'" class="auth-label text-danger">HTTP!</span>
        <span v-else-if="auth.mode === 'local'" class="auth-label">{{ t("workbench.authLocal") }}</span>
        <span v-else class="auth-label">{{ t("workbench.authNone") }}</span>
        <ChevronDown :size="11" class="text-faint" />
      </button>
    </n-dropdown>

    <!-- 同步按钮组 -->
    <div class="sync-group no-drag">
      <n-dropdown trigger="click" :options="fetchOptions" @select="onFetchSelect" size="small">
        <button class="sync-btn" :disabled="busy !== ''" :title="t('workbench.fetch')">
          <RefreshCw :size="14" :class="{ spin: busy === 'fetch' }" />
          <span class="sync-label">{{ t("workbench.fetch") }}</span>
          <ChevronDown :size="10" class="text-faint" />
        </button>
      </n-dropdown>
      <div class="sync-sep"></div>
      <button class="sync-btn" :disabled="busy !== ''" @click="doPull()" :title="t('workbench.pull') + ' (Ctrl+Shift+F)'">
        <CloudDownload :size="14" :class="{ spin: busy === 'pull' }" />
        <span class="sync-label">{{ t("workbench.pull") }}</span>
        <span class="ab-pill" v-if="behind">↓{{ behind }}</span>
      </button>
      <div class="sync-sep"></div>
      <button
        class="sync-btn push"
        :disabled="busy !== ''"
        @click="doPush"
        :title="t('workbench.push') + ' (Ctrl+Shift+P)'"
      >
        <CloudUpload :size="14" :class="{ spin: busy === 'push' }" />
        <span class="sync-label">{{ t("workbench.push") }}</span>
        <span class="ab-pill accent" v-if="ahead">↑{{ ahead }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  height: var(--toolbar-h);
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-soft);
  flex-shrink: 0;
}
.tb-group {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text);
  cursor: pointer;
  font-size: 12.5px;
  font-family: var(--sans);
  transition: border-color 0.12s, background 0.12s;
  max-width: 320px;
}
.tb-group:hover { border-color: var(--text-faint); background: var(--surface-2); }
.branch-btn { min-width: 130px; }
.branch-name { max-width: 220px; font-size: 12px; }
.ab-badges { display: inline-flex; gap: 4px; }

.auth-badge { color: var(--text-muted); }
.auth-label { font-size: 11.5px; max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

.sync-group {
  display: flex;
  align-items: center;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  overflow: hidden;
}
.sync-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 12px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  font-size: 12.5px;
  font-family: var(--sans);
  transition: all 0.12s;
}
.sync-btn:hover:not(:disabled) { background: var(--surface-2); color: var(--text); }
.sync-btn:disabled { opacity: 0.4; cursor: wait; }
.sync-btn.push { color: var(--success); }
.sync-sep { width: 1px; height: 16px; background: var(--border); }
.ab-pill {
  font-size: 10.5px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--warning-soft);
  color: var(--warning);
  font-weight: 600;
}
.ab-pill.accent { background: var(--success-soft); color: var(--success); }
</style>
