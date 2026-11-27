<script setup lang="ts">
// 历史选项卡：拓扑图 + 提交列表 + 筛选 + 详情面板（PRD 3.11 / 3.14）
import { ref, computed, watch, onMounted, onBeforeUnmount, h } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import {
  Search, RotateCcw, GitBranch, Copy, GitCompareArrows, Undo2,
  Download, ArchiveRestore, Clock, ChevronDown, ChevronRight, X,
} from "lucide-vue-next";
import B, { tryCall, type Commit, type GitVersion } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";
import { computeGraph, type GraphRow } from "../../lib/gitgraph";
import { relTime, fullTime, copyText } from "../../lib/format";
import { confirm } from "../../lib/confirm";
import CommitDetail from "./CommitDetail.vue";
import ReflogPanel from "./ReflogPanel.vue";
import DiffViewer from "../changes/DiffViewer.vue";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

// ---------------------------------------------------------------- 筛选
const keyword = ref("");
const author = ref("");
const branch = ref("");
const since = ref("");
const until = ref("");
const showDateFilter = ref(false);

const ROW_H = 44;
const PAGE = 200;
const commits = ref<Commit[]>([]);
const loading = ref(false);
const done = ref(false);
const graph = computed<GraphRow[]>(() => computeGraph(commits.value));
const maxLane = computed(() => Math.max(1, ...graph.value.map((r) => r.lane)) + 1);

async function loadPage(reset = false) {
  if (loading.value) return;
  loading.value = true;
  const skip = reset ? 0 : commits.value.length;
  const [cs, err] = await tryCall(() =>
    B.GetCommitLog(PAGE, skip, branch.value, author.value, keyword.value, since.value, until.value)
  );
  loading.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  if (reset) commits.value = [];
  commits.value = commits.value.concat(cs ?? []);
  if (!cs || cs.length < PAGE) done.value = true;
}

let filterTimer: any = null;
function onFilterInput() {
  clearTimeout(filterTimer);
  filterTimer = setTimeout(() => {
    done.value = false;
    loadPage(true);
  }, 300);
}

watch([author, branch], () => onFilterInput());

// 浅克隆补全历史（PRD 3.5）
async function doUnshallow() {
  const [, err] = await tryCall(() => B.Unshallow());
  if (err) { app.toast("error", t("common.error"), err); return; }
  app.toast("success", t("history.unshallowBtn"));
  await repo.refreshAll();
  onFilterInput();
}

function onListScroll(e: Event) {
  const el = e.target as HTMLElement;
  if (done.value || loading.value) return;
  if (el.scrollTop + el.clientHeight >= el.scrollHeight - 200) {
    loadPage(false);
  }
}

// 监听仓库刷新
function onRepoUpdated() {
  done.value = false;
  loadPage(true);
}
onMounted(() => {
  loadPage(true);
  window.addEventListener("gitool:repo-updated", onRepoUpdated);
});
onBeforeUnmount(() => {
  window.removeEventListener("gitool:repo-updated", onRepoUpdated);
});

// ---------------------------------------------------------------- 选择与详情
const selectedHash = ref("");
const detailHash = ref("");
watch(selectedHash, (h) => {
  if (h) detailHash.value = h;
});

// ---------------------------------------------------------------- 右键菜单
const menu = ref<{ show: boolean; x: number; y: number; c: Commit | null }>({
  show: false, x: 0, y: 0, c: null,
});
const menuOpts = computed(() => {
  const c = menu.value.c;
  if (!c) return [];
  const opts: any[] = [];
  if (ui.compareBase && ui.compareBase !== c.hash) {
    opts.push({ label: t("history.compareSelected"), key: "cmpBase", icon: () => h(GitCompareArrows, { size: 13 }) });
  }
  opts.push({ label: t("history.selectForCompare"), key: "selBase", icon: () => h(GitCompareArrows, { size: 13 }) });
  if (c.parents.length > 0) {
    opts.push({ label: t("history.compareWithPrev"), key: "cmpPrev" });
    opts.push({ label: t("history.compareWithWorktree"), key: "cmpWorktree" });
  }
  opts.push({ type: "divider", key: "d1" });
  opts.push({ label: t("history.branchHere"), key: "branch", icon: () => h(GitBranch, { size: 13 }) });
  opts.push({ label: t("history.checkoutHere"), key: "checkout", icon: () => h(Download, { size: 13 }) });
  opts.push({ type: "divider", key: "d2" });
  opts.push({
    label: t("history.softReset"),
    key: "softReset",
    icon: () => h(Undo2, { size: 13 }),
  });
  opts.push({ label: t("history.revert"), key: "revert" });
  opts.push({ type: "divider", key: "d3" });
  opts.push({ label: t("history.copyHash"), key: "copy", icon: () => h(Copy, { size: 13 }) });
  return opts;
});

async function onMenu(key: string) {
  const c = menu.value.c;
  if (!c) return;
  switch (key) {
    case "selBase":
      ui.compareBase = c.hash;
      app.toast("info", t("history.comparePickBase", { a: c.short }));
      break;
    case "cmpBase":
      ui.compareBase && (await openCompare(ui.compareBase, c.hash));
      break;
    case "cmpPrev":
      if (c.parents[0]) openCompare(c.hash, c.parents[0]);
      break;
    case "cmpWorktree":
      openCompare(c.hash, "__worktree__");
      break;
    case "branch":
      ui.openNewBranch(c.hash);
      break;
    case "checkout": {
      const ok = await confirm({
        title: t("history.checkoutHere"),
        body: t("history.checkoutDetachedWarn"),
        level: 1,
        confirmText: t("common.confirm"),
      });
      if (!ok) return;
      const [, err] = await tryCall(() => B.CheckoutRef(c.hash));
      if (err) app.toast("error", t("common.error"), err);
      else repo.refreshAll();
      break;
    }
    case "softReset": {
      // 受影响提交数
      const after = commits.value.findIndex((x) => x.hash === c.hash);
      const n = after >= 0 ? after : commits.value.indexOf(c);
      const ok = await confirm({
        title: t("history.softReset"),
        body: t("history.softResetDesc", { n }),
        level: 1,
        confirmText: t("common.confirm"),
      });
      if (!ok) return;
      const [, err] = await tryCall(() => B.SoftResetTo(c.hash));
      if (err) app.toast("error", t("common.error"), err);
      else {
        app.toast("success", t("history.softReset") + " ✓");
        ui.tab = "changes";
        repo.refreshAll();
        window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
      }
      break;
    }
    case "revert": {
      const ok = await confirm({
        title: t("history.revert"),
        body: `${c.short} ${c.subject}`,
        level: 1,
        confirmText: t("common.confirm"),
      });
      if (!ok) return;
      const [, err] = await tryCall(() => B.RevertCommit(c.hash));
      if (err) app.toast("error", t("common.error"), err);
      else {
        app.toast("success", t("history.revertDone"));
        repo.refreshAll();
        window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
      }
      break;
    }
    case "copy":
      if (await copyText(c.hash)) app.toast("success", t("common.copied"));
      break;
  }
}

// 比较覆盖层
const compareState = ref<{ open: boolean; a: string; b: string }>({ open: false, a: "", b: "" });
async function openCompare(a: string, b: string) {
  compareState.value = { open: true, a, b };
}

const compareDiff = ref<any>(null);
const compareLoading = ref(false);
watch(
  () => compareState.value.open,
  async (v) => {
    if (!v) return;
    compareLoading.value = true;
    const b = compareState.value.b === "__worktree__" ? "" : compareState.value.b;
    const mode = compareState.value.b === "__worktree__" ? "commit-worktree" : "commits";
    const [res] = await tryCall(() => B.GetDiff(mode, "", compareState.value.a, b));
    compareLoading.value = false;
    compareDiff.value = res;
  }
);

function refsOf(c: Commit): string[] {
  if (!c.refs) return [];
  return c.refs.split(",").map((s) => s.trim()).filter(Boolean);
}
function isHead(c: Commit) {
  return refsOf(c).some((r) => r.startsWith("HEAD"));
}
function refBadges(c: Commit) {
  return refsOf(c).map((r) => r.replace("HEAD -> ", "")).slice(0, 4);
}
</script>

<template>
  <div class="history-tab">
    <!-- 筛选栏 -->
    <div class="filter-bar">
      <div class="search-box">
        <Search :size="13" />
        <input
          class="input search-input"
          v-model="keyword"
          :placeholder="t('history.filterPlaceholder')"
          @input="onFilterInput"
          spellcheck="false"
        />
        <button v-if="keyword" class="clear-btn" @click="keyword = ''; onFilterInput()">
          <X :size="12" />
        </button>
      </div>
      <select class="input author-select" v-model="author">
        <option value="">{{ t("history.filterAuthor") }}: {{ t("common.all") }}</option>
        <option v-for="a in [...new Set(commits.map((c) => c.author))]" :key="a" :value="a">{{ a }}</option>
      </select>
      <select class="input branch-select" v-model="branch">
        <option value="">{{ t("history.filterAllBranches") }}</option>
        <option v-for="b in repo.localBranches" :key="b.name" :value="b.name">{{ b.name }}</option>
        <option v-for="rb in repo.remoteBranches" :key="rb.name" :value="rb.name">{{ rb.name }}</option>
      </select>
      <button class="icon-mini" :class="{ active: showDateFilter }" @click="showDateFilter = !showDateFilter" :title="t('history.dateRange')">
        <Clock :size="13" />
      </button>
      <button class="icon-mini" @click="ui.reflogOpen = !ui.reflogOpen" :title="t('history.reflogTitle')">
        <ArchiveRestore :size="13" />
      </button>
      <span class="filter-count text-faint">{{ t("history.commitsCount", { n: commits.length }) }}</span>
    </div>
    <div v-if="showDateFilter" class="date-filter">
      <label>{{ t("history.dateSince") }}</label>
      <input type="date" class="input" v-model="since" @change="onFilterInput" />
      <label>{{ t("history.dateUntil") }}</label>
      <input type="date" class="input" v-model="until" @change="onFilterInput" />
      <button class="btn small ghost" @click="since = until = ''; onFilterInput()">
        <RotateCcw :size="12" /> {{ t("common.refresh") }}
      </button>
    </div>

    <!-- 浅克隆补全历史引导（PRD 3.5） -->
    <div v-if="repo.overview?.shallow" class="shallow-banner">
      <span>⚡ {{ t("history.shallowBanner") }}</span>
      <button class="btn small primary" @click="doUnshallow">
        <Download :size="12" /> {{ t("history.unshallowBtn") }}
      </button>
    </div>

    <!-- 主体 -->
    <div class="history-main">
      <div class="commit-list" @scroll="onListScroll">
        <div v-if="commits.length === 0 && !loading" class="empty-state flex-1">
          <div class="es-title">{{ t("history.noResult") }}</div>
        </div>
        <div
          v-for="row in graph"
          :key="row.commit.hash"
          class="commit-row"
          :class="{ selected: selectedHash === row.commit.hash }"
          :style="{ height: ROW_H + 'px' }"
          @click="selectedHash = row.commit.hash"
          @contextmenu.prevent="menu = { show: true, x: $event.clientX, y: $event.clientY, c: row.commit }"
        >
          <!-- 图形泳道 -->
          <GraphCell :row="row" :row-h="ROW_H" :lane-w="13" />
          <div class="commit-info">
            <div class="commit-line1">
              <span class="commit-subject ellipsis">{{ row.commit.subject }}</span>
              <span v-for="r in refBadges(row.commit)" :key="r" class="ref-badge" :class="{ head: isHead(row.commit) && r === refBadges(row.commit)[0] }">
                {{ r }}
              </span>
              <span class="badge success" v-if="ui.compareBase === row.commit.hash">⇄</span>
            </div>
            <div class="commit-line2">
              <span class="commit-author">{{ row.commit.author }}</span>
              <span class="text-faint">·</span>
              <span>{{ relTime(row.commit.date) }}</span>
              <span class="mono text-faint hash">{{ row.commit.short }}</span>
            </div>
          </div>
        </div>
        <div v-if="!done && commits.length > 0" class="load-more" @click="loadPage(false)">
          <template v-if="loading">…</template>
          <template v-else>{{ t("history.loadMore") }}</template>
        </div>
      </div>

      <div class="detail-pane">
        <CommitDetail v-if="detailHash" :hash="detailHash" />
        <div v-else class="empty-state flex-1">
          <div class="es-title">{{ t("history.selectHint") }}</div>
        </div>
      </div>

      <!-- reflog 侧栏 -->
      <ReflogPanel v-if="ui.reflogOpen" />
    </div>

    <!-- 提交右键菜单 -->
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="menu.x"
      :y="menu.y"
      :options="menuOpts"
      :show="menu.show"
      :on-clickoutside="() => (menu.show = false)"
      @select="(k: string) => { menu.show = false; onMenu(k) }"
      size="small"
    />

    <!-- 比较覆盖层 -->
    <div v-if="compareState.open" class="compare-overlay" @keydown.esc="compareState.open = false">
      <div class="compare-card">
        <div class="compare-head">
          <GitCompareArrows :size="15" class="text-accent" />
          <b>{{ t("history.compareView", { a: compareState.a.slice(0, 7), b: compareState.b === "__worktree__" ? "worktree" : compareState.b.slice(0, 7) }) }}</b>
          <div class="flex-1"></div>
          <button class="btn small" @click="compareState.open = false">{{ t("common.close") }}</button>
        </div>
        <div class="compare-body">
          <div v-if="compareLoading" class="diff-placeholder">{{ t("common.loading") }}</div>
          <template v-else-if="compareDiff && compareDiff.files.length > 0">
            <div v-for="f in compareDiff.files" :key="f.path" class="compare-file">
              <div class="cf-head mono">{{ f.path }} <span class="badge success" v-if="f.adds">+{{ f.adds }}</span> <span class="badge danger" v-if="f.dels">-{{ f.dels }}</span></div>
              <DiffViewer :file="f" source="compare" :key="f.path" />
            </div>
          </template>
          <div v-else class="diff-placeholder">✓</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
// GraphCell 子组件（内联定义）
import { defineComponent, type PropType } from "vue";
import type { GraphRow as GRow } from "../../lib/gitgraph";

const GraphCell = defineComponent({
  props: {
    row: { type: Object as PropType<GRow>, required: true },
    rowH: { type: Number, required: true },
    laneW: { type: Number, required: true },
  },
  setup(props) {
    const x = (slot: number) => slot * props.laneW + props.laneW / 2 + 4;
    const W = () => Math.max(1, Math.max(props.row.lane, ...props.row.outLanes.map((l) => l.slot), ...props.row.edges.map((e) => Math.max(e.from, e.to))) + 2) * props.laneW;
    const H = props.rowH;

    return () => {
      const lanes = new Set<number>();
      props.row.inLanes.forEach((l) => lanes.add(l.slot));
      props.row.outLanes.forEach((l) => lanes.add(l.slot));
      const colorOf = (slot: number) => {
        const inL = props.row.inLanes.find((l) => l.slot === slot);
        const outL = props.row.outLanes.find((l) => l.slot === slot);
        return inL?.color ?? outL?.color ?? props.row.color;
      };
      const children: any[] = [];
      // 贯穿线
      for (const slot of lanes) {
        if (slot === props.row.lane) continue;
        children.push(
          h("line", {
            x1: x(slot), y1: 0, x2: x(slot), y2: H,
            stroke: colorOf(slot), "stroke-width": 2,
          })
        );
      }
      // 入线（到提交点）
      children.push(
        h("line", {
          x1: x(props.row.lane), y1: 0, x2: x(props.row.lane), y2: H / 2,
          stroke: props.row.color, "stroke-width": 2,
        })
      );
      // 边（提交点 → 底部）
      for (const e of props.row.edges) {
        if (e.from === e.to) {
          children.push(
            h("line", {
              x1: x(e.from), y1: H / 2, x2: x(e.to), y2: H,
              stroke: e.color, "stroke-width": 2,
            })
          );
        } else {
          const mx = (x(e.from) + x(e.to)) / 2;
          children.push(
            h("path", {
              d: `M ${x(e.from)} ${H / 2} C ${mx} ${H / 2 + 8}, ${mx} ${H - 8}, ${x(e.to)} ${H}`,
              fill: "none",
              stroke: e.color,
              "stroke-width": 2,
            })
          );
        }
      }
      // 提交点
      children.push(
        h("circle", {
          cx: x(props.row.lane),
          cy: H / 2,
          r: 5,
          fill: props.row.color,
          stroke: "var(--surface)",
          "stroke-width": 2,
        })
      );
      return h("svg", { width: Math.max(40, W()), height: H, class: "graph-cell" }, children);
    };
  },
});

export default {
  components: { GraphCell },
};
</script>

<style scoped>
.history-tab {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.filter-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.search-box {
  display: flex;
  align-items: center;
  gap: 6px;
  background: var(--bg-soft);
  border: 1px solid var(--border-strong);
  border-radius: 7px;
  padding: 0 8px;
  height: 28px;
  width: 260px;
  color: var(--text-faint);
}
.search-input {
  border: none !important;
  background: transparent !important;
  box-shadow: none !important;
  height: 26px;
  padding: 0 !important;
}
.clear-btn {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  display: inline-flex;
  padding: 2px;
}
.author-select, .branch-select { height: 28px; width: auto; min-width: 130px; }
.icon-mini {
  display: inline-flex;
  padding: 5px;
  border-radius: 6px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}
.icon-mini:hover, .icon-mini.active { background: var(--surface-3); color: var(--accent); }
.filter-count { font-size: 11px; margin-left: auto; }
.shallow-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 14px;
  background: var(--warning-soft);
  color: var(--warning);
  font-size: 12px;
  flex-shrink: 0;
}
.shallow-banner span { flex: 1; }
.date-filter {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-soft);
  font-size: 12px;
  color: var(--text-muted);
}
.date-filter .input { height: 26px; width: 140px; }

.history-main {
  flex: 1;
  min-height: 0;
  display: flex;
}
.commit-list {
  flex: 1.35;
  min-width: 0;
  overflow-y: auto;
  border-right: 1px solid var(--border);
  padding: 4px 0;
}
.commit-row {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding-right: 10px;
}
.commit-row:hover { background: var(--surface-2); }
.commit-row.selected { background: var(--accent-soft); }
.commit-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-left: 8px;
}
.commit-line1 { display: flex; align-items: center; gap: 6px; min-width: 0; }
.commit-subject { font-size: 12.5px; color: var(--text); }
.ref-badge {
  font-family: var(--mono);
  font-size: 9.5px;
  padding: 0 6px;
  line-height: 15px;
  border-radius: 999px;
  background: var(--surface-3);
  color: var(--text-muted);
  flex-shrink: 0;
}
.ref-badge.head { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
.commit-line2 {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 10.5px;
  color: var(--text-faint);
}
.commit-author { color: var(--text-muted); }
.hash { font-size: 10px; }
.load-more {
  text-align: center;
  padding: 10px;
  color: var(--accent);
  cursor: pointer;
  font-size: 12px;
}
.load-more:hover { text-decoration: underline; }

.detail-pane {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  background: var(--bg-soft);
}
.es-title { font-size: 12.5px; color: var(--text-faint); }

.compare-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1500;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}
.compare-card {
  width: 920px;
  max-width: calc(100vw - 80px);
  height: 80vh;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: var(--shadow);
}
.compare-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
}
.compare-body {
  flex: 1;
  overflow-y: auto;
}
.compare-file { border-bottom: 1px solid var(--border); }
.cf-head {
  padding: 8px 14px;
  background: var(--surface-2);
  font-size: 11.5px;
  display: flex;
  gap: 8px;
  align-items: center;
  position: sticky;
  top: 0;
  z-index: 2;
}
.diff-placeholder { padding: 40px; text-align: center; color: var(--text-faint); }
</style>
