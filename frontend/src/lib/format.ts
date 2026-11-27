// 时间与文本格式化工具
import i18n from "../i18n";

export function relTime(unix: number): string {
  if (!unix) return i18n.global.t("common.never");
  const now = Date.now() / 1000;
  const diff = now - unix;
  const t = i18n.global.t.bind(i18n.global);
  if (diff < 60) return t("common.justNow");
  if (diff < 3600) return t("common.minutesAgo", { n: Math.floor(diff / 60) });
  if (diff < 86400) return t("common.hoursAgo", { n: Math.floor(diff / 3600) });
  if (diff < 86400 * 7) return t("common.daysAgo", { n: Math.floor(diff / 86400) });
  if (diff < 86400 * 30) return t("common.weekAgo", { n: Math.floor(diff / 86400 / 7) });
  if (diff < 86400 * 365) return t("common.monthsAgo", { n: Math.floor(diff / 86400 / 30) });
  return t("common.yearsAgo", { n: Math.floor(diff / 86400 / 365) });
}

export function fullTime(unix: number): string {
  if (!unix) return "-";
  const d = new Date(unix * 1000);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function shortHash(h: string): string {
  return h ? h.slice(0, 8) : "";
}

// 分支名合法性校验（简化版 Git 规则）
export function validBranchName(name: string): boolean {
  if (!name || name.trim() !== name) return false;
  if (name.startsWith("-") || name.endsWith(".lock") || name.endsWith("/")) return false;
  if (/\/\//.test(name) || name.includes("..") || name.includes("@{") || name.includes("\\")) return false;
  if (/[~^:?\[\]*\s\x00-\x1f\x7f]/.test(name)) return false;
  // 禁止纯数字起始的歧义名（如 HEAD）
  if (/^(HEAD|FETCH_HEAD|ORIG_HEAD)$/i.test(name)) return false;
  return true;
}

export function validTagName(name: string): boolean {
  return validBranchName(name);
}

export function extOf(p: string): string {
  const base = p.split("/").pop() ?? "";
  const i = base.lastIndexOf(".");
  return i > 0 ? base.slice(i + 1) : "";
}

export function dirOf(p: string): string {
  const i = p.lastIndexOf("/");
  return i >= 0 ? p.slice(0, i) : "";
}

export function baseName(p: string): string {
  return p.split("/").pop() ?? p;
}

// 简单字符串模糊匹配（子序列）
export function fuzzyMatch(query: string, target: string): boolean {
  const q = query.toLowerCase();
  const t = target.toLowerCase();
  if (!q) return true;
  let qi = 0;
  for (let i = 0; i < t.length && qi < q.length; i++) {
    if (t[i] === q[qi]) qi++;
  }
  return qi === q.length;
}

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    // WebView2 内嵌时可能受限，退回 execCommand
    try {
      const ta = document.createElement("textarea");
      ta.value = text;
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand("copy");
      document.body.removeChild(ta);
      return ok;
    } catch {
      return false;
    }
  }
}
