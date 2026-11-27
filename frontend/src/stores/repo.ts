import { defineStore } from "pinia";
import { ref, computed } from "vue";
import B, { tryCall, type RepoOverview, type StatusSnapshot, type BranchList, type TagInfo, type StashInfo, type RemoteInfo, type AuthStatus, type RepoInfo, type DetectResult, type FileChange } from "../lib/api";
import { useAppStore } from "./app";

// 当前打开仓库的整体状态中心
export const useRepoStore = defineStore("repo", () => {
  const app = useAppStore();

  const open = ref(false);
  const path = ref("");
  const name = ref("");
  const overview = ref<RepoOverview | null>(null);
  const loading = ref(false);
  const refreshing = ref(false);

  const status = computed<StatusSnapshot>(() =>
    overview.value?.status ??
    { isRepo: false, branch: "", upstream: "", detached: false, ahead: 0, behind: 0, staged: [], unstaged: [], untracked: [], conflicts: [], stashCount: 0, inMerge: false, inRebase: false, inCherry: false, inBisect: false, rebaseStep: "", noCommits: false }
  );
  const branches = computed<BranchList>(() => overview.value?.branches ?? { current: "", local: [], remote: [] });
  const tags = computed<TagInfo[]>(() => overview.value?.tags ?? []);
  const stashes = computed<StashInfo[]>(() => overview.value?.stashes ?? []);
  const remotes = computed<RemoteInfo[]>(() => overview.value?.remotes ?? []);
  const auth = computed<AuthStatus>(() => overview.value?.auth ?? { mode: "none", source: "none", credLabel: "", credId: "", keyName: "", keyId: "" });
  const noCommits = computed(() => overview.value?.noCommits ?? false);

  const currentBranch = computed(() => status.value.branch);
  const totalChanges = computed(
    () => status.value.unstaged.length + status.value.untracked.length + status.value.staged.length + status.value.conflicts.length
  );

  // ---------------------------------------------------------------- 打开/关闭

  async function openRepo(p: string): Promise<[RepoInfo | null, string | null]> {
    loading.value = true;
    const [info, err] = await tryCall(() => B.OpenRepo(p));
    loading.value = false;
    if (err || !info) return [null, err];
    path.value = info.path;
    name.value = info.name;
    open.value = true;
    await refreshOverview();
    app.view = "workbench";
    return [info, null];
  }

  async function closeRepo() {
    await tryCall(() => B.CloseRepo());
    open.value = false;
    overview.value = null;
    path.value = "";
    app.view = "home";
  }

  async function refreshOverview(silent = false) {
    if (!open.value) return;
    if (!silent) refreshing.value = true;
    const [ov, err] = await tryCall(() => B.GetRepoOverview());
    refreshing.value = false;
    if (ov) {
      overview.value = ov;
    } else if (err) {
      // 仓库可能被外部删除
      console.warn("overview failed", err);
    }
    return ov;
  }

  async function refreshStatusOnly(): Promise<StatusSnapshot | null> {
    if (!open.value) return null;
    const [snap, err] = await tryCall(() => B.RefreshStatus());
    if (snap && overview.value) {
      overview.value = { ...overview.value, status: snap };
      return snap;
    }
    return null;
  }

  // 全量刷新（状态 + 分支等）
  async function refreshAll() {
    await refreshOverview(true);
  }

  // 快捷分组
  const localBranches = computed(() => branches.value.local);
  const remoteBranches = computed(() => branches.value.remote);
  const remoteGroups = computed(() => {
    const map = new Map<string, RemoteInfo[]>();
    for (const rb of remoteBranches.value) {
      if (!map.has(rb.remote)) map.set(rb.remote, []);
    }
    for (const r of remotes.value) {
      if (!map.has(r.name)) map.set(r.name, []);
    }
    return map;
  });

  function findFile(path: string, kind: "staged" | "unstaged" | "untracked" | "conflicts"): FileChange | undefined {
    return status.value[kind]?.find((f) => f.path === path);
  }

  function reset() {
    open.value = false;
    overview.value = null;
    path.value = "";
    name.value = "";
  }

  return {
    open,
    path,
    name,
    overview,
    loading,
    refreshing,
    status,
    branches,
    tags,
    stashes,
    remotes,
    auth,
    noCommits,
    currentBranch,
    totalChanges,
    localBranches,
    remoteBranches,
    openRepo,
    closeRepo,
    refreshOverview,
    refreshStatusOnly,
    refreshAll,
    findFile,
    reset,
  };
});
