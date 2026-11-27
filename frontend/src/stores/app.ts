import { defineStore } from "pinia";
import { ref, computed } from "vue";
import i18n, { detectSystemLocale, type Locale } from "../i18n";
import B, { type AppSettings } from "../lib/api";
import { tryCall } from "../lib/api";

export type ViewName = "home" | "workbench";
export type ToastKind = "success" | "error" | "warning" | "info";

export interface ToastItem {
  id: number;
  kind: ToastKind;
  title: string;
  detail?: string;
}

let toastSeq = 0;

export const useAppStore = defineStore("app", () => {
  // ---------------------------------------------------------------- 状态
  const view = ref<ViewName>("home");
  const settings = ref<AppSettings>({
    language: "system",
    theme: "dark",
    cloneDir: "",
    shallowClone: false,
    autoStageAll: false,
    confirmPush: true,
    pullStrategy: "",
    pullAutoFetch: true,
    defaultBranch: "",
    commandLog: false,
    confirmStrategyAsked: false,
    defaultCredId: "",
    defaultKeyId: "",
  });
  const theme = ref<"dark" | "light">("dark");
  const locale = ref<Locale>("zh-CN");
  const toasts = ref<ToastItem[]>([]);
  const settingsOpen = ref(false);
  const paletteOpen = ref(false);
  const gitVersion = ref<{ version: string; ok: boolean }>({ version: "", ok: true });
  const storageNote = ref("");
  const dataDir = ref("");
  const booting = ref(true);

  // ---------------------------------------------------------------- 初始化
  async function init() {
    const [st, err] = await tryCall(() => B.GetSettings());
    if (st) settings.value = st;
    applyLocale();
    applyTheme();
    const [gv] = await tryCall(() => B.GetGitVersion());
    if (gv) gitVersion.value = gv;
    const [sp] = await tryCall(() => B.GetSystemPaths());
    if (sp) {
      storageNote.value = sp.storageNote;
      dataDir.value = sp.dataDir;
    }
    booting.value = false;
  }

  function applyLocale() {
    let lang: Locale;
    if (settings.value.language === "system") {
      lang = detectSystemLocale();
    } else {
      lang = settings.value.language as Locale;
    }
    locale.value = lang;
    i18n.global.locale.value = lang;
    document.documentElement.lang = lang;
  }

  function applyTheme() {
    const t = settings.value.theme;
    const dark =
      t === "dark" ||
      (t === "system" && window.matchMedia?.("(prefers-color-scheme: dark)").matches);
    theme.value = dark ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", theme.value);
  }

  // ---------------------------------------------------------------- 设置
  async function saveSettings(patch: Partial<AppSettings>) {
    const next = { ...settings.value, ...patch };
    settings.value = next;
    if ("language" in patch) applyLocale();
    if ("theme" in patch) applyTheme();
    await tryCall(() => B.SaveSettings(next));
  }

  // ---------------------------------------------------------------- Toast
  function toast(kind: ToastKind, title: string, detail?: string, timeout = 4200) {
    const id = ++toastSeq;
    toasts.value.push({ id, kind, title, detail });
    if (timeout > 0) {
      setTimeout(() => dismissToast(id), timeout);
    }
  }
  function dismissToast(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id);
  }

  // ---------------------------------------------------------------- 窗口控制
  function winMinimize() {
    import("../../wailsjs/runtime/runtime").then((r) => r.WindowMinimise());
  }
  function winMaximize() {
    import("../../wailsjs/runtime/runtime").then((r) => r.WindowToggleMaximise());
  }
  function winClose() {
    import("../../wailsjs/runtime/runtime").then((r) => r.Quit());
  }

  const isDark = computed(() => theme.value === "dark");

  return {
    view,
    settings,
    theme,
    locale,
    toasts,
    settingsOpen,
    paletteOpen,
    gitVersion,
    storageNote,
    dataDir,
    booting,
    isDark,
    init,
    applyLocale,
    applyTheme,
    saveSettings,
    toast,
    dismissToast,
    winMinimize,
    winMaximize,
    winClose,
  };
});
