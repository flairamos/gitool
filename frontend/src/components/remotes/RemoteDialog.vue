<script setup lang="ts">
// 远程添加/编辑对话框（与认证绑定流程一致 PRD 3.2/3.6）
import { ref, computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { NModal } from "naive-ui";
import { Cloud, Lock } from "lucide-vue-next";
import B, { tryCall, type CredentialInfo } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const editing = computed(() => !!ui.remoteDialog.editName);
const name = ref(ui.remoteDialog.editName || "origin");
const url = ref(ui.remoteDialog.url);
const parsed = ref<{ protocol: string; host: string }>({ protocol: "", host: "" });
const submitting = ref(false);
const creds = ref<CredentialInfo[]>([]);

watch(url, async (u) => {
  const res = await B.ParseRemoteURL(u);
  parsed.value = { protocol: res.protocol || "", host: res.host || "" };
});
watch(
  () => ui.remoteDialog.open,
  async () => {
    creds.value = (await B.GetCredentials()) ?? [];
  },
  { immediate: true }
);

const urlValid = computed(() => {
  const u = url.value.trim();
  return /^https:\/\/.+/.test(u) || /^ssh:\/\/.+/.test(u) || /^[\w.-]+@[\w.-]+:[\w./-]+$/.test(u) || /^[.\w/-]+$/.test(u);
});
const canSubmit = computed(() => {
  if (submitting.value) return false;
  if (!name.value.trim()) return false;
  if (!urlValid.value) return false;
  return true;
});

async function submit() {
  if (!canSubmit.value) return;
  submitting.value = true;
  let err: string | null = null;
  if (editing.value) {
    [, err] = await tryCall(() => B.SetRemoteURL(name.value.trim(), url.value.trim()));
  } else {
    [, err] = await tryCall(() => B.AddRemote(name.value.trim(), url.value.trim()));
  }
  submitting.value = false;
  if (err) {
    app.toast("error", t("common.error"), err);
    return;
  }
  app.toast("success", editing.value ? t("remotes.remoteUpdated") : t("remotes.remoteAdded"));
  ui.remoteDialog = { open: false, editName: "", url: "" };
  await repo.refreshAll();
  // 添加成功后建议立即获取
  if (!editing.value) {
    window.dispatchEvent(new CustomEvent("gitool:guide", { detail: "fetch-new-remote" }));
  }
}

function close() {
  ui.remoteDialog = { open: false, editName: "", url: "" };
}

async function goCredSettings() {
  close();
  app.settingsOpen = true;
}
</script>

<template>
  <n-modal :show="true" @mask-click="close" transform-origin="center">
    <div class="dlg-card">
      <div class="dlg-head">
        <Cloud :size="15" class="text-accent" />
        <b>{{ editing ? t("remotes.edit") : t("remotes.add") }}</b>
      </div>
      <div class="dlg-body">
        <label class="dlg-label">{{ t("remotes.name") }}</label>
        <input class="input mono" v-model="name" :disabled="editing" spellcheck="false" />
        <div class="dlg-hint" v-if="editing">{{ t("remotes.renameWarn") }}</div>

        <label class="dlg-label">{{ t("remotes.url") }}</label>
        <input
          class="input mono"
          v-model="url"
          :placeholder="t('remotes.urlPlaceholder')"
          spellcheck="false"
          autofocus
          @keydown.enter="submit"
        />
        <div class="url-parse" v-if="url">
          <span class="badge" :class="parsed.protocol === 'ssh' ? 'accent' : parsed.protocol === 'https' ? 'success' : 'danger'">
            {{ parsed.protocol.toUpperCase() || "?" }}
          </span>
          <span class="mono text-faint">{{ parsed.host }}</span>
          <span class="dlg-err" v-if="parsed.protocol === 'http'">{{ t("remotes.httpForbidden") }}</span>
        </div>

        <div class="cred-hint" v-if="parsed.protocol === 'https'">
          <Lock :size="12" />
          <span>
            {{ t("auth.credPatHint") }}
          </span>
          <button class="btn small" @click="goCredSettings">{{ t("auth.credentials") }} →</button>
        </div>
        <div class="cred-hint" v-else-if="parsed.protocol === 'ssh'">
          <Lock :size="12" />
          <span>{{ t("auth.addKeyGuide") }}</span>
          <button class="btn small" @click="goCredSettings">{{ t("auth.sshKeys") }} →</button>
        </div>
      </div>
      <div class="dlg-actions">
        <button class="btn" @click="close">{{ t("common.cancel") }}</button>
        <button class="btn primary" :disabled="!canSubmit" @click="submit">
          <Cloud :size="13" /> {{ t("common.confirm") }}
        </button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.dlg-card {
  width: 500px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 20px;
  box-shadow: var(--shadow);
}
.dlg-head { display: flex; align-items: center; gap: 8px; font-size: 14px; }
.dlg-body { margin-top: 16px; display: flex; flex-direction: column; gap: 6px; }
.dlg-label { font-size: 12px; color: var(--text-muted); margin-top: 8px; }
.dlg-hint { font-size: 11px; color: var(--text-faint); margin-top: 4px; }
.url-parse { display: flex; align-items: center; gap: 8px; margin-top: 6px; font-size: 11px; }
.dlg-err { font-size: 11px; color: var(--danger); }
.cred-hint {
  margin-top: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 12px;
  background: var(--accent-soft);
  border-radius: 8px;
  font-size: 11.5px;
  color: var(--text-muted);
  line-height: 1.5;
}
.cred-hint span { flex: 1; }
.dlg-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 18px; }
</style>
