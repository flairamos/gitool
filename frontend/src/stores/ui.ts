// 工作台 UI 状态中心（选项卡、弹窗、比较基准等）
import { defineStore } from "pinia";
import { ref } from "vue";

export type WbTab = "changes" | "history" | "remotes";
export type ChangeView = "worktree" | "staged" | "head";

export const useUiStore = defineStore("ui", () => {
  const tab = ref<WbTab>("changes");

  // 变更页
  const changeView = ref<ChangeView>("worktree");
  const selectedFile = ref(""); // 当前 diff 文件路径

  // 历史页
  const compareBase = ref(""); // 比较基准提交哈希
  const blame = ref<{ path: string; ref: string } | null>(null); // blame 视图目标
  const reflogOpen = ref(false); // reflog 侧栏
  const historyDetailHash = ref("");

  // 分支快速面板（Ctrl+B）
  const branchQuickOpen = ref(false);

  // 草稿抽屉
  const stashPanelOpen = ref(false);

  // 各弹窗
  const newBranchDialog = ref<{ open: boolean; startPoint: string; remote: string }>({
    open: false,
    startPoint: "",
    remote: "",
  });
  const renameDialog = ref<{ open: boolean; name: string; isTag: boolean }>({ open: false, name: "", isTag: false });
  const tagDialog = ref<{ open: boolean; ref: string }>({ open: false, ref: "" });
  const remoteDialog = ref<{ open: boolean; editName: string; url: string }>({ open: false, editName: "", url: "" });
  const credDialog = ref(false);
  const sshWizard = ref(false);
  const stashDialog = ref(false);

  // 命令输出抽屉
  const outputOpen = ref(false);

  // 拉取策略选择（首次拉取）
  const pullStrategyResolver = ref<((v: "merge" | "rebase" | null) => void) | null>(null);
  const pullStrategyOpen = ref(false);
  function askPullStrategy(): Promise<"merge" | "rebase" | null> {
    return new Promise((resolve) => {
      pullStrategyResolver.value = resolve;
      pullStrategyOpen.value = true;
    });
  }
  function settlePullStrategy(v: "merge" | "rebase" | null) {
    pullStrategyOpen.value = false;
    const r = pullStrategyResolver.value;
    pullStrategyResolver.value = null;
    r?.(v);
  }

  // .gitignore 编辑器
  const ignoreEditorOpen = ref(false);

  // 认证身份选择器（PRD 3.2）
  const authPicker = ref<{ open: boolean; mode: "repo" | "once" }>({ open: false, mode: "repo" });
  function openAuthPicker(mode: "repo" | "once") {
    authPicker.value = { open: true, mode };
  }

  function openNewBranch(startPoint = "", remote = "") {
    newBranchDialog.value = { open: true, startPoint, remote };
  }

  return {
    tab,
    changeView,
    selectedFile,
    compareBase,
    blame,
    reflogOpen,
    historyDetailHash,
    branchQuickOpen,
    stashPanelOpen,
    newBranchDialog,
    renameDialog,
    tagDialog,
    remoteDialog,
    credDialog,
    sshWizard,
    stashDialog,
    outputOpen,
    pullStrategyOpen,
    askPullStrategy,
    settlePullStrategy,
    ignoreEditorOpen,
    authPicker,
    openAuthPicker,
    openNewBranch,
  };
});
