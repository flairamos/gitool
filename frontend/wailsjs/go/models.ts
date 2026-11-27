export namespace dto {
	
	export class AppSettings {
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
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.cloneDir = source["cloneDir"];
	        this.shallowClone = source["shallowClone"];
	        this.autoStageAll = source["autoStageAll"];
	        this.confirmPush = source["confirmPush"];
	        this.pullStrategy = source["pullStrategy"];
	        this.pullAutoFetch = source["pullAutoFetch"];
	        this.defaultBranch = source["defaultBranch"];
	        this.commandLog = source["commandLog"];
	        this.confirmStrategyAsked = source["confirmStrategyAsked"];
	        this.defaultCredId = source["defaultCredId"];
	        this.defaultKeyId = source["defaultKeyId"];
	    }
	}
	export class AuthStatus {
	    mode: string;
	    source: string;
	    credLabel: string;
	    credId: string;
	    keyName: string;
	    keyId: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.source = source["source"];
	        this.credLabel = source["credLabel"];
	        this.credId = source["credId"];
	        this.keyName = source["keyName"];
	        this.keyId = source["keyId"];
	    }
	}
	export class BlameLine {
	    lineNo: number;
	    hash: string;
	    short: string;
	    author: string;
	    date: number;
	    lineText: string;
	    boundary: boolean;
	    prevHash?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlameLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lineNo = source["lineNo"];
	        this.hash = source["hash"];
	        this.short = source["short"];
	        this.author = source["author"];
	        this.date = source["date"];
	        this.lineText = source["lineText"];
	        this.boundary = source["boundary"];
	        this.prevHash = source["prevHash"];
	    }
	}
	export class BranchInfo {
	    name: string;
	    current: boolean;
	    upstream: string;
	    ahead: number;
	    behind: number;
	    head: string;
	    subject: string;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.current = source["current"];
	        this.upstream = source["upstream"];
	        this.ahead = source["ahead"];
	        this.behind = source["behind"];
	        this.head = source["head"];
	        this.subject = source["subject"];
	    }
	}
	export class RemoteBranchInfo {
	    name: string;
	    remote: string;
	    short: string;
	    head: string;
	    subject: string;
	
	    static createFrom(source: any = {}) {
	        return new RemoteBranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.remote = source["remote"];
	        this.short = source["short"];
	        this.head = source["head"];
	        this.subject = source["subject"];
	    }
	}
	export class BranchList {
	    current: string;
	    local: BranchInfo[];
	    remote: RemoteBranchInfo[];
	
	    static createFrom(source: any = {}) {
	        return new BranchList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.local = this.convertValues(source["local"], BranchInfo);
	        this.remote = this.convertValues(source["remote"], RemoteBranchInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CloneOptions {
	    url: string;
	    dir: string;
	    parent: string;
	    branch: string;
	    shallow: boolean;
	    credId: string;
	    sshKeyId: string;
	
	    static createFrom(source: any = {}) {
	        return new CloneOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.dir = source["dir"];
	        this.parent = source["parent"];
	        this.branch = source["branch"];
	        this.shallow = source["shallow"];
	        this.credId = source["credId"];
	        this.sshKeyId = source["sshKeyId"];
	    }
	}
	export class CloneRecord {
	    url: string;
	    path: string;
	    when: number;
	    shallow: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CloneRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.path = source["path"];
	        this.when = source["when"];
	        this.shallow = source["shallow"];
	    }
	}
	export class CommandLogEntry {
	    when: number;
	    cmd: string;
	    dir: string;
	    ok: boolean;
	    output: string;
	
	    static createFrom(source: any = {}) {
	        return new CommandLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.when = source["when"];
	        this.cmd = source["cmd"];
	        this.dir = source["dir"];
	        this.ok = source["ok"];
	        this.output = source["output"];
	    }
	}
	export class Commit {
	    hash: string;
	    short: string;
	    parents: string[];
	    author: string;
	    email: string;
	    date: number;
	    subject: string;
	    body: string;
	    refs: string;
	
	    static createFrom(source: any = {}) {
	        return new Commit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.short = source["short"];
	        this.parents = source["parents"];
	        this.author = source["author"];
	        this.email = source["email"];
	        this.date = source["date"];
	        this.subject = source["subject"];
	        this.body = source["body"];
	        this.refs = source["refs"];
	    }
	}
	export class CommitFile {
	    path: string;
	    oldPath?: string;
	    status: string;
	    additions: number;
	    deletions: number;
	    binary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CommitFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.oldPath = source["oldPath"];
	        this.status = source["status"];
	        this.additions = source["additions"];
	        this.deletions = source["deletions"];
	        this.binary = source["binary"];
	    }
	}
	export class CommitDetail {
	    commit: Commit;
	    files: CommitFile[];
	    totalAdd: number;
	    totalDel: number;
	    pushed: boolean;
	    detachedWarn: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CommitDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.commit = this.convertValues(source["commit"], Commit);
	        this.files = this.convertValues(source["files"], CommitFile);
	        this.totalAdd = source["totalAdd"];
	        this.totalDel = source["totalDel"];
	        this.pushed = source["pushed"];
	        this.detachedWarn = source["detachedWarn"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CommonConfigKey {
	    key: string;
	    desc: string;
	
	    static createFrom(source: any = {}) {
	        return new CommonConfigKey(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.desc = source["desc"];
	    }
	}
	export class ConfigEntry {
	    key: string;
	    value: string;
	    scope: string;
	    active: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.scope = source["scope"];
	        this.active = source["active"];
	    }
	}
	export class ConfigList {
	    global: ConfigEntry[];
	    local: ConfigEntry[];
	    system: ConfigEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ConfigList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.global = this.convertValues(source["global"], ConfigEntry);
	        this.local = this.convertValues(source["local"], ConfigEntry);
	        this.system = this.convertValues(source["system"], ConfigEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CredentialInfo {
	    id: string;
	    host: string;
	    username: string;
	    label: string;
	    scope: string;
	    repoPath?: string;
	    createdAt: number;
	    lastUsed: number;
	
	    static createFrom(source: any = {}) {
	        return new CredentialInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.host = source["host"];
	        this.username = source["username"];
	        this.label = source["label"];
	        this.scope = source["scope"];
	        this.repoPath = source["repoPath"];
	        this.createdAt = source["createdAt"];
	        this.lastUsed = source["lastUsed"];
	    }
	}
	export class DetectResult {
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
	
	    static createFrom(source: any = {}) {
	        return new DetectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.isRepo = source["isRepo"];
	        this.repoRoot = source["repoRoot"];
	        this.inSubdir = source["inSubdir"];
	        this.isBare = source["isBare"];
	        this.branch = source["branch"];
	        this.detached = source["detached"];
	        this.remoteCount = source["remoteCount"];
	        this.changed = source["changed"];
	        this.staged = source["staged"];
	        this.untracked = source["untracked"];
	        this.empty = source["empty"];
	    }
	}
	export class DiffLine {
	    kind: number;
	    oldNo: number;
	    newNo: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new DiffLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.oldNo = source["oldNo"];
	        this.newNo = source["newNo"];
	        this.text = source["text"];
	    }
	}
	export class DiffHunk {
	    header: string;
	    oldStart: number;
	    oldLines: number;
	    newStart: number;
	    newLines: number;
	    lines: DiffLine[];
	
	    static createFrom(source: any = {}) {
	        return new DiffHunk(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.header = source["header"];
	        this.oldStart = source["oldStart"];
	        this.oldLines = source["oldLines"];
	        this.newStart = source["newStart"];
	        this.newLines = source["newLines"];
	        this.lines = this.convertValues(source["lines"], DiffLine);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiffFile {
	    path: string;
	    oldPath?: string;
	    status: string;
	    isBinary: boolean;
	    adds: number;
	    dels: number;
	    hunks: DiffHunk[];
	    tooLarge: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiffFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.oldPath = source["oldPath"];
	        this.status = source["status"];
	        this.isBinary = source["isBinary"];
	        this.adds = source["adds"];
	        this.dels = source["dels"];
	        this.hunks = this.convertValues(source["hunks"], DiffHunk);
	        this.tooLarge = source["tooLarge"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class DiffResult {
	    files: DiffFile[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiffResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], DiffFile);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FileChange {
	    path: string;
	    origPath?: string;
	    code: string;
	    untracked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.origPath = source["origPath"];
	        this.code = source["code"];
	        this.untracked = source["untracked"];
	    }
	}
	export class GitVersion {
	    version: string;
	    major: number;
	    minor: number;
	    ok: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GitVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.major = source["major"];
	        this.minor = source["minor"];
	        this.ok = source["ok"];
	    }
	}
	export class IdentityInfo {
	    name: string;
	    email: string;
	    nameLocal: boolean;
	    emailLocal: boolean;
	
	    static createFrom(source: any = {}) {
	        return new IdentityInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.email = source["email"];
	        this.nameLocal = source["nameLocal"];
	        this.emailLocal = source["emailLocal"];
	    }
	}
	export class PrunePreviewEntry {
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new PrunePreviewEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.branch = source["branch"];
	    }
	}
	export class ReflogEntry {
	    index: number;
	    hash: string;
	    short: string;
	    action: string;
	    when: number;
	
	    static createFrom(source: any = {}) {
	        return new ReflogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.hash = source["hash"];
	        this.short = source["short"];
	        this.action = source["action"];
	        this.when = source["when"];
	    }
	}
	
	export class RemoteInfo {
	    name: string;
	    fetchUrl: string;
	    pushUrl: string;
	    protocol: string;
	    host: string;
	    lastSync: number;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RemoteInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.fetchUrl = source["fetchUrl"];
	        this.pushUrl = source["pushUrl"];
	        this.protocol = source["protocol"];
	        this.host = source["host"];
	        this.lastSync = source["lastSync"];
	        this.isDefault = source["isDefault"];
	    }
	}
	export class RepoInfo {
	    path: string;
	    name: string;
	    branch: string;
	    detached: boolean;
	    remoteUrls: number;
	    gitVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new RepoInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.branch = source["branch"];
	        this.detached = source["detached"];
	        this.remoteUrls = source["remoteUrls"];
	        this.gitVersion = source["gitVersion"];
	    }
	}
	export class StashInfo {
	    index: number;
	    message: string;
	    branch: string;
	    when: number;
	    files: number;
	    adds: number;
	    dels: number;
	    filePaths: string[];
	
	    static createFrom(source: any = {}) {
	        return new StashInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.message = source["message"];
	        this.branch = source["branch"];
	        this.when = source["when"];
	        this.files = source["files"];
	        this.adds = source["adds"];
	        this.dels = source["dels"];
	        this.filePaths = source["filePaths"];
	    }
	}
	export class TagInfo {
	    name: string;
	    annotated: boolean;
	    hash: string;
	    commit: string;
	    subject: string;
	    when: number;
	
	    static createFrom(source: any = {}) {
	        return new TagInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.annotated = source["annotated"];
	        this.hash = source["hash"];
	        this.commit = source["commit"];
	        this.subject = source["subject"];
	        this.when = source["when"];
	    }
	}
	export class StatusSnapshot {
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
	
	    static createFrom(source: any = {}) {
	        return new StatusSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.isRepo = source["isRepo"];
	        this.branch = source["branch"];
	        this.upstream = source["upstream"];
	        this.detached = source["detached"];
	        this.ahead = source["ahead"];
	        this.behind = source["behind"];
	        this.staged = this.convertValues(source["staged"], FileChange);
	        this.unstaged = this.convertValues(source["unstaged"], FileChange);
	        this.untracked = this.convertValues(source["untracked"], FileChange);
	        this.conflicts = this.convertValues(source["conflicts"], FileChange);
	        this.stashCount = source["stashCount"];
	        this.inMerge = source["inMerge"];
	        this.inRebase = source["inRebase"];
	        this.inCherry = source["inCherry"];
	        this.inBisect = source["inBisect"];
	        this.rebaseStep = source["rebaseStep"];
	        this.noCommits = source["noCommits"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RepoOverview {
	    status: StatusSnapshot;
	    branches: BranchList;
	    tags: TagInfo[];
	    stashes: StashInfo[];
	    remotes: RemoteInfo[];
	    auth: AuthStatus;
	    gitVersion: GitVersion;
	    noCommits: boolean;
	    shallow: boolean;
	    identity: IdentityInfo;
	
	    static createFrom(source: any = {}) {
	        return new RepoOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = this.convertValues(source["status"], StatusSnapshot);
	        this.branches = this.convertValues(source["branches"], BranchList);
	        this.tags = this.convertValues(source["tags"], TagInfo);
	        this.stashes = this.convertValues(source["stashes"], StashInfo);
	        this.remotes = this.convertValues(source["remotes"], RemoteInfo);
	        this.auth = this.convertValues(source["auth"], AuthStatus);
	        this.gitVersion = this.convertValues(source["gitVersion"], GitVersion);
	        this.noCommits = source["noCommits"];
	        this.shallow = source["shallow"];
	        this.identity = this.convertValues(source["identity"], IdentityInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RepoRecord {
	    path: string;
	    name: string;
	    lastOpened: number;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new RepoRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.lastOpened = source["lastOpened"];
	        this.branch = source["branch"];
	    }
	}
	export class SSHKeyInfo {
	    id: string;
	    name: string;
	    path: string;
	    pubKey: string;
	    algo: string;
	    comment: string;
	    createdAt: number;
	    hasPassphrase: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SSHKeyInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.pubKey = source["pubKey"];
	        this.algo = source["algo"];
	        this.comment = source["comment"];
	        this.createdAt = source["createdAt"];
	        this.hasPassphrase = source["hasPassphrase"];
	    }
	}
	
	
	export class SystemPaths {
	    dataDir: string;
	    sshDir: string;
	    storageSecure: boolean;
	    storageNote: string;
	    sshAvailable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SystemPaths(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dataDir = source["dataDir"];
	        this.sshDir = source["sshDir"];
	        this.storageSecure = source["storageSecure"];
	        this.storageNote = source["storageNote"];
	        this.sshAvailable = source["sshAvailable"];
	    }
	}

}

