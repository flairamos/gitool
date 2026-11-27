<script setup lang="ts">
// 首页：克隆 / 打开 / 最近仓库 / 克隆历史（PRD 3.5 + 2.2）
import { ref, computed, onMounted, onBeforeUnmount, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  FolderOpen, Download, Clock, FolderGit2, ChevronDown, ChevronUp,
  CircleSlash, Link2, Play, Trash2, ArrowRight, GitBranch, X,
} from "lucide-vue-next";
import B, {
  tryCall,
  type CloneRecord, type RepoRecord, type CloneOptions, type TaskProgress,
  type DetectResult, type CredentialInfo,
} from "../lib/api";
import { EventsOff, EventsOn } from "../lib/api";
import { useAppStore } from "../stores/app";
import { useRepoStore } from "../stores/repo";
import { relTime, copyText } from "../lib/format";
import { confirm } from "../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();

// ---------------------------------------------------------------- 克隆
const cloneUrl = ref("");
const showAdvanced = ref(false);
const cloneDir = ref("");
const cloneParent = ref("");
const cloneBranch = ref("");
const cloneShallow = ref(false);
const cloneCred = ref("");
const cloning = ref(false);
const cloneTaskId = ref("");
const cloneProgress = ref<TaskProgress | null>(null);
const cloneDonePath = ref("");
const cloneErr = ref("");
const cloneLogs = ref<string[]>([]);

const urlLooksValid = computed(() => {
  const u = cloneUrl.value.trim();
  return /^https?:\/\/.+/.test(u) || /^[\w.-]+@[\w.-]+:[\w./-]+$/.test(u) || /^ssh:\/\/.+/.test(u);
});

watch(cloneUrl, (u) => {
  // 粘贴自动识别：目录名为空或仍处于自动模式时跟随更新
  if (cloneDirAuto.value) {
    cloneDir.value = dirNameFromUrl(u);
  }
});
const cloneDirAuto = ref(true);
function onDirManual() {
  cloneDirAuto.value = false;
}

function dirNameFromUrl(u: string): string {
  let s = u.trim().replace(/\/+$/, "").replace(/\.git$/, "");
  const i = Math.max(s.lastIndexOf("/"), s.lastIndexOf(":"));
  return i >= 0 ? s.slice(i + 1) : s;
}

watch(cloneShallow, async (v) => {
  if (v) return;
});

async function pickParent() {
  const p = await B.SelectDirectory(t("home.cloneParent"));
  if (p) cloneParent.value = p;
}

async function doClone() {
  cloneErr.value = "";
  cloneDonePath.value = "";
  const url = cloneUrl.value.trim();
  if (!url) return;
  cloning.value = true;
  cloneLogs.value = [];
  const opts: CloneOptions = {
    url,
    dir: cloneDir.value.trim(),
    parent: cloneParent.value,
    branch: cloneBranch.value,
    shallow: cloneShallow.value,
    credId: cloneCred.value,
    sshKeyId: "",
  };
  const [taskId, err] = await tryCall(() => B.Clone(opts));
  if (err || !taskId) {
    cloning.value = false;
    cloneErr.value = classifyCloneError(err ?? "");
    app.toast("error", t("home.cloneFailed"), cloneErr.value);
    return;
  }
  cloneTaskId.value = taskId;
}

function classifyCloneError(e: string): string {
  const l = e.toLowerCase();
  if (l.includes("authentication") || l.includes("403") || l.includes("could not read") || l.includes("terminal prompts disabled")) {
    return t("home.cloneErrAuth");
  }
  if (l.includes("already exists")) return t("home.cloneErrExists");
  if (l.includes("connection") || l.includes("could not resolve") || l.includes("timed out") || l.includes("proxy")) {
    return t("home.cloneErrNetwork");
  }
  return e;
}

function onCloneProgress(e: Event) {
  const p = (e as CustomEvent).detail as TaskProgress;
  if (!p || p.taskId !== cloneTaskId.value) return;
  cloneProgress.value = p;
  if (p.text) {
    cloneLogs.value = [...cloneLogs.value.slice(-6), p.text];
  }
  if (p.done) {
    cloning.value = false;
    if (p.failed) {
      cloneErr.value = classifyCloneError(p.error ?? "");
      app.toast("error", t("home.cloneFailed"), cloneErr.value);
    } else if (p.phase === "done" || p.text?.includes("\\") || p.text?.includes("/")) {
      cloneDonePath.value = p.text;
      app.toast("success", t("home.cloneDone"), p.text);
      loadCloneHistory();
    } else {
      // 无路径的完成事件
      loadCloneHistory();
    }
    cloneProgress.value = null;
  }
}

async function openCloned() {
  if (!cloneDonePath.value) return;
  const [, err] = await repo.openRepo(cloneDonePath.value);
  if (err) app.toast("error", t("common.error"), err);
  resetCloneState();
}

function resetCloneState() {
  cloneUrl.value = "";
  cloneDir.value = "";
  cloneDirAuto.value = true;
  cloneDonePath.value = "";
  cloneErr.value = "";
  cloneProgress.value = null;
  cloneTaskId.value = "";
}

async function cancelClone() {
  if (cloneTaskId.value) {
    await B.CancelTask(cloneTaskId.value);
    cloning.value = false;
    cloneProgress.value = null;
  }
}

// ---------------------------------------------------------------- 打开/检测
const detecting = ref(false);
const detectResult = ref<DetectResult | null>(null);
const initBranch = ref("main");
const initUseGitignore = ref(true);

async function openFolderDialog() {
  const p = await B.SelectDirectory(t("home.openRepoTitle"));
  if (p) await detectAndShow(p);
}

async function detectAndShow(p: string) {
  detecting.value = true;
  detectResult.value = null;
  const [res] = await tryCall(() => B.DetectFolder(p));
  detecting.value = false;
  if (!res) return;
  if (res.isRepo && !res.inSubdir) {
    // 直接进入
    const [, err] = await repo.openRepo(res.path);
    if (err) app.toast("error", t("common.error"), err);
  } else {
    detectResult.value = res;
    initBranch.value = app.settings.defaultBranch || "main";
  }
}

async function openRepoRoot() {
  const r = detectResult.value;
  if (!r?.repoRoot) return;
  const [, err] = await repo.openRepo(r.repoRoot);
  if (err) app.toast("error", t("common.error"), err);
  detectResult.value = null;
}

async function doInit() {
  const r = detectResult.value;
  if (!r) return;
  const tpl = initUseGitignore.value ? "-" : "";
  const [ok, err] = await tryCall(() => B.InitRepo(r.path, initBranch.value, tpl));
  if (err) {
    app.toast("error", t("common.operationFailed"), err);
    return;
  }
  const [, err2] = await repo.openRepo(r.path);
  if (err2) {
    app.toast("error", t("common.error"), err2);
    return;
  }
  detectResult.value = null;
  app.toast("success", t("home.initDone"));
  // 下一步引导：绑定远程
  setTimeout(() => {
    window.dispatchEvent(new CustomEvent("gitool:guide", { detail: "bind-remote" }));
  }, 400);
}

// 拖拽文件夹
const dragging = ref(false);
function onDrop(e: DragEvent) {
  dragging.value = false;
  const files = e.dataTransfer?.files;
  if (files && files.length > 0) {
    const p = (files[0] as any).path || (files[0] as any).Path;
    if (p) detectAndShow(p);
  }
}

// ---------------------------------------------------------------- 最近仓库与克隆历史
const recents = ref<RepoRecord[]>([]);
const cloneHistory = ref<CloneRecord[]>([]);

async function loadRecents() {
  recents.value = (await B.GetRecentRepos()) ?? [];
}
async function loadCloneHistory() {
  cloneHistory.value = (await B.GetCloneHistory()) ?? [];
}

async function openRecent(p: string) {
  const [, err] = await repo.openRepo(p);
  if (err) {
    app.toast("error", t("common.error"), err);
  }
}

async function removeRecent(p: string) {
  const ok = await confirm({ title: t("home.removeRecord"), body: p, level: 1 });
  if (ok) {
    await B.RemoveRecentRepo(p);
    loadRecents();
  }
}

async function reclone(rec: CloneRecord) {
  cloneUrl.value = rec.url;
  cloneDir.value = "";
  cloneDirAuto.value = true;
  cloneParent.value = "";
  showAdvanced.value = rec.shallow;
  cloneShallow.value = rec.shallow;
}

async function removeCloneRecord(i: number) {
  const ok = await confirm({ title: t("home.removeRecord"), level: 1 });
  if (ok) {
    await B.RemoveCloneHistory(i);
    loadCloneHistory();
  }
}

async function openInExplorer(p: string) {
  await B.OpenInExplorer(p);
}

// ---------------------------------------------------------------- 认证（克隆下拉）
const creds = ref<CredentialInfo[]>([]);
async function loadCreds() {
  creds.value = (await B.GetCredentials()) ?? [];
}

onMounted(async () => {
  loadRecents();
  loadCloneHistory();
  loadCreds();
  // 克隆进度经 App.vue 统一分发的 DOM 事件（组件卸载自动清理，不影响 Wails 全局监听）
  window.addEventListener("gitool:task-progress", onCloneProgress);
  // 文件拖拽是 Wails 原生事件，仅本组件消费，On/Off 严格配对
  EventsOn("gitool:file-drop", onFileDrop);
});
onBeforeUnmount(() => {
  window.removeEventListener("gitool:task-progress", onCloneProgress);
  EventsOff("gitool:file-drop");
});

// 拖拽文件夹打开/检测（PRD 3.1，经 Wails 原生 file drop 通道）
function onFileDrop(paths: string[]) {
  if (paths && paths.length > 0) detectAndShow(paths[0]);
}
</script>

<template>
  <div
    class="home"
    @dragover.prevent="dragging = true"
    @dragleave="dragging = false"
    @drop.prevent="onDrop"
  >
    <div class="home-scroll">
      <div class="home-hero">
        <div class="hero-badge">
          <img src="../assets/logo.svg" class="hero-logo" draggable="false" />
        </div>
        <h1 class="hero-title">git<span class="brand-gradient">ool</span></h1>
        <p class="hero-sub">{{ t("common.tagline") }}</p>
      </div>

      <!-- 检测结果横幅 -->
      <div v-if="detecting" class="banner neutral fade-in">
        <span class="spin-dot"></span> {{ t("home.detectChecking") }}
      </div>
      <div v-else-if="detectResult" class="banner fade-in" :class="detectResult.isRepo ? 'success' : 'warning'">
        <template v-if="detectResult.isRepo">
          <FolderGit2 :size="16" />
          <div class="banner-body">
            <b>{{ t("home.detectInSubdir") }}</b>
            <span class="banner-sub">{{ detectResult.repoRoot }}</span>
          </div>
          <button class="btn primary small" @click="openRepoRoot">{{ t("home.openRepoRoot") }}</button>
        </template>
        <template v-else>
          <CircleSlash :size="16" />
          <div class="banner-body">
            <b>{{ t("home.detectNotRepo") }}</b>
            <span class="banner-sub">{{ detectResult.path }}</span>
          </div>
        </template>
      </div>

      <!-- 初始化面板 -->
      <div v-if="detectResult && !detectResult.isRepo" class="card init-card fade-in">
        <div class="init-head">
          <GitBranch :size="16" class="text-accent" />
          <b>{{ t("home.initTitle") }}</b>
          <span class="text-muted">{{ t("home.initDesc") }}</span>
        </div>
        <div class="init-form">
          <div class="field">
            <label>{{ t("home.initBranch") }}</label>
            <input class="input mono" v-model="initBranch" style="width: 200px" spellcheck="false" />
          </div>
          <label class="check-line">
            <input type="checkbox" v-model="initUseGitignore" />
            <span>{{ t("home.initGitignore") }}</span>
          </label>
          <button class="btn primary" @click="doInit">
            <GitBranch :size="14" /> {{ t("home.initBtn") }}
          </button>
        </div>
      </div>

      <!-- 克隆功能区 -->
      <div class="card clone-card fade-in">
        <div class="clone-head">
          <Download :size="15" class="text-accent" />
          <b>{{ t("home.cloneTitle") }}</b>
        </div>
        <p class="clone-desc">{{ t("home.cloneDesc") }}</p>
        <div class="clone-row">
          <input
            class="input clone-input mono"
            v-model="cloneUrl"
            :placeholder="t('home.clonePlaceholder')"
            spellcheck="false"
            @keydown.enter="urlLooksValid && doClone()"
          />
          <button class="btn primary clone-btn" :disabled="!urlLooksValid || cloning" @click="doClone">
            <Download :size="14" />
            {{ t("home.cloneBtn") }}
          </button>
        </div>
        <div class="clone-links">
          <button class="link-btn" @click="showAdvanced = !showAdvanced">
            {{ t("home.cloneAdvanced") }}
            <ChevronDown v-if="!showAdvanced" :size="13" />
            <ChevronUp v-else :size="13" />
          </button>
          <span class="drag-hint">· {{ t("home.dragHint") }}</span>
        </div>

        <div v-if="showAdvanced" class="adv-grid">
          <div class="adv-item">
            <label>{{ t("home.cloneDirName") }}</label>
            <input class="input" v-model="cloneDir" spellcheck="false" @input="onDirManual" />
          </div>
          <div class="adv-item">
            <label>{{ t("home.cloneParent") }}</label>
            <div class="adv-path">
              <input class="input" v-model="cloneParent" :placeholder="t('home.cloneParentPlaceholder')" readonly @click="pickParent" />
              <button class="btn small" @click="pickParent">{{ t("common.browse") }}</button>
            </div>
          </div>
          <div class="adv-item">
            <label>{{ t("home.cloneBranch") }}</label>
            <input class="input mono" v-model="cloneBranch" :placeholder="t('home.cloneBranchAll')" spellcheck="false" />
          </div>
          <div class="adv-item">
            <label>{{ t("home.cloneCred") }}</label>
            <select class="input" v-model="cloneCred">
              <option value="">{{ t("home.cloneCredDefault") }}</option>
              <option v-for="c in creds" :key="c.id" :value="c.id">{{ c.username }} · {{ c.host }}</option>
            </select>
          </div>
          <div class="adv-item adv-wide">
            <label class="check-line">
              <input type="checkbox" v-model="cloneShallow" />
              <span>{{ t("home.cloneShallow") }}</span>
            </label>
          </div>
        </div>

        <!-- 克隆进度 -->
        <div v-if="cloning" class="clone-progress">
          <div class="cp-row">
            <span class="spin-dot"></span>
            <span class="cp-text">{{ cloneProgress?.text || t("home.cloning") }}</span>
            <button class="btn small danger" @click="cancelClone">{{ t("home.cloneCancel") }}</button>
          </div>
          <div class="cp-bar" v-if="cloneProgress && cloneProgress.pct >= 0">
            <div class="cp-fill" :style="{ width: cloneProgress.pct + '%' }"></div>
          </div>
          <div class="cp-logs mono" v-if="cloneLogs.length">
            <div v-for="(l, i) in cloneLogs" :key="i">{{ l }}</div>
          </div>
        </div>

        <!-- 克隆完成 -->
        <div v-else-if="cloneDonePath" class="clone-done">
          <span class="text-success">✓ {{ t("home.cloneDone") }}</span>
          <span class="clone-path mono">{{ cloneDonePath }}</span>
          <button class="btn primary small" @click="openCloned">
            {{ t("home.cloneOpenNow") }} <ArrowRight :size="13" />
          </button>
        </div>

        <!-- 克隆失败 -->
        <div v-else-if="cloneErr" class="clone-err">
          <X :size="14" class="text-danger" />
          <span class="selectable">{{ cloneErr }}</span>
        </div>
      </div>

      <!-- 打开文件夹按钮 -->
      <button class="btn open-folder-btn fade-in" @click="openFolderDialog">
        <FolderOpen :size="15" />
        {{ t("common.openFolder") }}
      </button>

      <!-- 列表区 -->
      <div class="lists">
        <div class="card list-card">
          <div class="list-head">
            <Clock :size="14" />
            <b>{{ t("home.recentRepos") }}</b>
          </div>
          <div v-if="recents.length === 0" class="empty-state small">{{ t("home.noRecent") }}</div>
          <div v-else class="list-body">
            <div v-for="r in recents" :key="r.path" class="row-item recent-row">
              <FolderGit2 :size="14" class="text-faint" />
              <div class="flex-1 min0" @click="openRecent(r.path)">
                <div class="recent-name ellipsis">{{ r.name }}</div>
                <div class="recent-path ellipsis mono">{{ r.path }}</div>
              </div>
              <span class="text-faint" style="font-size: 11px">{{ relTime(r.lastOpened) }}</span>
              <button class="icon-btn" :title="t('workbench.openExplorer')" @click="openInExplorer(r.path)">
                <FolderOpen :size="13" />
              </button>
              <button class="icon-btn danger" :title="t('home.removeRecord')" @click="removeRecent(r.path)">
                <Trash2 :size="13" />
              </button>
            </div>
          </div>
        </div>

        <div class="card list-card">
          <div class="list-head">
            <Link2 :size="14" />
            <b>{{ t("home.cloneHistory") }}</b>
          </div>
          <div v-if="cloneHistory.length === 0" class="empty-state small">{{ t("home.noCloneHistory") }}</div>
          <div v-else class="list-body">
            <div v-for="(c, i) in cloneHistory" :key="c.path + c.when" class="row-item recent-row">
              <Download :size="14" class="text-faint" />
              <div class="flex-1 min0" @click="copyText(c.url)">
                <div class="recent-name ellipsis mono">{{ c.url }}</div>
                <div class="recent-path ellipsis mono">{{ c.path }}</div>
              </div>
              <span class="badge neutral" v-if="c.shallow">shallow</span>
              <span class="text-faint" style="font-size: 11px">{{ relTime(c.when) }}</span>
              <button class="icon-btn" :title="t('home.reclone')" @click="reclone(c)">
                <Play :size="13" />
              </button>
              <button class="icon-btn" :title="t('common.open')" @click="detectAndShow(c.path)">
                <FolderOpen :size="13" />
              </button>
              <button class="icon-btn danger" :title="t('home.removeRecord')" @click="removeCloneRecord(i)">
                <Trash2 :size="13" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.home {
  height: 100%;
  overflow: hidden;
  position: relative;
}
.home-scroll {
  height: 100%;
  overflow-y: auto;
  padding: 28px 0 40px;
}
.home-hero {
  text-align: center;
  margin-bottom: 22px;
}
.hero-badge { display: flex; justify-content: center; }
.hero-logo { width: 64px; height: 64px; border-radius: 14px; }
.hero-title { font-size: 26px; font-weight: 700; margin: 12px 0 4px; letter-spacing: 0.01em; }
.hero-sub { color: var(--text-faint); font-size: 12.5px; margin: 0; }

.banner {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 auto 14px;
  max-width: 720px;
  padding: 10px 14px;
  border-radius: 10px;
  font-size: 12.5px;
}
.banner.success { background: var(--success-soft); color: var(--success); }
.banner.warning { background: var(--warning-soft); color: var(--warning); }
.banner.neutral { background: var(--surface-2); color: var(--text-muted); }
.banner-body { flex: 1; display: flex; flex-direction: column; min-width: 0; }
.banner-sub {
  font-size: 11px;
  color: var(--text-faint);
  font-family: var(--mono);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.init-card {
  max-width: 720px;
  margin: 0 auto 14px;
  padding: 16px;
}
.init-head { display: flex; align-items: center; gap: 8px; font-size: 13px; }
.init-head .text-muted { font-size: 12px; margin-left: 4px; }
.init-form { display: flex; align-items: center; gap: 16px; margin-top: 14px; flex-wrap: wrap; }
.field { display: flex; align-items: center; gap: 8px; }
.field label { font-size: 12px; color: var(--text-muted); }
.check-line { display: flex; align-items: center; gap: 6px; font-size: 12px; color: var(--text-muted); cursor: pointer; }
.check-line input { accent-color: var(--accent); }

.clone-card {
  max-width: 720px;
  margin: 0 auto;
  padding: 20px;
}
.clone-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.clone-desc { color: var(--text-muted); font-size: 12px; margin: 8px 0 12px; }
.clone-row { display: flex; gap: 8px; }
.clone-input { flex: 1; height: 34px; font-size: 12.5px; }
.clone-btn { height: 34px; padding: 0 18px; font-weight: 600; }
.clone-links {
  display: flex; align-items: center; gap: 8px;
  margin-top: 10px;
}
.link-btn {
  display: inline-flex; align-items: center; gap: 4px;
  background: none; border: none; color: var(--accent);
  font-size: 12px; cursor: pointer; padding: 2px 0;
}
.link-btn:hover { text-decoration: underline; }
.drag-hint { color: var(--text-faint); font-size: 11.5px; }

.adv-grid {
  margin-top: 14px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  padding-top: 14px;
  border-top: 1px dashed var(--border);
}
.adv-item label { display: block; font-size: 11.5px; color: var(--text-muted); margin-bottom: 5px; }
.adv-wide { grid-column: span 2; }
.adv-path { display: flex; gap: 6px; }
.adv-path .input { cursor: pointer; }

.clone-progress {
  margin-top: 14px;
  padding: 12px;
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.cp-row { display: flex; align-items: center; gap: 10px; }
.cp-text { flex: 1; font-size: 12px; color: var(--text-muted); font-family: var(--mono); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cp-bar {
  margin-top: 10px;
  height: 5px;
  border-radius: 3px;
  background: var(--surface-3);
  overflow: hidden;
}
.cp-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--accent), var(--cyan));
  border-radius: 3px;
  transition: width 0.3s ease;
}
.cp-logs {
  margin-top: 10px;
  font-size: 10.5px;
  color: var(--text-faint);
  max-height: 90px;
  overflow: hidden;
  line-height: 1.7;
}
.clone-done {
  margin-top: 14px;
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12.5px;
  background: var(--success-soft);
  border-radius: 10px;
  padding: 10px 14px;
}
.clone-path { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 11.5px; color: var(--text-muted); }
.clone-err {
  margin-top: 14px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-size: 12px;
  color: var(--danger);
  background: var(--danger-soft);
  border-radius: 10px;
  padding: 10px 14px;
  line-height: 1.5;
}

.open-folder-btn {
  display: flex;
  margin: 14px auto 0;
  height: 34px;
  padding: 0 22px;
}

.lists {
  max-width: 720px;
  margin: 20px auto 0;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
  align-items: start;
}
.list-card { padding: 14px; }
.list-head {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border);
}
.list-body { margin-top: 6px; max-height: 260px; overflow-y: auto; }
.recent-row { padding: 0 6px; }
.min0 { min-width: 0; }
.recent-name { font-size: 12.5px; font-weight: 500; }
.recent-path { font-size: 10.5px; color: var(--text-faint); margin-top: 1px; }
.icon-btn {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  padding: 4px;
  border-radius: 5px;
  display: inline-flex;
}
.icon-btn:hover { color: var(--text); background: var(--surface-3); }
.icon-btn.danger:hover { color: var(--danger); }
.empty-state.small { padding: 24px 10px; font-size: 12px; }

.spin-dot {
  width: 12px; height: 12px;
  border: 2px solid var(--accent);
  border-top-color: transparent;
  border-radius: 50%;
  display: inline-block;
  animation: spin 0.8s linear infinite;
  flex-shrink: 0;
}
</style>
