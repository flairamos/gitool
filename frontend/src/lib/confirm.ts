// 分级确认机制（PRD 4.2 表13）：
// L1 常规确认（单次确认） / L2 强确认（红色 + 输入对象名） / L3 风险勾选（勾选影响协作者确认项）
import { reactive } from "vue";

export type ConfirmLevel = 1 | 2 | 3;

export interface ConfirmOptions {
  title: string;
  body?: string;
  level?: ConfirmLevel;
  /** L2/L3 需要输入的确认词（如分支名、DISCARD） */
  confirmWord?: string;
  /** L3 复选框文案 */
  checkboxText?: string;
  /** 确认按钮文案（默认 确定） */
  confirmText?: string;
  cancelText?: string;
  /** 危险样式（红色按钮） */
  danger?: boolean;
  /** 详情（可复制，如错误输出） */
  detail?: string;
}

interface ConfirmState extends ConfirmOptions {
  open: boolean;
  level: ConfirmLevel;
  input: string;
  checked: boolean;
  resolve: ((ok: boolean) => void) | null;
}

export const confirmState = reactive<ConfirmState>({
  open: false,
  title: "",
  body: "",
  level: 1,
  confirmWord: "",
  checkboxText: "",
  confirmText: "",
  cancelText: "",
  danger: false,
  detail: "",
  input: "",
  checked: false,
  resolve: null,
});

export function confirm(options: ConfirmOptions): Promise<boolean> {
  return new Promise((resolve) => {
    confirmState.open = true;
    confirmState.title = options.title;
    confirmState.body = options.body ?? "";
    confirmState.level = options.level ?? 1;
    confirmState.confirmWord = options.confirmWord ?? "";
    confirmState.checkboxText = options.checkboxText ?? "";
    confirmState.confirmText = options.confirmText ?? "";
    confirmState.cancelText = options.cancelText ?? "";
    confirmState.danger = options.danger ?? (options.level ?? 1) >= 2;
    confirmState.detail = options.detail ?? "";
    confirmState.input = "";
    confirmState.checked = false;
    confirmState.resolve = resolve;
  });
}

export function settleConfirm(ok: boolean) {
  confirmState.open = false;
  confirmState.resolve?.(ok);
  confirmState.resolve = null;
}

export function confirmCanSubmit(): boolean {
  const s = confirmState;
  if (s.level === 2) {
    return !!s.confirmWord && s.input.trim() === s.confirmWord;
  }
  if (s.level === 3) {
    return s.checked && (!!s.confirmWord ? s.input.trim() === s.confirmWord : true);
  }
  return true;
}
