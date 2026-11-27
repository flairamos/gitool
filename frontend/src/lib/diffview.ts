// Diff 双栏行模型构建 + 行内字符级高亮
import type { DiffHunk, DiffLine } from "../lib/api";

export interface WordMark {
  start: number;
  end: number;
}

export interface DiffRow {
  kind: "ctx" | "add" | "del" | "pair" | "meta";
  left: { no: number; text: string; marks?: WordMark[] } | null;
  right: { no: number; text: string; marks?: WordMark[] } | null;
}

export interface DiffBlock {
  type: "rows" | "collapsed";
  rows: DiffRow[];
  count?: number;
  rowsRef?: DiffRow[]; // 被折叠的完整行（展开用）
}

// ---------------------------------------------------------------- token 化

interface Token {
  text: string;
  start: number;
}

function tokenize(s: string): Token[] {
  const tokens: Token[] = [];
  let i = 0;
  while (i < s.length) {
    const c = s[i];
    if (/\s/.test(c)) {
      let j = i;
      while (j < s.length && /\s/.test(s[j])) j++;
      tokens.push({ text: s.slice(i, j), start: i });
      i = j;
    } else if (/[A-Za-z0-9_$]/.test(c)) {
      let j = i;
      while (j < s.length && /[A-Za-z0-9_$]/.test(s[j])) j++;
      tokens.push({ text: s.slice(i, j), start: i });
      i = j;
    } else {
      tokens.push({ text: c, start: i });
      i++;
    }
  }
  return tokens;
}

// LCS 标记相等 token 区间 → 字符区间
function computeMarks(a: string, b: string): [WordMark[] | undefined, WordMark[] | undefined] {
  if (a === b) return [undefined, undefined];
  const ta = tokenize(a);
  const tb = tokenize(b);
  if (ta.length === 0 || tb.length === 0) return [undefined, undefined];
  if (ta.length > 400 || tb.length > 400) return [undefined, undefined];
  const n = ta.length;
  const m = tb.length;
  // DP 表（限制规模防卡顿）
  const dp: Uint16Array[] = [];
  for (let i = 0; i <= n; i++) dp.push(new Uint16Array(m + 1));
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i][j] = ta[i].text === tb[j].text ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    }
  }
  // 回溯收集 a 侧匹配 token 区段
  const aMatch = new Array<boolean>(n).fill(false);
  const bMatch = new Array<boolean>(m).fill(false);
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (ta[i].text === tb[j].text) {
      aMatch[i] = true;
      bMatch[j] = true;
      i++;
      j++;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      i++;
    } else {
      j++;
    }
  }
  const toMarks = (tokens: Token[], match: boolean[], totalLen: number): WordMark[] | undefined => {
    const marks: WordMark[] = [];
    let runStart = -1;
    for (let k = 0; k <= tokens.length; k++) {
      const inRun = k < tokens.length && !match[k];
      if (inRun && runStart < 0) runStart = tokens[k].start;
      if (!inRun && runStart >= 0) {
        const end = k < tokens.length ? tokens[k].start : totalLen;
        marks.push({ start: runStart, end });
        runStart = -1;
      }
    }
    return marks.length ? marks : undefined;
  };
  return [toMarks(ta, aMatch, a.length), toMarks(tb, bMatch, b.length)];
}

// ---------------------------------------------------------------- 行配对

export function buildRows(lines: DiffLine[]): DiffRow[] {
  const rows: DiffRow[] = [];
  let dels: DiffLine[] = [];
  let adds: DiffLine[] = [];

  const flush = () => {
    const pairs = Math.min(dels.length, adds.length);
    for (let k = 0; k < pairs; k++) {
      const [lm, rm] = computeMarks(dels[k].text, adds[k].text);
      rows.push({
        kind: "pair",
        left: { no: dels[k].oldNo, text: dels[k].text, marks: lm },
        right: { no: adds[k].newNo, text: adds[k].text, marks: rm },
      });
    }
    for (let k = pairs; k < dels.length; k++) {
      rows.push({ kind: "del", left: { no: dels[k].oldNo, text: dels[k].text }, right: null });
    }
    for (let k = pairs; k < adds.length; k++) {
      rows.push({ kind: "add", left: null, right: { no: adds[k].newNo, text: adds[k].text } });
    }
    dels = [];
    adds = [];
  };

  for (const l of lines) {
    if (l.kind === 2) dels.push(l);
    else if (l.kind === 1) adds.push(l);
    else {
      flush();
      rows.push({
        kind: "ctx",
        left: { no: l.oldNo, text: l.text },
        right: { no: l.newNo, text: l.text },
      });
    }
  }
  flush();
  return rows;
}

// ---------------------------------------------------------------- 上下文折叠

const COLLAPSE_THRESHOLD = 12;
const KEEP = 3;

export function buildBlocks(rows: DiffRow[]): DiffBlock[] {
  const blocks: DiffBlock[] = [];
  let run: DiffRow[] = [];
  const isCtx = (r: DiffRow) => r.kind === "ctx";

  const flushRun = (forceAll: boolean) => {
    if (run.length === 0) return;
    if (!forceAll && run.length >= COLLAPSE_THRESHOLD) {
      const head = run.slice(0, KEEP);
      const tail = run.slice(run.length - KEEP);
      const middle = run.slice(KEEP, run.length - KEEP);
      blocks.push({ type: "rows", rows: head });
      if (middle.length > 0) {
        blocks.push({ type: "collapsed", rows: [], count: middle.length, rowsRef: middle });
      }
      blocks.push({ type: "rows", rows: tail });
    } else {
      blocks.push({ type: "rows", rows: run });
    }
    run = [];
  };

  for (const r of rows) {
    if (isCtx(r)) {
      run.push(r);
    } else {
      flushRun(false);
      blocks.push({ type: "rows", rows: [r] });
    }
  }
  flushRun(false);
  return blocks;
}

// 展开折叠块后重建块（简单方式：收集展开的 middle 行插回）
export function expandBlock(blocks: DiffBlock[], idx: number): DiffBlock[] {
  const out: DiffBlock[] = [];
  for (let i = 0; i < blocks.length; i++) {
    if (i === idx && blocks[i].type === "collapsed") {
      const mid = blocks[i].rowsRef ?? [];
      out.push({ type: "rows", rows: mid });
      // 合并相邻 rows 块
    } else {
      out.push(blocks[i]);
    }
  }
  return out;
}

// ---------------------------------------------------------------- hunk 补丁构建（块级操作）

export function hunkToPatch(path: string, hunk: DiffHunk): string {
  const sb: string[] = [];
  sb.push(`diff --git a/${path} b/${path}`);
  sb.push(`--- a/${path}`);
  sb.push(`+++ b/${path}`);
  sb.push(hunk.header);
  for (const l of hunk.lines) {
    if (l.kind === 0) sb.push(" " + l.text);
    else if (l.kind === 1) sb.push("+" + l.text);
    else if (l.kind === 2) sb.push("-" + l.text);
  }
  return sb.join("\n") + "\n";
}
