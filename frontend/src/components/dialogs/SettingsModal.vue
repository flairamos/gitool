<script setup lang="ts">
// 设置中心（PRD 3.3 / 3.4）：外观语言 / 克隆偏好 / 行为 / 安全（凭据+SSH）/ Git配置 / 高级 / 关于
import { ref, computed, watch, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import {
  X, Palette, Download, GitMerge, ShieldCheck, Settings2, Wrench, Info,
  Plus, Trash2, Star, KeyRound, Copy, RefreshCw, Lock, CheckCircle2, XCircle, FolderOpen,
} from "lucide-vue-next";
import B, { tryCall, type AppSettings, type ConfigList, type ConfigEntry, type CredentialInfo, type SSHKeyInfo, type SystemPaths, type GitVersion } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { relTime } from "../../lib/format";
import { confirm } from "../../lib/confirm";
import { copyText } from "../../lib/format";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();

type Section = "appearance" | "clone" | "behavior" | "security" | "gitconfig" | "advanced" | "about";
const section = ref<Section>("appearance");
const nav = computed(() => [
  { key: "appearance", label: t("settings.navAppearance"), icon: Palette },
  { key: "clone", label: t("settings.navClone"), icon: Download },
  { key: "behavior", label: t("settings.navBehavior"), icon: GitMerge },
  { key: "security", label: t("settings.navSecurity"), icon: ShieldCheck },
  { key: "gitconfig", label: t("settings.navGitConfig"), icon: Settings2 },
  { key: "advanced", label: t("settings.navAdvanced"), icon: Wrench },
  { key: "about", label: t("settings.navAbout"), icon: Info },
]);

// 本地设置副本（保存按钮 / 即时保存）
const st = ref<AppSettings>({ ...app.settings });
watch(
  () => app.settings,
  (v) => (st.value = { ...v }),
  { deep: true, immediate: true }
);

async function patch(p: Partial<AppSettings>) {
  await app.saveSettings(p);
  st.value = { ...app.settings };
  app.toast("success", t("settings.saved"), undefined, 1600);
}

// ---------------------------------------------------------------- Git 配置
const configList = ref<ConfigList | null>(null);
const commonKeys = ref<{ key: string; desc: string }[]>([]);
const configLoading = ref(false);

async function loadConfig() {
  configLoading.value = true;
  const [cl] = await tryCall(() => B.GetConfigList());
  configList.value = cl;
  commonKeys.value = (await B.GetCommonConfigKeys()) ?? [];
  configLoading.value = false;
}

const addForm = ref({ open: false, key: "", value: "", scope: repo.open ? "local" : "global" });

// ---------------------------------------------------------------- 独立身份开关（PRD 3.3 / S5）
const identity = computed(() => repo.overview?.identity ?? { name: "", email: "", nameLocal: false, emailLocal: false });
const idName = ref("");
const idEmail = ref("");
const idEditing = ref(false);

function toggleIdentity(on: boolean) {
  if (on) {
    // 开启：预填当前生效身份，等待用户修改保存
    idName.value = identity.value.name;
    idEmail.value = identity.value.email;
    idEditing.value = true;
  } else {
    // 关闭：清除仓库级覆盖，回退继承全局
    tryCall(() => B.SetLocalIdentity("", "")).then(([_, err]) => {
      if (err) app.toast("error", t("common.error"), err);
      else {
        app.toast("success", t("identity.saved"));
        idEditing.value = false;
        repo.refreshAll();
        loadConfig();
      }
    });
  }
}

async function saveIdentity() {
  const [, err] = await tryCall(() => B.SetLocalIdentity(idName.value.trim(), idEmail.value.trim()));
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("identity.saved"));
  idEditing.value = false;
  repo.refreshAll();
  loadConfig();
}
async function addConfig() {
  const [, err] = await tryCall(() => B.SetConfig(addForm.value.key.trim(), addForm.value.value, addForm.value.scope));
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", t("settings.configAdded"));
  addForm.value = { open: false, key: "", value: "", scope: addForm.value.scope };
  loadConfig();
}

async function deleteConfig(e: ConfigEntry) {
  const isLocal = e.scope === "LOCAL";
  const ok = await confirm({
    title: t("settings.configDeleteConfirm", { key: e.key }),
    body: (isLocal ? t("settings.configDeleteBody", { active: e.active }) : t("settings.configDeleteBodyGlobal")),
    level: isLocal ? 1 : 2,
    confirmWord: isLocal ? "" : e.key,
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.UnsetConfig(e.key, isLocal ? "local" : "global"));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("settings.configDeleted"));
    loadConfig();
  }
}

async function editConfigValue(e: ConfigEntry, newValue: string) {
  if (newValue === e.value) return;
  const [, err] = await tryCall(() => B.SetConfig(e.key, newValue, e.scope === "GLOBAL" ? "global" : "local"));
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("settings.configAdded"));
    loadConfig();
  }
}

// ---------------------------------------------------------------- 安全：凭据
const creds = ref<CredentialInfo[]>([]);
const credForm = ref({ open: false, host: "", username: "", password: "", label: "", scope: "global" });
const storagePaths = ref<SystemPaths | null>(null);

async function loadCreds() {
  creds.value = (await B.GetCredentials()) ?? [];
  storagePaths.value = await B.GetSystemPaths();
}

async function saveCred() {
  const f = credForm.value;
  const [, err] = await tryCall(() => B.SaveCredential(f.host.trim(), f.username.trim(), f.password, f.label.trim(), f.scope));
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", "✓");
  credForm.value = { open: false, host: "", username: "", password: "", label: "", scope: credForm.value.scope };
  loadCreds();
}

async function deleteCred(c: CredentialInfo) {
  const ok = await confirm({
    title: t("auth.credDeleteConfirm", { label: c.username + "@" + c.host }),
    body: t("auth.credDeleteBody"),
    level: 2,
    confirmWord: c.host,
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  await tryCall(() => B.DeleteCredential(c.id));
  loadCreds();
}

async function clearAllCreds() {
  const ok = await confirm({
    title: t("settings.clearCredentials"),
    body: t("settings.clearCredentialsWarn"),
    level: 2,
    confirmWord: t("settings.clearCredentialsWord"),
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  const [, err] = await tryCall(() => B.ClearCredentials());
  if (err) app.toast("error", t("common.error"), err);
  else {
    app.toast("success", t("settings.credentialsCleared"));
    loadCreds();
  }
}

async function setDefaultCred(id: string) {
  await patch({ defaultCredId: id });
  loadCreds();
}

// ---------------------------------------------------------------- 安全：SSH
const keys = ref<SSHKeyInfo[]>([]);
const genForm = ref({ open: false, name: "", algo: "ed25519", comment: "", passphrase: "" });
const impForm = ref({ open: false, name: "", path: "" });
const testForm = ref({ keyId: "", host: "", running: false, result: "", ok: false });
const copiedKeyId = ref("");

async function loadKeys() {
  keys.value = (await B.GetSSHKeys()) ?? [];
}

async function generateKey() {
  const f = genForm.value;
  submitting.value = true;
  const [k, err] = await tryCall(() => B.GenerateSSHKey(f.name.trim(), f.algo, f.comment.trim(), f.passphrase));
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  genForm.value = { open: false, name: "", algo: "ed25519", comment: "", passphrase: "" };
  app.toast("success", t("auth.keyGenerated"));
  loadKeys();
  if (k) {
    copiedKeyId.value = k.id;
    setTimeout(() => (copiedKeyId.value = ""), 4000);
  }
}

async function importKey() {
  submitting.value = true;
  const [k, err] = await tryCall(() => B.ImportSSHKey(impForm.value.name.trim(), impForm.value.path));
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  impForm.value = { open: false, name: "", path: "" };
  app.toast("success", "✓");
  loadKeys();
}

async function pickKeyFile() {
  const p = await B.SelectFile(t("auth.sshImportPick"));
  if (p) impForm.value.path = p;
}

async function deleteKey(k: SSHKeyInfo) {
  const ok = await confirm({
    title: t("auth.keyDeleteConfirm", { name: k.name }),
    body: t("auth.keyDeleteBody"),
    level: 2,
    confirmWord: k.name,
    confirmText: t("common.delete"),
  });
  if (!ok) return;
  // 询问是否同时删除文件
  const delFiles = await confirm({
    title: t("auth.keyDeleteFiles"),
    body: k.path,
    level: 1,
    confirmText: t("common.confirm"),
  });
  const [, err] = await tryCall(() => B.DeleteSSHKey(k.id, delFiles));
  if (err) app.toast("error", t("common.error"), err);
  else loadKeys();
}

async function testConnection() {
  testForm.value.running = true;
  testForm.value.result = "";
  const [res, err] = await tryCall(() => B.TestSSHConnection(testForm.value.keyId, testForm.value.host.trim()));
  testForm.value.running = false;
  if (err) {
    testForm.value.ok = false;
    testForm.value.result = err;
    app.toast("error", t("auth.testFail"), err);
  } else {
    testForm.value.ok = true;
    testForm.value.result = res ?? t("auth.testOk");
    app.toast("success", t("auth.testOk"), res);
  }
}

async function copyPubKey(k: SSHKeyInfo) {
  if (await copyText(k.pubKey)) {
    copiedKeyId.value = k.id;
    setTimeout(() => (copiedKeyId.value = ""), 2000);
  }
}

async function setDefaultKey(id: string) {
  await patch({ defaultKeyId: id });
  loadKeys();
}

const submitting = ref(false);

// ---------------------------------------------------------------- 高级
const cmdLog = ref<{ when: number; cmd: string; ok: boolean; output: string }[]>([]);
async function loadCmdLog() {
  cmdLog.value = (await B.GetCommandLog()) ?? [];
}

async function resetAll() {
  const ok = await confirm({
    title: t("settings.resetAll"),
    body: t("settings.resetAllWarn"),
    level: 2,
    confirmWord: t("settings.resetAllWord"),
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  await patch({
    language: "system", theme: "dark", cloneDir: "", shallowClone: false,
    autoStageAll: false, confirmPush: true, pullStrategy: "", pullAutoFetch: true,
    defaultBranch: "", commandLog: false, confirmStrategyAsked: false,
  });
}

// ---------------------------------------------------------------- 关于
const gitV = ref<GitVersion | null>(null);
onMounted(async () => {
  loadConfig();
  loadCreds();
  loadKeys();
  gitV.value = await B.GetGitVersion();
});

watch(section, (s) => {
  if (s === "gitconfig") loadConfig();
  if (s === "advanced") loadCmdLog();
});

function close() {
  app.settingsOpen = false;
}
function pickCloneDir() {
  B.SelectDirectory(t("settings.cloneDir")).then(async (p) => {
    if (p) await patch({ cloneDir: p });
  });
}
</script>

<template>
  <div class="settings-mask">
    <div class="settings-card">
      <div class="set-head">
        <b>{{ t("settings.title") }}</b>
        <div class="flex-1"></div>
        <button class="icon-x" @click="close"><X :size="16" /></button>
      </div>
      <div class="set-body">
        <!-- 左侧导航 -->
        <div class="set-nav">
          <button
            v-for="n in nav"
            :key="n.key"
            class="nav-item"
            :class="{ active: section === n.key }"
            @click="section = n.key as Section"
          >
            <component :is="n.icon" :size="14" />
            {{ n.label }}
          </button>
        </div>

        <!-- 右侧内容 -->
        <div class="set-content">
          <!-- 外观与语言 -->
          <template v-if="section === 'appearance'">
            <div class="field-row">
              <div class="field-info">
                <b>{{ t("settings.language") }}</b>
              </div>
              <select class="input" style="width: 200px" :value="st.language" @change="patch({ language: ($event.target as HTMLSelectElement).value })">
                <option value="system">{{ t("settings.languageSystem") }}</option>
                <option value="zh-CN">中文（简体）</option>
                <option value="en-US">English</option>
              </select>
            </div>
            <div class="field-row">
              <div class="field-info">
                <b>{{ t("settings.theme") }}</b>
                <span>{{ t("settings.diffThemeNote") }}</span>
              </div>
              <select class="input" style="width: 200px" :value="st.theme" @change="patch({ theme: ($event.target as HTMLSelectElement).value })">
                <option value="dark">{{ t("settings.themeDark") }}</option>
                <option value="light">{{ t("settings.themeLight") }}</option>
                <option value="system">{{ t("settings.themeSystem") }}</option>
              </select>
            </div>
          </template>

          <!-- 克隆偏好 -->
          <template v-else-if="section === 'clone'">
            <div class="field-row">
              <div class="field-info">
                <b>{{ t("settings.cloneDir") }}</b>
                <span class="mono text-faint">{{ st.cloneDir || "—" }}</span>
              </div>
              <button class="btn" @click="pickCloneDir">
                <FolderOpen :size="13" /> {{ t("settings.cloneDirPick") }}
              </button>
            </div>
            <div class="field-row">
              <div class="field-info"><b>{{ t("settings.shallowDefault") }}</b></div>
              <input type="checkbox" class="switch" :checked="st.shallowClone" @change="patch({ shallowClone: ($event.target as HTMLInputElement).checked })" />
            </div>
          </template>

          <!-- 提交与拉取 -->
          <template v-else-if="section === 'behavior'">
            <div class="field-row">
              <div class="field-info"><b>{{ t("settings.autoStageAll") }}</b></div>
              <input type="checkbox" class="switch" :checked="st.autoStageAll" @change="patch({ autoStageAll: ($event.target as HTMLInputElement).checked })" />
            </div>
            <div class="field-row">
              <div class="field-info"><b>{{ t("settings.confirmPush") }}</b></div>
              <input type="checkbox" class="switch" :checked="st.confirmPush" @change="patch({ confirmPush: ($event.target as HTMLInputElement).checked })" />
            </div>
            <div class="field-row column">
              <div class="field-info"><b>{{ t("settings.pullStrategy") }}</b></div>
              <div class="radio-col">
                <label class="radio-row" :class="{ active: st.pullStrategy === '' }">
                  <input type="radio" :checked="st.pullStrategy === ''" @change="patch({ pullStrategy: '' })" />
                  <span>{{ t("settings.pullStrategyAsk") }}</span>
                </label>
                <label class="radio-row" :class="{ active: st.pullStrategy === 'merge' }">
                  <input type="radio" :checked="st.pullStrategy === 'merge'" @change="patch({ pullStrategy: 'merge' })" />
                  <span>{{ t("settings.pullMerge") }}</span>
                </label>
                <label class="radio-row" :class="{ active: st.pullStrategy === 'rebase' }">
                  <input type="radio" :checked="st.pullStrategy === 'rebase'" @change="patch({ pullStrategy: 'rebase' })" />
                  <span>{{ t("settings.pullRebase") }}</span>
                </label>
              </div>
            </div>
            <div class="field-row">
              <div class="field-info"><b>{{ t("settings.pullAutoFetch") }}</b></div>
              <input type="checkbox" class="switch" :checked="st.pullAutoFetch" @change="patch({ pullAutoFetch: ($event.target as HTMLInputElement).checked })" />
            </div>
          </template>

          <!-- 安全 -->
          <template v-else-if="section === 'security'">
            <div class="storage-status" v-if="storagePaths">
              <ShieldCheck v-if="storagePaths.storageSecure" :size="14" class="text-success" />
              <XCircle v-else :size="14" class="text-warning" />
              <span>
                {{ t("settings.storageStatus") }}:
                <b>{{ storagePaths.storageSecure ? t("settings.storageSecure") : t("settings.storageInsecure") }}</b>
                <span v-if="!storagePaths.storageSecure" class="text-warning"> — {{ storagePaths.storageNote }}</span>
              </span>
            </div>

            <!-- HTTPS 凭据 -->
            <div class="sub-title">{{ t("auth.credentials") }}</div>
            <div class="cred-list">
              <div v-if="creds.length === 0" class="empty-line">{{ t("auth.noCreds") }}</div>
              <div v-for="c in creds" :key="c.id" class="cred-row">
                <Lock :size="13" class="text-faint" />
                <div class="cred-main">
                  <span class="mono">{{ c.username }} · {{ c.host }}</span>
                  <span class="cred-meta">
                    <span class="badge" :class="c.scope === 'global' ? 'accent' : 'neutral'">
                      {{ c.scope === "global" ? t("common.global") : t("common.local") }}
                    </span>
                    <span class="badge neutral">{{ t("auth.credMasked") }}</span>
                    <span class="text-faint" style="font-size: 10.5px">{{ relTime(c.lastUsed || c.createdAt) }}</span>
                  </span>
                </div>
                <button class="btn small ghost" v-if="st.defaultCredId === c.id" disabled>
                  <Star :size="12" class="text-warning" /> {{ t("auth.isDefaultCred") }}
                </button>
                <button class="btn small ghost" v-else @click="setDefaultCred(c.id)" :title="t('auth.setDefaultCred')">
                  <Star :size="12" />
                </button>
                <button class="btn small ghost danger" @click="deleteCred(c)"><Trash2 :size="12" /></button>
              </div>
            </div>
            <button class="btn" @click="credForm.open = true">
              <Plus :size="13" /> {{ t("auth.credAdd") }}
            </button>
            <div v-if="credForm.open" class="cred-form">
              <div class="cf-grid">
                <div>
                  <label>{{ t("auth.credHost") }}</label>
                  <input class="input mono" v-model="credForm.host" :placeholder="t('auth.credHostPlaceholder')" spellcheck="false" />
                </div>
                <div>
                  <label>{{ t("auth.credUsername") }}</label>
                  <input class="input" v-model="credForm.username" spellcheck="false" />
                </div>
                <div class="cf-wide">
                  <label>{{ t("auth.credPassword") }}</label>
                  <input class="input mono" type="password" v-model="credForm.password" />
                </div>
                <div>
                  <label>{{ t("auth.credLabel") }}</label>
                  <input class="input" v-model="credForm.label" :placeholder="t('auth.credLabelPlaceholder')" />
                </div>
                <div>
                  <label>{{ t("auth.credScope") }}</label>
                  <select class="input" v-model="credForm.scope" :disabled="!repo.open">
                    <option value="global">{{ t("common.global") }}</option>
                    <option value="repo" :disabled="!repo.open">{{ t("common.local") }}</option>
                  </select>
                </div>
              </div>
              <div class="pat-hint">{{ t("auth.credPatHint") }}</div>
              <label class="check-line">
                <input type="checkbox" checked disabled />
                <span>{{ t("auth.credRemember") }}</span>
              </label>
              <div class="dlg-actions">
                <button class="btn" @click="credForm.open = false">{{ t("common.cancel") }}</button>
                <button class="btn primary" :disabled="!credForm.host || !credForm.username || !credForm.password" @click="saveCred">
                  {{ t("common.save") }}
                </button>
              </div>
            </div>

            <!-- SSH 密钥 -->
            <div class="sub-title">{{ t("auth.sshKeys") }}</div>
            <div class="cred-list">
              <div v-if="keys.length === 0" class="empty-line">{{ t("auth.noKeys") }}</div>
              <div v-for="k in keys" :key="k.id" class="cred-row key-row">
                <KeyRound :size="13" class="text-faint" />
                <div class="cred-main">
                  <span class="mono">{{ k.name }}</span>
                  <span class="cred-meta">
                    <span class="badge accent">{{ k.algo }}</span>
                    <span class="badge neutral" v-if="k.hasPassphrase">🔒</span>
                    <span class="mono text-faint key-path">{{ k.path }}</span>
                  </span>
                  <div class="pub-line mono" v-if="k.pubKey">
                    <span class="ellipsis">{{ k.pubKey.slice(0, 60) }}…</span>
                    <button class="btn small ghost" @click="copyPubKey(k)">
                      <Copy :size="11" /> {{ copiedKeyId === k.id ? t("common.copied") : t("auth.copyPubKey") }}
                    </button>
                  </div>
                  <!-- 连接测试 -->
                  <div class="test-line" v-if="testForm.keyId === k.id">
                    <input class="input mono" style="width: 160px" v-model="testForm.host" :placeholder="t('auth.testHostPlaceholder')" spellcheck="false" />
                    <button class="btn small" :disabled="testForm.running || !testForm.host" @click="testConnection">
                      <RefreshCw :size="11" :class="{ spin: testForm.running }" /> {{ t("auth.keyTest") }}
                    </button>
                    <span v-if="testForm.ok" class="text-success" style="font-size: 11px">✓ {{ t("auth.testOk") }}</span>
                    <span v-else-if="testForm.result" class="text-danger ellipsis" style="font-size: 11px; max-width: 220px" :title="testForm.result">{{ t("auth.testFail") }}</span>
                  </div>
                </div>
                <button class="btn small ghost" v-if="st.defaultKeyId === k.id" disabled>
                  <Star :size="12" class="text-warning" /> {{ t("auth.isDefaultKey") }}
                </button>
                <button class="btn small ghost" v-else @click="setDefaultKey(k.id)" :title="t('auth.keySetDefault')">
                  <Star :size="12" />
                </button>
                <button class="btn small" @click="testForm.keyId = testForm.keyId === k.id ? '' : k.id">
                  {{ t("auth.keyTest") }}
                </button>
                <button class="btn small ghost danger" @click="deleteKey(k)"><Trash2 :size="12" /></button>
              </div>
            </div>
            <div class="key-actions">
              <button class="btn" @click="genForm.open = true; genForm.comment = ''">
                <KeyRound :size="13" /> {{ t("auth.keyGenerate") }}
              </button>
              <button class="btn" @click="impForm.open = true">
                <Plus :size="13" /> {{ t("auth.keyImport") }}
              </button>
              <a class="link-btn" href="#" @click.prevent="B.OpenURL('https://docs.github.com/authentication/connecting-to-github-with-ssh')">
                {{ t("auth.openGithubSettings") }}
              </a>
              <a class="link-btn" href="#" @click.prevent="B.OpenURL('https://docs.gitlab.com/ee/user/ssh.html')">
                {{ t("auth.openGitlabSettings") }}
              </a>
            </div>

            <!-- 生成表单 -->
            <div v-if="genForm.open" class="cred-form">
              <div class="cf-grid">
                <div>
                  <label>{{ t("auth.keyName") }}</label>
                  <input class="input mono" v-model="genForm.name" placeholder="gitool_ed25519" spellcheck="false" />
                </div>
                <div>
                  <label>{{ t("auth.keyAlgo") }}</label>
                  <select class="input" v-model="genForm.algo">
                    <option value="ed25519">{{ t("auth.keyAlgoEd25519") }}</option>
                    <option value="rsa">{{ t("auth.keyAlgoRsa") }}</option>
                  </select>
                </div>
                <div class="cf-wide">
                  <label>{{ t("auth.keyComment") }}</label>
                  <input class="input" v-model="genForm.comment" placeholder="user@example.com" />
                </div>
                <div class="cf-wide">
                  <label>{{ t("auth.keyPassphrase") }}</label>
                  <input class="input mono" type="password" v-model="genForm.passphrase" />
                </div>
              </div>
              <div class="pat-hint">{{ t("auth.keyPassphraseHint") }}</div>
              <div class="dlg-actions">
                <button class="btn" @click="genForm.open = false">{{ t("common.cancel") }}</button>
                <button class="btn primary" :disabled="submitting" @click="generateKey">
                  <RefreshCw v-if="submitting" :size="12" class="spin" />
                  {{ t("auth.keyGenerate") }}
                </button>
              </div>
            </div>

            <!-- 导入表单 -->
            <div v-if="impForm.open" class="cred-form">
              <div class="cf-grid">
                <div>
                  <label>{{ t("auth.keyName") }}</label>
                  <input class="input mono" v-model="impForm.name" spellcheck="false" />
                </div>
                <div class="cf-wide">
                  <label>{{ t("auth.keyPath") }}</label>
                  <div class="adv-path">
                    <input class="input mono" v-model="impForm.path" readonly @click="pickKeyFile" />
                    <button class="btn small" @click="pickKeyFile">{{ t("common.browse") }}</button>
                  </div>
                </div>
              </div>
              <div class="dlg-actions">
                <button class="btn" @click="impForm.open = false">{{ t("common.cancel") }}</button>
                <button class="btn primary" :disabled="!impForm.path" @click="importKey">{{ t("common.confirm") }}</button>
              </div>
            </div>
          </template>

          <!-- Git 配置 -->
          <template v-else-if="section === 'gitconfig'">
            <p class="section-desc">{{ t("settings.gitConfigDesc") }}</p>

            <!-- 本仓库独立身份快捷开关（PRD 3.3 / 场景 S5） -->
            <div class="identity-card" v-if="repo.open">
              <div class="id-head">
                <b>{{ t("identity.title") }}</b>
                <label class="switch-line">
                  <input
                    type="checkbox"
                    class="switch"
                    :checked="identity.nameLocal || identity.emailLocal"
                    @change="toggleIdentity(($event.target as HTMLInputElement).checked)"
                  />
                </label>
              </div>
              <p class="id-desc">{{ t("identity.desc") }}</p>
              <div class="id-form" v-if="identity.nameLocal || identity.emailLocal || idEditing">
                <div class="cf-grid">
                  <div>
                    <label>{{ t("identity.name") }}</label>
                    <input class="input" v-model="idName" spellcheck="false" placeholder="work-name" />
                  </div>
                  <div>
                    <label>{{ t("identity.email") }}</label>
                    <input class="input mono" v-model="idEmail" spellcheck="false" placeholder="work{'@'}company.com" />
                  </div>
                </div>
                <div class="dlg-actions">
                  <button class="btn primary small" :disabled="!idName && !idEmail" @click="saveIdentity">
                    {{ t("common.save") }}
                  </button>
                </div>
                <div class="text-faint" style="font-size: 11px">
                  {{ t("settings.configSource") }}: <span class="badge neutral">LOCAL</span>
                  <template v-if="!identity.nameLocal && !identity.emailLocal">
                    → {{ t("common.inherited") }}: <span class="mono">{{ identity.name }} &lt;{{ identity.email }}&gt;</span>
                  </template>
                </div>
              </div>
              <div v-else class="text-faint" style="font-size: 11.5px">
                {{ t("common.inherited") }}: <span class="mono">{{ identity.name || "—" }} &lt;{{ identity.email || "—" }}&gt;</span>
              </div>
            </div>

            <div class="config-toolbar">
              <button class="btn primary small" @click="addForm.open = !addForm.open; addForm.scope = repo.open ? addForm.scope : 'global'">
                <Plus :size="12" /> {{ t("settings.addConfig") }}
              </button>
              <span class="text-faint" style="font-size: 11px" v-if="addForm.open">
                <select class="input" style="height: 24px; width: auto; font-size: 11px" v-model="addForm.scope" :disabled="!repo.open">
                  <option value="global">GLOBAL</option>
                  <option value="local" :disabled="!repo.open">LOCAL</option>
                </select>
              </span>
            </div>
            <div v-if="addForm.open" class="add-form">
              <div class="af-row">
                <select class="input" style="width: 200px" v-if="false"></select>
                <input class="input mono" style="flex: 1" v-model="addForm.key" :placeholder="t('settings.configKey')" list="common-keys" spellcheck="false" />
                <input class="input mono" style="flex: 1" v-model="addForm.value" :placeholder="t('settings.configValue')" @keydown.enter="addConfig" />
                <button class="btn primary small" :disabled="!addForm.key" @click="addConfig">{{ t("common.save") }}</button>
              </div>
              <datalist id="common-keys">
                <option v-for="k in commonKeys" :key="k.key" :value="k.key">{{ k.desc }}</option>
              </datalist>
            </div>

            <!-- 全局配置 -->
            <div class="config-group">
              <div class="cg-head">
                <span class="badge accent">GLOBAL</span>
                <b>{{ t("settings.gitConfigGlobalGroup") }}</b>
              </div>
              <div v-if="configList" class="config-rows">
                <div v-for="e in configList.global" :key="e.key" class="config-row">
                  <span class="cr-key mono">{{ e.key }}</span>
                  <input
                    class="input mono cr-value"
                    :value="e.value"
                    @change="editConfigValue(e, ($event.target as HTMLInputElement).value)"
                    spellcheck="false"
                  />
                  <span class="cr-source">
                    <span class="badge neutral">{{ e.scope }}</span>
                    <span class="badge accent" v-if="e.active !== e.value">→ {{ e.active }}</span>
                  </span>
                  <button class="icon-btn-d" @click="deleteConfig(e)"><Trash2 :size="12" /></button>
                </div>
                <div v-if="configList.global.length === 0" class="empty-line">{{ t("common.empty") }}</div>
              </div>
            </div>

            <!-- 仓库配置 -->
            <div class="config-group" :class="{ disabled: !repo.open }">
              <div class="cg-head">
                <span class="badge neutral">LOCAL</span>
                <b>{{ t("settings.gitConfigLocalGroup") }}</b>
              </div>
              <div v-if="!repo.open" class="empty-line">{{ t("settings.gitConfigLocalDisabled") }}</div>
              <div v-else-if="configList" class="config-rows">
                <div v-for="e in configList.local" :key="e.key" class="config-row">
                  <span class="cr-key mono">{{ e.key }}</span>
                  <input
                    class="input mono cr-value"
                    :value="e.value"
                    @change="editConfigValue(e, ($event.target as HTMLInputElement).value)"
                    spellcheck="false"
                  />
                  <span class="cr-source">
                    <span class="badge neutral">{{ e.scope }}</span>
                  </span>
                  <button class="icon-btn-d" @click="deleteConfig(e)"><Trash2 :size="12" /></button>
                </div>
                <div v-if="configList.local.length === 0" class="empty-line">{{ t("common.empty") }}</div>
              </div>
            </div>
          </template>

          <!-- 高级 -->
          <template v-else-if="section === 'advanced'">
            <div class="field-row">
              <div class="field-info">
                <b>{{ t("settings.commandLog") }}</b>
              </div>
              <input type="checkbox" class="switch" :checked="st.commandLog" @change="patch({ commandLog: ($event.target as HTMLInputElement).checked })" />
            </div>
            <div class="field-row">
              <div class="field-info">
                <b>{{ t("settings.defaultBranch") }}</b>
                <span>init.defaultBranch · {{ t("settings.linkedKey") }}</span>
              </div>
              <input
                class="input mono"
                style="width: 180px"
                :value="st.defaultBranch"
                @change="patch({ defaultBranch: ($event.target as HTMLInputElement).value })"
                spellcheck="false"
              />
            </div>
            <div class="sub-title" style="margin-top: 18px">{{ t("settings.commandLogTitle") }}</div>
            <button class="btn small" @click="loadCmdLog"><RefreshCw :size="12" /> {{ t("common.refresh") }}</button>
            <div class="cmd-log mono">
              <div v-if="cmdLog.length === 0" class="empty-line">{{ t("settings.commandLogEmpty") }}</div>
              <div v-for="(l, i) in cmdLog.slice().reverse()" :key="i" class="cmd-row" :class="{ fail: !l.ok }">
                <span class="cmd-time">{{ new Date(l.when * 1000).toLocaleTimeString() }}</span>
                <span class="cmd-text">{{ l.cmd }}</span>
              </div>
            </div>
            <div class="danger-zone">
              <button class="btn danger" @click="clearAllCreds">
                <Trash2 :size="13" /> {{ t("settings.clearCredentials") }}
              </button>
              <button class="btn danger" @click="resetAll">{{ t("settings.resetAll") }}</button>
            </div>
          </template>

          <!-- 关于 -->
          <template v-else>
            <div class="about">
              <img src="../../assets/logo.svg" style="width: 52px; height: 52px; border-radius: 12px" />
              <div class="about-name">git<span class="brand-gradient">ool</span></div>
              <div class="text-faint" style="font-size: 11.5px">{{ t("common.tagline") }}</div>
              <div class="about-rows">
                <div class="about-row"><span>{{ t("settings.aboutVersion") }}</span><span class="mono">1.0.0</span></div>
                <div class="about-row">
                  <span>{{ t("settings.aboutGit") }}</span>
                  <span class="mono" :class="gitV?.ok ? 'text-success' : 'text-danger'">{{ gitV?.version || "?" }}</span>
                </div>
                <div class="about-row">
                  <span>{{ t("settings.aboutDataDir") }}</span>
                  <span class="mono text-faint ellipsis" style="max-width: 260px">{{ app.dataDir }}</span>
                </div>
              </div>
              <div class="text-faint" style="font-size: 10.5px; margin-top: 8px">{{ t("settings.aboutAuthLink") }} · git-scm.com/docs</div>
              <button class="btn small" style="margin-top: 12px" @click="B.OpenInExplorer(app.dataDir)">
                <FolderOpen :size="12" /> {{ t("settings.openDataDir") }}
              </button>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1600;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px;
}
.settings-card {
  width: 920px;
  max-width: calc(100vw - 80px);
  height: 640px;
  max-height: calc(100vh - 80px);
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: var(--shadow);
}
.set-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 18px;
  border-bottom: 1px solid var(--border);
  font-size: 15px;
}
.icon-x {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  display: inline-flex;
  padding: 4px;
  border-radius: 6px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.set-body { flex: 1; display: flex; min-height: 0; }
.set-nav {
  width: 190px;
  border-right: 1px solid var(--border);
  padding: 10px 8px;
  background: var(--bg-soft);
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow-y: auto;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 32px;
  padding: 0 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  font-size: 12.5px;
  font-family: var(--sans);
  cursor: pointer;
  text-align: left;
}
.nav-item:hover { background: var(--surface-2); color: var(--text); }
.nav-item.active { background: var(--accent-soft); color: var(--accent); font-weight: 600; }
.set-content {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding: 18px 22px;
}
.field-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 12px 0;
  border-bottom: 1px solid var(--border);
}
.field-row.column { flex-direction: column; align-items: stretch; }
.field-info { display: flex; flex-direction: column; gap: 3px; font-size: 13px; }
.field-info span { font-size: 11px; color: var(--text-faint); }
.switch { width: 36px; height: 20px; accent-color: var(--accent); cursor: pointer; }
.radio-col { display: flex; flex-direction: column; gap: 6px; }
.radio-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-muted);
  cursor: pointer;
  padding: 6px 10px;
  border-radius: 8px;
}
.radio-row:hover { background: var(--surface-2); }
.radio-row.active { color: var(--text); background: var(--surface-2); }
.radio-row input { accent-color: var(--accent); }

.sub-title {
  font-size: 12.5px;
  font-weight: 700;
  margin: 16px 0 8px;
  display: flex;
  align-items: center;
  gap: 6px;
}
.section-desc { color: var(--text-muted); font-size: 12px; margin: 0 0 10px; line-height: 1.6; }

.cred-list { display: flex; flex-direction: column; gap: 6px; margin-bottom: 10px; }
.cred-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 9px 12px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.cred-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; font-size: 12.5px; }
.cred-meta { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.key-path { font-size: 10px; }
.pub-line { display: flex; align-items: center; gap: 8px; font-size: 10.5px; color: var(--text-faint); }
.empty-line { color: var(--text-faint); font-size: 12px; padding: 8px 4px; }
.cred-form, .add-form {
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px;
  margin-bottom: 12px;
}
.cf-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.cf-grid label { display: block; font-size: 11px; color: var(--text-muted); margin-bottom: 4px; }
.cf-wide { grid-column: span 2; }
.pat-hint { font-size: 11px; color: var(--warning); margin-top: 8px; }
.check-line { display: flex; align-items: center; gap: 6px; font-size: 11.5px; color: var(--text-muted); margin-top: 8px; }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 12px; }
.key-actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.link-btn { font-size: 11.5px; color: var(--accent); text-decoration: none; }
.link-btn:hover { text-decoration: underline; }
.adv-path { display: flex; gap: 6px; }
.test-line { display: flex; align-items: center; gap: 8px; }
.test-line .input { height: 24px; font-size: 11px; }

.identity-card {
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 14px;
  margin-bottom: 14px;
}
.id-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
}
.switch-line { display: inline-flex; }
.id-desc {
  font-size: 11px;
  color: var(--text-faint);
  margin: 6px 0 8px;
  line-height: 1.5;
}
.id-form { margin-top: 6px; }
.config-toolbar { display: flex; align-items: center; gap: 8px; margin-bottom: 10px; }
.af-row { display: flex; gap: 8px; }
.config-group { margin-bottom: 16px; }
.config-group.disabled { opacity: 0.5; }
.cg-head { display: flex; align-items: center; gap: 8px; font-size: 12.5px; margin-bottom: 8px; }
.config-rows { display: flex; flex-direction: column; gap: 4px; }
.config-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 5px 8px;
  border-radius: 7px;
}
.config-row:hover { background: var(--surface-2); }
.cr-key { width: 220px; flex-shrink: 0; font-size: 11.5px; color: var(--accent); }
.cr-value { height: 26px; font-size: 11.5px; flex: 1; }
.cr-source { display: flex; gap: 4px; align-items: center; flex-shrink: 0; }
.icon-btn-d {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  display: inline-flex;
  padding: 3px;
  border-radius: 5px;
}
.icon-btn-d:hover { color: var(--danger); background: var(--danger-soft); }

.cmd-log {
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 8px 10px;
  max-height: 180px;
  overflow-y: auto;
  margin: 10px 0;
  font-size: 10.5px;
}
.cmd-row { display: flex; gap: 10px; padding: 2px 0; color: var(--text-muted); }
.cmd-row.fail .cmd-text { color: var(--danger); }
.cmd-time { color: var(--text-faint); flex-shrink: 0; }
.cmd-text { word-break: break-all; }

.danger-zone { display: flex; gap: 10px; margin-top: 16px; padding-top: 14px; border-top: 1px dashed var(--danger); }

.about { display: flex; flex-direction: column; align-items: center; padding-top: 30px; }
.about-name { font-size: 22px; font-weight: 700; margin: 12px 0 2px; }
.about-rows { margin-top: 18px; width: 380px; display: flex; flex-direction: column; }
.about-row {
  display: flex;
  justify-content: space-between;
  padding: 8px 4px;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
  color: var(--text-muted);
}
</style>
