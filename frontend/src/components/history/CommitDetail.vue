<script setup lang="ts">
// 提交详情面板：元信息 + 变更文件 + 单文件 Diff（PRD 3.11）
import { ref, watch, computed } from "vue";
import { useI18n } from "vue-i18n";
import { Copy, FileCode, Eye, Download } from "lucide-vue-next";
import B, { tryCall, type CommitDetail as CDetail, type DiffResult } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { fullTime, copyText } from "../../lib/format";
import { confirm } from "../../lib/confirm";
import DiffViewer from "../changes/DiffViewer.vue";

const props = defineProps<{ hash: string }>();
const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const detail = ref<CDetail | null>(null);
const loading = ref(false);
const selectedFile = ref("");
const fileDiff = ref<DiffResult | null>(null);
const fileLoading = ref(false);

watch(
  () => props.hash,
  async (h) => {
    if (!h) return;
    loading.value = true;
    selectedFile.value = "";
    fileDiff.value = null;
    const [d] = await tryCall(() => B.GetCommitDetail(h));
    loading.value = false;
    detail.value = d;
    if (d?.files.length) {
      selectedFile.value = d.files[0].path;
    }
  },
  { immediate: true }
);

watch(selectedFile, async (f) => {
  if (!f || !detail.value) return;
  fileLoading.value = true;
  const [res] = await tryCall(() => B.GetDiff("commits", f, props.hash + "~1", props.hash));
  fileLoading.value = false;
  fileDiff.value = res;
});

const statusColor = (s: string) => {
  switch (s[0]) {
    case "A": return "var(--success)";
    case "D": return "var(--danger)";
    case "R": case "C": return "var(--accent)";
    case "U": return "var(--danger)";
    default: return "var(--warning)";
  }
};

async function doCopy(text: string) {
  if (await copyText(text)) app.toast("success", t("common.copied"));
}

async function checkoutCommit() {
  const ok = await confirm({
    title: t("history.checkoutHere"),
    body: t("history.checkoutDetachedWarn"),
    level: 1,
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.CheckoutRef(props.hash));
  if (err) app.toast("error", t("common.error"), err);
  else repo.refreshAll();
}

async function viewBlame(path: string) {
  ui.blame = { path, ref: props.hash };
}
</script>

<template>
  <div class="commit-detail" v-if="detail">
    <div class="cd-head">
      <div class="cd-subject">{{ detail.commit.subject }}</div>
      <div class="cd-meta">
        <span class="cd-avatar">{{ detail.commit.author.slice(0, 1).toUpperCase() }}</span>
        <span class="cd-author">{{ detail.commit.author }}</span>
        <span class="text-faint">&lt;{{ detail.commit.email }}&gt;</span>
        <span class="text-faint">·</span>
        <span class="text-faint">{{ fullTime(detail.commit.date) }}</span>
      </div>
      <div class="cd-badges">
        <button class="hash-chip mono" @click="doCopy(detail.commit.hash)" :title="t('history.copyHash')">
          {{ detail.commit.short }} <Copy :size="10" />
        </button>
        <span class="badge success" v-if="detail.pushed">{{ t("history.pushedTag") }}</span>
        <span class="badge neutral" v-else>{{ t("history.notPushedTag") }}</span>
        <span v-for="r in detail.commit.refs ? detail.commit.refs.split(', ') : []" :key="r" class="ref-chip mono">{{ r }}</span>
      </div>
      <div class="cd-actions">
        <button class="btn small" @click="checkoutCommit" v-if="!detail.commit.refs || !detail.commit.refs.includes('HEAD')">
          <Download :size="12" /> {{ t("history.checkoutHere") }}
        </button>
        <button class="btn small" @click="doCopy(detail.commit.body || detail.commit.subject)">
          <Copy :size="12" /> {{ t("common.copy") }}
        </button>
      </div>
    </div>

    <div class="cd-parent text-faint" v-if="detail.commit.parents.length">
      {{ t("history.detailParent") }}:
      <span class="mono">{{ detail.commit.parents.map((p) => p.slice(0, 8)).join(", ") }}</span>
    </div>

    <div class="cd-files-head">
      <b>{{ t("history.detailFiles") }}</b>
      <span class="badge success">+{{ detail.totalAdd }}</span>
      <span class="badge danger">-{{ detail.totalDel }}</span>
    </div>
    <div class="cd-file-list">
      <div
        v-for="f in detail.files"
        :key="f.path"
        class="cd-file-row"
        :class="{ active: selectedFile === f.path }"
        @click="selectedFile = f.path"
      >
        <FileCode :size="12" class="text-faint" />
        <span class="ellipsis mono cd-fname">{{ f.oldPath && f.oldPath !== f.path ? f.oldPath + " → " : "" }}{{ f.path }}</span>
        <span class="cd-fstat" :style="{ color: statusColor(f.status) }">{{ f.status }}</span>
        <span class="cd-fadd">+{{ f.additions >= 0 ? f.additions : "bin" }}</span>
        <span class="cd-fdel">-{{ f.deletions >= 0 ? f.deletions : "bin" }}</span>
        <button class="blame-btn" :title="t('history.viewBlame')" @click.stop="viewBlame(f.path)">
          <Eye :size="12" />
        </button>
      </div>
    </div>

    <div class="cd-diff">
      <div v-if="fileLoading" class="loading-pad">{{ t("common.loading") }}</div>
      <DiffViewer
        v-else-if="fileDiff && selectedFile"
        :file="fileDiff.files[0] ?? { path: selectedFile, status: 'M', isBinary: false, adds: 0, dels: 0, hunks: [], tooLarge: false }"
        source="compare"
        :key="selectedFile + props.hash"
      />
    </div>
  </div>
  <div v-else-if="loading" class="loading-pad">{{ t("common.loading") }}</div>
</template>

<style scoped>
.commit-detail { padding: 0 0 20px; }
.cd-head { padding: 14px 16px 10px; border-bottom: 1px solid var(--border); }
.cd-subject { font-size: 14px; font-weight: 600; line-height: 1.5; word-break: break-word; }
.cd-meta { display: flex; align-items: center; gap: 7px; margin-top: 8px; font-size: 12px; color: var(--text-muted); flex-wrap: wrap; }
.cd-avatar {
  width: 22px; height: 22px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--accent), var(--cyan));
  color: #fff;
  display: flex; align-items: center; justify-content: center;
  font-size: 11px; font-weight: 700;
  flex-shrink: 0;
}
.cd-badges { display: flex; align-items: center; gap: 6px; margin-top: 8px; flex-wrap: wrap; }
.hash-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: var(--surface-3);
  border: none;
  border-radius: 6px;
  padding: 2px 8px;
  font-size: 11px;
  color: var(--text-muted);
  cursor: pointer;
  font-family: var(--mono);
}
.hash-chip:hover { color: var(--text); }
.ref-chip {
  font-size: 9.5px;
  background: var(--accent-soft);
  color: var(--accent);
  padding: 1px 7px;
  border-radius: 999px;
}
.cd-actions { margin-top: 10px; display: flex; gap: 6px; }
.cd-parent { padding: 8px 16px; font-size: 11px; border-bottom: 1px solid var(--border); }
.cd-files-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px 6px;
  font-size: 12px;
}
.cd-file-list { padding: 0 8px; }
.cd-file-row {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 28px;
  padding: 0 8px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 11.5px;
  color: var(--text-muted);
}
.cd-file-row:hover { background: var(--surface-2); }
.cd-file-row.active { background: var(--accent-soft); color: var(--text); }
.cd-fname { flex: 1; min-width: 0; font-size: 11px; }
.cd-fstat { font-weight: 700; font-size: 10px; }
.cd-fadd { color: var(--success); font-size: 10px; font-family: var(--mono); }
.cd-fdel { color: var(--danger); font-size: 10px; font-family: var(--mono); }
.blame-btn {
  display: inline-flex;
  padding: 3px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  opacity: 0;
}
.cd-file-row:hover .blame-btn { opacity: 1; }
.blame-btn:hover { color: var(--accent); background: var(--surface-3); }
.cd-diff { border-top: 1px solid var(--border); margin-top: 6px; }
.loading-pad { padding: 30px; text-align: center; color: var(--text-faint); font-size: 12px; }
</style>
