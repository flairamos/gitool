<script setup lang="ts">
// 远程管理选项卡（PRD 3.6）
import { ref, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import {
  Cloud, Plus, Pencil, RefreshCw, Trash2, Eraser, Star, FolderOpen, Link2, GitBranch,
} from "lucide-vue-next";
import B, { tryCall, type RemoteInfo, type PrunePreviewEntry } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { relTime, fullTime } from "../../lib/format";
import { confirm } from "../../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const remotes = ref<RemoteInfo[]>([]);
const loading = ref(false);
const prunePreview = ref<{ open: boolean; remote: string; entries: PrunePreviewEntry[] }>({
  open: false, remote: "", entries: [],
});

async function load() {
  loading.value = true;
  const [rs] = await tryCall(() => B.GetRemotes());
  remotes.value = rs ?? [];
  loading.value = false;
}
onMounted(load);

async function fetchNow(name: string) {
  const [, err] = await tryCall(() => B.Fetch(name, false));
  if (err) app.toast("error", t("task.fetch"), err);
  else {
    app.toast("success", `${t("task.fetch")} ✓`);
    await load();
    await repo.refreshAll();
  }
}

async function prunePreviewOpen(name: string) {
  const [entries, err] = await tryCall(() => B.PrunePreview(name));
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  prunePreview.value = { open: true, remote: name, entries: entries ?? [] };
}

async function pruneRun() {
  const name = prunePreview.value.remote;
  const [, err] = await tryCall(() => B.PruneRemote(name));
  prunePreview.value = { open: false, remote: "", entries: [] };
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("remotes.pruneDone"));
    await load();
    await repo.refreshAll();
  }
}

async function removeRemote(r: RemoteInfo) {
  const ok = await confirm({
    title: t("remotes.removeWarnTitle", { name: r.name }),
    body: t("remotes.removeWarnBody"),
    level: 2,
    confirmWord: r.name,
    confirmText: t("remotes.remove"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.RemoveRemote(r.name));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("remotes.remoteRemoved"));
    await load();
    await repo.refreshAll();
  }
}

function openEdit(r: RemoteInfo) {
  ui.remoteDialog = { open: true, editName: r.name, url: r.fetchUrl };
}
function openAdd() {
  ui.remoteDialog = { open: true, editName: "", url: "" };
}

function protoBadge(p: string) {
  if (p === "https") return { cls: "success", label: "HTTPS" };
  if (p === "ssh") return { cls: "accent", label: "SSH" };
  if (p === "http") return { cls: "danger", label: "HTTP!" };
  return { cls: "neutral", label: p.toUpperCase() };
}

const rowMenu = ref<{ show: boolean; x: number; y: number; r: RemoteInfo | null }>({ show: false, x: 0, y: 0, r: null });
const rowMenuOpts = [
  { label: t("remotes.fetchNow"), key: "fetch", icon: () => h(RefreshCw, { size: 13 }) },
  { label: t("remotes.edit"), key: "edit", icon: () => h(Pencil, { size: 13 }) },
  { label: t("remotes.prune"), key: "prune", icon: () => h(Eraser, { size: 13 }) },
  { type: "divider", key: "d" },
  { label: t("remotes.remove"), key: "remove", icon: () => h(Trash2, { size: 13 }), props: { style: "color: var(--danger)" } },
];

import { h } from "vue";

async function onRowMenu(key: string) {
  const r = rowMenu.value.r;
  if (!r) return;
  switch (key) {
    case "fetch": fetchNow(r.name); break;
    case "edit": openEdit(r); break;
    case "prune": prunePreviewOpen(r.name); break;
    case "remove": removeRemote(r); break;
  }
}
</script>

<template>
  <div class="remotes-tab">
    <div class="rt-head">
      <div class="rt-title">
        <Cloud :size="15" class="text-accent" />
        <b>{{ t("remotes.title") }}</b>
        <span class="badge neutral" v-if="remotes.length">{{ remotes.length }}</span>
      </div>
      <div class="flex-1"></div>
      <button class="btn primary" @click="openAdd">
        <Plus :size="14" /> {{ t("remotes.add") }}
      </button>
    </div>

    <div class="rt-body">
      <div v-if="remotes.length === 0" class="empty-state flex-1">
        <Link2 :size="36" class="icon" />
        <div class="es-title">{{ t("remotes.noRemoteTabHint") }}</div>
        <button class="btn primary" style="margin-top: 8px" @click="openAdd">
          <Plus :size="13" /> {{ t("remotes.add") }}
        </button>
      </div>

      <div v-else class="remote-table">
        <div v-for="r in remotes" :key="r.name" class="remote-row"
          @contextmenu.prevent="rowMenu = { show: true, x: $event.clientX, y: $event.clientY, r }"
        >
          <div class="rr-main">
            <div class="rr-name-line">
              <span class="rr-name mono">{{ r.name }}</span>
              <span class="badge" :class="protoBadge(r.protocol).cls">{{ protoBadge(r.protocol).label }}</span>
              <span class="badge accent" v-if="r.name === 'origin'">{{ t("remotes.isDefault") }}</span>
            </div>
            <div class="rr-url mono ellipsis" @click="B.OpenURL(r.fetchUrl)" :title="r.fetchUrl">{{ r.fetchUrl }}</div>
          </div>
          <div class="rr-meta">
            <span class="text-faint" style="font-size: 11px">
              {{ t("remotes.lastSync") }}: {{ r.lastSync ? relTime(r.lastSync) : t("common.never") }}
            </span>
          </div>
          <div class="rr-actions">
            <button class="btn small" @click="fetchNow(r.name)">
              <RefreshCw :size="12" /> {{ t("remotes.fetchNow") }}
            </button>
            <button class="btn small" @click="prunePreviewOpen(r.name)">
              <Eraser :size="12" /> {{ t("remotes.prune") }}
            </button>
            <button class="btn small ghost" @click="openEdit(r)"><Pencil :size="12" /></button>
            <button class="btn small ghost danger" @click="removeRemote(r)"><Trash2 :size="12" /></button>
          </div>
        </div>
      </div>
    </div>

    <!-- prune 预览 -->
    <div v-if="prunePreview.open" class="prune-mask" @click.self="prunePreview.open = false">
      <div class="prune-card">
        <div class="dlg-head">
          <Eraser :size="15" class="text-accent" />
          <b>{{ t("remotes.prunePreview") }}</b>
          <span class="mono text-faint">{{ prunePreview.remote }}</span>
        </div>
        <div class="prune-list" v-if="prunePreview.entries.length > 0">
          <div v-for="e in prunePreview.entries" :key="e.branch" class="prune-row mono">
            <GitBranch :size="12" class="text-danger" />
            {{ e.branch }}
          </div>
        </div>
        <div v-else class="empty-state">{{ t("remotes.prunePreviewEmpty") }}</div>
        <div class="dlg-actions">
          <button class="btn" @click="prunePreview.open = false">{{ t("common.cancel") }}</button>
          <button class="btn primary" :disabled="prunePreview.entries.length === 0" @click="pruneRun">
            {{ t("remotes.pruneRun") }}
          </button>
        </div>
      </div>
    </div>

    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="rowMenu.x"
      :y="rowMenu.y"
      :options="rowMenuOpts"
      :show="rowMenu.show"
      :on-clickoutside="() => (rowMenu.show = false)"
      @select="(k: string) => { rowMenu.show = false; onRowMenu(k) }"
      size="small"
    />
  </div>
</template>

<style scoped>
.remotes-tab {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.rt-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.rt-title { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.rt-body { flex: 1; overflow-y: auto; padding: 14px; display: flex; flex-direction: column; }
.remote-table { display: flex; flex-direction: column; gap: 10px; max-width: 900px; }
.remote-row {
  display: flex;
  align-items: center;
  gap: 14px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 14px 16px;
}
.rr-main { flex: 1; min-width: 0; }
.rr-name-line { display: flex; align-items: center; gap: 8px; }
.rr-name { font-weight: 700; font-size: 13px; }
.rr-url {
  margin-top: 5px;
  font-size: 11.5px;
  color: var(--text-muted);
  cursor: pointer;
}
.rr-url:hover { color: var(--accent); }
.rr-meta { flex-shrink: 0; }
.rr-actions { display: flex; gap: 6px; flex-shrink: 0; }
.btn.small.danger { color: var(--danger); }
.btn.small.danger:hover { background: var(--danger-soft); border-color: rgba(244, 105, 110, 0.4); }

.prune-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.45);
  z-index: 1400;
  display: flex;
  align-items: center;
  justify-content: center;
}
.prune-card {
  width: 480px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 20px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.prune-list {
  margin-top: 14px;
  max-height: 260px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.prune-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background: var(--bg-soft);
  border-radius: 7px;
  font-size: 12px;
}
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 16px; }
.es-title { font-size: 13px; color: var(--text-muted); }
</style>
