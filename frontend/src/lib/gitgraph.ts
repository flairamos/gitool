// 提交拓扑图形泳道分配（简化稳定槽位算法）
import type { Commit } from "../lib/api";

export const PALETTE = [
  "#6d7cf5", "#38d3e8", "#3ecf9a", "#f5a623", "#f4696e",
  "#b4a0fa", "#f97316", "#22c55e", "#ec4899", "#14b8a6",
];

export interface GraphEdge {
  from: number;
  to: number;
  color: string;
}

export interface GraphRow {
  commit: Commit;
  lane: number;
  color: string;
  /** 本行上方边界（进入本行）的槽位 */
  inLanes: { slot: number; color: string }[];
  /** 本行下方边界（离开本行）的槽位 */
  outLanes: { slot: number; color: string }[];
  edges: GraphEdge[];
  isNewLane: boolean;
}

interface Slot {
  hash: string;
  color: string;
}

export function computeGraph(commits: Commit[]): GraphRow[] {
  return computeGraphStable(commits);
}

function computeGraphStable(commits: Commit[]): GraphRow[] {
  const rows: GraphRow[] = [];
  const slotArr: (Slot | null)[] = []; // null = 空槽
  let colorIdx = 0;
  const nextColor = () => PALETTE[colorIdx++ % PALETTE.length];

  for (const c of commits) {
    const inLanes = slotArr.map((s, i) => (s ? { slot: i, color: s.color } : null)).filter(Boolean) as { slot: number; color: string }[];

    let lane = slotArr.findIndex((s) => s && s.hash === c.hash);
    let isNew = false;
    if (lane === -1) {
      // 找一个空槽，否则追加
      lane = slotArr.findIndex((s) => !s);
      if (lane === -1) {
        lane = slotArr.length;
        slotArr.push(null);
      }
      isNew = true;
    }
    if (!slotArr[lane]) slotArr[lane] = { hash: c.hash, color: nextColor() };
    const commitColor = slotArr[lane]!.color;

    // 消费该槽
    slotArr[lane] = null;

    // 分配父提交
    const edges: GraphEdge[] = [];
    let firstParentDone = false;
    for (const p of c.parents) {
      const existing = slotArr.findIndex((s) => s && s.hash === p);
      if (existing !== -1) {
        // 合并边
        edges.push({ from: lane, to: existing, color: slotArr[existing]!.color });
        continue;
      }
      if (!firstParentDone) {
        // 第一父提交优先复用当前槽（保持分支直线）
        slotArr[lane] = { hash: p, color: commitColor };
        edges.push({ from: lane, to: lane, color: commitColor });
        firstParentDone = true;
      } else {
        // 其他父提交：新槽（或复用空槽）
        let nl = slotArr.findIndex((s) => !s);
        if (nl === -1) {
          nl = slotArr.length;
          slotArr.push(null);
        }
        slotArr[nl] = { hash: p, color: nextColor() };
        edges.push({ from: lane, to: nl, color: slotArr[nl]!.color });
      }
    }

    const outLanes = slotArr.map((s, i) => (s ? { slot: i, color: s.color } : null)).filter(Boolean) as { slot: number; color: string }[];
    rows.push({ commit: c, lane, color: commitColor, inLanes, outLanes, edges, isNewLane: isNew });
  }
  return rows;
}
