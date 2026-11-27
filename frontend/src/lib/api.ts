// 统一 API 封装：类型化模型 + 绑定转发 + 错误处理工具
import * as B from "../../wailsjs/go/main/App";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";

// ---------------------------------------------------------------- 模型（与 Go dto 一致）

export interface FileChange {
  path: string;
  origPath?: string;
  code: string;
  untracked: boolean;
}

export interface StatusSnapshot {
  isRepo: boolean;
  branch: string;
  upstream: string;
  detached: boolean;
  ahead: number;
  behind: number;
  staged: FileChange[];
  unstaged: FileChange[];
  untracked: FileChange[];
  conflicts: FileChange[];
  stashCount: number;
  inMerge: boolean;
  inRebase: boolean;
  inCherry: boolean;
  inBisect: boolean;
  rebaseStep: string;
  noCommits: boolean;
}

export interface BranchInfo {
  name: string;
  current: boolean;
  upstream: string;
  ahead: number;
  behind: number;
  head: string;
  subject: string;
}

export interface RemoteBranchInfo {
  name: string;
  remote: string;
  short: string;
  head: string;
  subject: string;
}

export interface BranchList {
  current: string;
  local: BranchInfo[];
  remote: RemoteBranchInfo[];
}

export interface Commit {
  hash: string;
  short: string;
  parents: string[];
  author: string;
  email: string;
  date: number;
  subject: string;
  body: string;
  refs: string;
}

export interface CommitFile {
  path: string;
  oldPath?: string;
  status: string;
  additions: number;
  deletions: number;
  binary: boolean;
}

export interface CommitDetail {
  commit: Commit;
  files: CommitFile[];
  totalAdd: number;
  totalDel: number;
  pushed: boolean;
  detachedWarn: boolean;
}

export interface DiffLine {
  kind: number; // 0 ctx 1 add 2 del
  oldNo: number;
  newNo: number;
  text: string;
}

export interface DiffHunk {
  header: string;
  oldStart: number;
  oldLines: number;
  newStart: number;
  newLines: number;
  lines: DiffLine[];
}

export interface DiffFile {
  path: string;
  oldPath?: string;
  status: string;
  isBinary: boolean;
  adds: number;
  dels: number;
  hunks: DiffHunk[];
  tooLarge: boolean;
}

export interface DiffResult {
  files: DiffFile[];
  truncated: boolean;
}

export interface BlameLine {
  lineNo: number;
  hash: string;
  short: string;
  author: string;
  date: number;
  lineText: string;
  boundary: boolean;
}

export interface ReflogEntry {
  index: number;
  hash: string;
  short: string;
  action: string;
  when: number;
}

export interface RemoteInfo {
  name: string;
  fetchUrl: string;
  pushUrl: string;
  protocol: string;
  host: string;
  lastSync: number;
  isDefault: boolean;
}

export interface PrunePreviewEntry {
  branch: string;
}

export interface TagInfo {
  name: string;
  annotated: boolean;
  hash: string;
  commit: string;
  subject: string;
  when: number;
}

export interface StashInfo {
  index: number;
  message: string;
  branch: string;
  when: number;
  files: number;
  adds: number;
  dels: number;
  filePaths: string[];
}

export interface ConfigEntry {
  key: string;
  value: string;
  scope: string;
  active: string;
}

export interface ConfigList {
  global: ConfigEntry[];
  local: ConfigEntry[];
  system: ConfigEntry[];
}

export interface CommonConfigKey {
  key: string;
  desc: string;
}

export interface CredentialInfo {
  id: string;
  host: string;
  username: string;
  label: string;
  scope: string;
  repoPath?: string;
  createdAt: number;
  lastUsed: number;
}

export interface SSHKeyInfo {
  id: string;
  name: string;
  path: string;
  pubKey: string;
  algo: string;
  comment: string;
  createdAt: number;
  hasPassphrase: boolean;
}

export interface AuthStatus {
  mode: string;
  source: string;
  credLabel: string;
  credId: string;
  keyName: string;
  keyId: string;
}

export interface CloneOptions {
  url: string;
  dir: string;
  parent: string;
  branch: string;
  shallow: boolean;
  credId: string;
  sshKeyId: string;
}

export interface CloneRecord {
  url: string;
  path: string;
  when: number;
  shallow: boolean;
}

export interface TaskProgress {
  taskId: string;
  kind: string;
  phase: string;
  pct: number;
  text: string;
  done: boolean;
  failed: boolean;
  error?: string;
}

export interface RepoRecord {
  path: string;
  name: string;
  lastOpened: number;
  branch: string;
}

export interface AppSettings {
  language: string;
  theme: string;
  cloneDir: string;
  shallowClone: boolean;
  autoStageAll: boolean;
  confirmPush: boolean;
  pullStrategy: string;
  pullAutoFetch: boolean;
  defaultBranch: string;
  commandLog: boolean;
  confirmStrategyAsked: boolean;
  defaultCredId: string;
  defaultKeyId: string;
}

export interface GitVersion {
  version: string;
  major: number;
  minor: number;
  ok: boolean;
}

export interface CommandLogEntry {
  when: number;
  cmd: string;
  dir: string;
  ok: boolean;
  output: string;
}

export interface DetectResult {
  path: string;
  isRepo: boolean;
  repoRoot: string;
  inSubdir: boolean;
  isBare: boolean;
  branch: string;
  detached: boolean;
  remoteCount: number;
  changed: number;
  staged: number;
  untracked: number;
  empty: boolean;
}

export interface RepoInfo {
  path: string;
  name: string;
  branch: string;
  detached: boolean;
  remoteUrls: number;
  gitVersion: string;
}

export interface RepoOverview {
  status: StatusSnapshot;
  branches: BranchList;
  tags: TagInfo[];
  stashes: StashInfo[];
  remotes: RemoteInfo[];
  auth: AuthStatus;
  gitVersion: GitVersion;
  noCommits: boolean;
  shallow: boolean;
  identity: {
    name: string;
    email: string;
    nameLocal: boolean;
    emailLocal: boolean;
  };
}

export interface SystemPaths {
  dataDir: string;
  sshDir: string;
  storageSecure: boolean;
  storageNote: string;
  sshAvailable: boolean;
}

export { EventsOn, EventsOff };

// ---------------------------------------------------------------- 转发绑定

const api = B as unknown as Record<string, (...args: any[]) => Promise<any>>;

/** 调用并返回 [结果, null] 或 [null, 错误消息] */
export async function tryCall<T>(fn: () => Promise<T>): Promise<[T | null, string | null]> {
  try {
    const r = await fn();
    return [r, null];
  } catch (e: any) {
    let msg = String(e);
    try {
      // wails 返回的错误可能是 JSON 或普通字符串
      if (typeof e === "string") msg = e;
      else if (e?.message) msg = e.message;
    } catch { /* ignore */ }
    return [null, cleanError(msg)];
  }
}

export function cleanError(msg: string): string {
  if (!msg) return "";
  // 常见 git 错误转译线索由上层 i18n 处理；此处仅修剪包装
  msg = msg.replace(/^\s*Error:\s*/i, "");
  return msg.trim();
}

export default api;
