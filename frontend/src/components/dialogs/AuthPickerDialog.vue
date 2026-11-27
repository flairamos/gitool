<script setup lang="ts">
// 认证身份选择器（PRD 3.2）：本仓库专用 / 仅本次临时使用
import { ref, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { X, KeyRound, Lock, CheckCircle2 } from "lucide-vue-next";
import B, { tryCall, type CredentialInfo, type SSHKeyInfo } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const mode = ref<"repo" | "once">(ui.authPicker.mode);
const creds = ref<CredentialInfo[]>([]);
const keys = ref<SSHKeyInfo[]>([]);
const currentCred = ref("");
const currentKey = ref("");
const busy = ref(false);

onMounted(async () => {
  creds.value = (await B.GetCredentials()) ?? [];
  keys.value = (await B.GetSSHKeys()) ?? [];
  const ov = await B.GetRepoAuthOverride();
  currentCred.value = ov.credential || "";
  currentKey.value = ov.sshkey || "";
});

async function pickCred(id: string) {
  if (busy.value) return;
  busy.value = true;
  let err: string | null = null;
  if (mode.value === "repo") {
    [, err] = await tryCall(() => B.SetRepoCredentialOverride(id));
    if (!err) await tryCall(() => B.SetRepoSSHKeyOverride(""));
  } else {
    B.SetOnceCredential(id);
  }
  busy.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", mode.value === "repo" ? t("palette.appliedRepo") : t("palette.appliedOnce"));
  await repo.refreshAll();
  close();
}

async function pickKey(id: string) {
  if (busy.value) return;
  busy.value = true;
  let err: string | null = null;
  if (mode.value === "repo") {
    [, err] = await tryCall(() => B.SetRepoSSHKeyOverride(id));
    if (!err) await tryCall(() => B.SetRepoCredentialOverride(""));
  } else {
    B.SetOnceSSHKey(id);
  }
  busy.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", mode.value === "repo" ? t("palette.appliedRepo") : t("palette.appliedOnce"));
  await repo.refreshAll();
  close();
}

async function resetToGlobal() {
  if (busy.value) return;
  busy.value = true;
  await tryCall(() => B.SetRepoCredentialOverride(""));
  await tryCall(() => B.SetRepoSSHKeyOverride(""));
  busy.value = false;
  app.toast("success", t("auth.appliedRepo"));
  await repo.refreshAll();
  close();
}

function close() {
  ui.authPicker = { open: false, mode: "repo" };
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <KeyRound :size="15" class="text-accent" />
        <b>{{ t("palette.pickTitle") }}</b>
        <div class="flex-1"></div>
        <button class="icon-x" @click="close"><X :size="15" /></button>
      </div>
      <div class="mode-banner" :class="mode">{{ mode === "repo" ? t("palette.pickRepo") : t("palette.pickOnce") }}</div>

      <div class="sec-label">{{ t("palette.credSection") }}</div>
      <div class="opt-list">
        <button class="opt-row" :disabled="busy" @click="resetToGlobal" v-if="mode === 'repo'">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="text-accent">
            <circle cx="12" cy="12" r="9"/>
            <path d="M3 12h18M12 3c2.5 3 2.5 15 0 18M12 3c-2.5 3-2.5 15 0 18"/>
          </svg>
          <span class="opt-main">
            <b>{{ t("auth.useGlobal") }}</b>
            <span class="text-faint" style="font-size: 11px">{{ t("auth.current") }}: {{ repo.auth.credLabel || t("workbench.authNone") }}</span>
          </span>
        </button>
        <button
          v-for="c in creds"
          :key="c.id"
          class="opt-row"
          :class="{ current: mode === 'repo' && currentCred === c.id }"
          :disabled="busy"
          @click="pickCred(c.id)"
        >
          <Lock :size="14" class="text-faint" />
          <span class="opt-main">
            <b class="mono">{{ c.username }} · {{ c.host }}</b>
            <span class="text-faint" style="font-size: 11px">
              {{ c.scope === "global" ? t("common.global") : t("common.local") }}
            </span>
          </span>
          <CheckCircle2 v-if="mode === 'repo' && currentCred === c.id" :size="14" class="text-success" />
        </button>
        <div v-if="creds.length === 0" class="empty-line">{{ t("auth.noCreds") }}</div>
      </div>

      <div class="sec-label">{{ t("palette.keySection") }}</div>
      <div class="opt-list">
        <button
          v-for="k in keys"
          :key="k.id"
          class="opt-row"
          :class="{ current: mode === 'repo' && currentKey === k.id }"
          :disabled="busy"
          @click="pickKey(k.id)"
        >
          <KeyRound :size="14" class="text-faint" />
          <span class="opt-main">
            <b class="mono">{{ k.name }}</b>
            <span class="text-faint" style="font-size: 11px">{{ k.algo }}{{ k.hasPassphrase ? " · 🔒" : "" }}</span>
          </span>
          <CheckCircle2 v-if="mode === 'repo' && currentKey === k.id" :size="14" class="text-success" />
        </button>
        <div v-if="keys.length === 0" class="empty-line">{{ t("auth.noKeys") }}</div>
      </div>

      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" @click="app.settingsOpen = true; close()">
          {{ t("auth.credAdd") }} →
        </button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 480px;
  max-height: 80vh;
  overflow-y: auto;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 18px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.icon-x {
  border: none; background: transparent; color: var(--text-faint);
  cursor: pointer; display: inline-flex; padding: 4px; border-radius: 6px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.mode-banner {
  margin-top: 12px;
  padding: 9px 12px;
  border-radius: 8px;
  font-size: 12px;
  line-height: 1.5;
}
.mode-banner.repo { background: var(--accent-soft); color: var(--accent); }
.mode-banner.once { background: var(--warning-soft); color: var(--warning); }
.sec-label {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--text-faint);
  margin: 14px 0 6px;
}
.opt-list { display: flex; flex-direction: column; gap: 5px; }
.opt-row {
  display: flex; align-items: center; gap: 10px;
  padding: 9px 12px;
  border: 1px solid var(--border-strong);
  border-radius: 9px;
  background: var(--surface-2);
  color: var(--text);
  cursor: pointer;
  text-align: left;
  font-family: var(--sans);
  font-size: 12.5px;
  transition: border-color 0.12s;
}
.opt-row:hover:not(:disabled) { border-color: var(--accent); }
.opt-row.current { border-color: var(--success); }
.opt-row:disabled { opacity: 0.5; cursor: wait; }
.opt-main { flex: 1; display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.empty-line { color: var(--text-faint); font-size: 11.5px; padding: 6px; }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 16px; }
</style>
