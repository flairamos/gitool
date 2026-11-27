<script setup lang="ts">
// Diff 双栏渲染器：行号对齐、绿色新增/红色删除、行内字符高亮、上下文折叠、块级操作
import { computed, ref, h } from "vue";
import { useI18n } from "vue-i18n";
import { Plus, Minus, Scissors } from "lucide-vue-next";
import type { DiffFile, DiffHunk } from "../../lib/api";
import { buildRows, buildBlocks, type DiffRow, type DiffBlock } from "../../lib/diffview";
import B from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";

const props = defineProps<{
  file: DiffFile;
  source: "worktree" | "staged" | "head" | "compare";
}>();

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();

const expanded = ref(new Set<string>());
const MAX_RENDER_ROWS = 6000;

// 每个 hunk 的行
const hunkRows = computed(() => {
  const out: { hunk: DiffHunk; blocks: DiffBlock[]; totalRows: number }[] = [];
  for (const h of props.file.hunks) {
    const rows = buildRows(h.lines);
    out.push({ hunk: h, blocks: buildBlocks(rows), totalRows: rows.length });
  }
  return out;
});

function keyOf(hunkIdx: number, blockIdx: number) {
  return `${hunkIdx}:${blockIdx}`;
}

function expand(hunkIdx: number, blockIdx: number) {
  expanded.value.add(keyOf(hunkIdx, blockIdx));
  expanded.value = new Set(expanded.value);
}

function blocksFor(hunkIdx: number, blocks: DiffBlock[]): DiffBlock[] {
  if (expanded.value.size === 0) return blocks;
  const out: DiffBlock[] = [];
  for (let i = 0; i < blocks.length; i++) {
    if (blocks[i].type === "collapsed" && expanded.value.has(keyOf(hunkIdx, i))) {
      out.push({ type: "rows", rows: blocks[i].rowsRef ?? [] });
    } else {
      out.push(blocks[i]);
    }
  }
  return out;
}

// ---------------------------------------------------------------- 块级操作
async function hunkAction(hunk: DiffHunk, action: "stage" | "unstage" | "discard") {
  const path = props.file.path;
  let err: string | null = null;
  if (action === "stage") {
    [, err] = await B.StageHunk(path, hunk).then(
      () => [true, null] as const,
      (e) => [false, String(e)] as const
    );
  } else if (action === "unstage") {
    [, err] = await B.UnstageHunk(path, hunk).then(
      () => [true, null] as const,
      (e) => [false, String(e)] as const
    );
  } else {
    [, err] = await B.DiscardHunk(path, hunk).then(
      () => [true, null] as const,
      (e) => [false, String(e)] as const
    );
  }
  if (err) {
    app.toast("error", t("common.operationFailed"), err);
  } else {
    await repo.refreshAll();
  }
}

function marksHtml(text: string, marks?: { start: number; end: number }[], cls?: string): any[] {
  if (!marks || marks.length === 0) return [text];
  const parts: any[] = [];
  let cursor = 0;
  for (const m of marks) {
    if (m.start > cursor) parts.push(text.slice(cursor, m.start));
    parts.push(h("span", { class: cls }, text.slice(m.start, m.end)));
    cursor = m.end;
  }
  if (cursor < text.length) parts.push(text.slice(cursor));
  return parts;
}

function renderCell(cell: { no: number; text: string; marks?: any[] } | null, cls: string, markCls: string) {
  if (!cell) {
    return h("td", { class: "diff-cell empty" });
  }
  const content =
    cell.marks && cell.marks.length
      ? marksHtml(cell.text, cell.marks, markCls)
      : cell.text === ""
      ? "\u200b"
      : cell.text;
  return h("td", { class: cls }, content);
}

function renderRow(r: DiffRow) {
  let leftCls = "diff-cell";
  let rightCls = "diff-cell";
  if (r.kind === "add") rightCls += " diff-line-add";
  else if (r.kind === "del") leftCls += " diff-line-del";
  else if (r.kind === "pair") {
    leftCls += " diff-line-del";
    rightCls += " diff-line-add";
  }
  return h("tr", [
    h("td", { class: "diff-gutter" }, r.left ? String(r.left.no) : ""),
    renderCell(r.left, leftCls, "diff-word-del"),
    h("td", { class: "diff-gutter" }, r.right ? String(r.right.no) : ""),
    renderCell(r.right, rightCls, "diff-word-add"),
  ]);
}

// 构建 tbody 行 vnode（含折叠分隔行）；超出行数上限时截断（PRD 5.2 性能保障）
function tbodyVnodes(hunkIdx: number, blocks: DiffBlock[]) {
  const vnodes: any[] = [];
  const bs = blocksFor(hunkIdx, blocks);
  let rendered = 0;
  let truncated = false;
  for (let bIdx = 0; bIdx < bs.length; bIdx++) {
    const b = bs[bIdx];
    if (b.type === "collapsed") {
      vnodes.push(
        h(
          "tr",
          {
            class: "collapsed-row",
            onClick: () => expand(hunkIdx, bIdx),
          },
          [
            h("td", { class: "collapsed-cell", colspan: 4 }, `⋯ ${b.count} ⋯`),
          ]
        )
      );
      continue;
    }
    for (const r of b.rows) {
      if (rendered >= 8000) {
        truncated = true;
        break;
      }
      vnodes.push(renderRow(r));
      rendered++;
    }
    if (truncated) break;
  }
  if (truncated) {
    vnodes.push(
      h("tr", [h("td", { class: "collapsed-cell", colspan: 4 }, `⋯ 渲染已达上限（8000 行），其余内容已省略 ⋯`)])
    );
  }
  return vnodes;
}
</script>

<template>
  <div class="diff-viewer selectable">
    <div class="diff-file-head">
      <span class="mono diff-path">{{ file.oldPath && file.oldPath !== file.path ? file.oldPath + " → " : "" }}{{ file.path }}</span>
      <span class="badge success" v-if="file.adds">+{{ file.adds }}</span>
      <span class="badge danger" v-if="file.dels">-{{ file.dels }}</span>
    </div>

    <div v-if="file.isBinary" class="diff-placeholder">
      {{ t("changes.binaryFile") }}
    </div>
    <div v-else-if="file.tooLarge" class="diff-placeholder">
      {{ t("changes.tooLarge") }}
    </div>
    <div v-else-if="file.hunks.length === 0" class="diff-placeholder">
      ✓ {{ t("changes.noChanges") }}
    </div>

    <template v-else>
      <div v-for="(hr, hIdx) in hunkRows" :key="hIdx" class="diff-hunk">
        <div class="hunk-header mono">
          <span>{{ hr.hunk.header }}</span>
          <span class="flex-1"></span>
          <!-- 块级操作（V1.1 能力，前置提供） -->
          <template v-if="source === 'worktree'">
            <button class="hunk-btn" :title="t('changes.stageHunk')" @click="hunkAction(hr.hunk, 'stage')">
              <Plus :size="12" />
            </button>
            <button class="hunk-btn danger" :title="t('changes.discardHunk')" @click="hunkAction(hr.hunk, 'discard')">
              <Scissors :size="12" />
            </button>
          </template>
          <template v-else-if="source === 'staged'">
            <button class="hunk-btn" :title="t('changes.unstageHunk')" @click="hunkAction(hr.hunk, 'unstage')">
              <Minus :size="12" />
            </button>
          </template>
        </div>
        <table class="diff-table">
          <colgroup>
            <col style="width: 52px" />
            <col />
            <col style="width: 52px" />
            <col />
          </colgroup>
          <tbody>
            <component
              v-for="(v, i) in tbodyVnodes(hIdx, hr.blocks)"
              :key="i"
              :is="v"
            />
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<style scoped>
.diff-viewer {
  font-size: 12px;
}
.diff-file-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
  position: sticky;
  top: 0;
  z-index: 2;
}
.diff-path { font-size: 12px; word-break: break-all; }
.diff-placeholder {
  padding: 40px;
  text-align: center;
  color: var(--text-faint);
  font-size: 12.5px;
}
.hunk-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 12px;
  background: var(--surface-2);
  color: var(--text-faint);
  font-size: 11px;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  user-select: none;
  position: sticky;
  top: 37px;
  z-index: 1;
}
.hunk-btn {
  display: inline-flex;
  padding: 3px;
  border-radius: 5px;
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text-muted);
  cursor: pointer;
}
.hunk-btn:hover { color: var(--success); border-color: var(--success); }
.hunk-btn.danger:hover { color: var(--danger); border-color: var(--danger); }
.diff-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
}
.diff-table :deep(td.diff-cell) {
  padding: 0 8px;
  white-space: pre-wrap;
  word-break: break-all;
  vertical-align: top;
}
.diff-table :deep(td.empty) { background: color-mix(in srgb, var(--surface) 92%, transparent); }
.diff-gutter {
  color: var(--text-faint);
  text-align: right;
  padding: 0 8px !important;
  user-select: none;
  white-space: nowrap;
  font-size: 10.5px;
  opacity: 0.7;
}
.collapsed-cell {
  text-align: center;
  padding: 3px !important;
  color: var(--accent);
  cursor: pointer;
  background: var(--accent-soft);
  font-size: 11px;
  user-select: none;
}
.collapsed-cell:hover { text-decoration: underline; }
</style>
