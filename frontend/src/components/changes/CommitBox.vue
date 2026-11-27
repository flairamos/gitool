<script setup lang="ts">
// 提交区：主题 + 正文、提交 / 提交并推送、amend 下拉（PRD 3.10）
import { ref, computed, nextTick, onMounted, onBeforeUnmount } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import { CornerDownLeft, ChevronUp, Send, Loader2 } from "lucide-vue-next";
import B, { tryCall } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { confirm } from "../../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const repo = useRepoStore();

const subject = ref("");
const body = ref("");
const committing = ref(false);
const amendMenu = ref(false);

const stagedCount = computed(() => repo.status.staged.length);
const conflicts = computed(() => repo.status.conflicts.length);
const canCommit = computed(() => subject.value.trim().length > 0 && stagedCount.value > 0 && conflicts.value === 0 && !committing.value);
const subjectTooLong = computed(() => subject.value.length > 72);

const amendOptions = computed(() => [
  { label: t("changes.amendMessage"), key: "msg" },
  { label: t("changes.amendAppend"), key: "append" },
]);

// HEAD 是否已推送（用于 amend 警示）
const headPushed = ref(false);
watchHead();

function watchHead() {
  // 从历史页取最近提交详情成本较高，改为在提交历史状态变化时查
  refreshPushed();
}

async function refreshPushed() {
  const cs = await B.GetCommitLog(1, 0, "", "", "", "", "");
  if (cs && cs.length > 0) {
    const d = await B.GetCommitDetail(cs[0].hash);
    headPushed.value = !!d?.pushed;
  } else {
    headPushed.value = false;
  }
}

onMounted(() => {
  window.addEventListener("gitool:cmd", onCmd);
  window.addEventListener("gitool:repo-updated", refreshPushed);
});
onBeforeUnmount(() => {
  window.removeEventListener("gitool:cmd", onCmd);
  window.removeEventListener("gitool:repo-updated", refreshPushed);
});

function onCmd(e: Event) {
  if ((e as CustomEvent).detail === "commit") doCommit(false);
}

function onSubjectKeydown(e: KeyboardEvent) {
  const el = e.target as HTMLTextAreaElement;
  nextTick(() => {
    el.style.height = "auto";
    el.style.height = Math.min(el.scrollHeight, 90) + "px";
  });
}

async function doCommit(andPush: boolean) {
  if (!subject.value.trim()) {
    app.toast("warning", t("changes.emptyMsgErr"));
    return;
  }
  if (repo.status.conflicts.length > 0) {
    app.toast("warning", t("changes.conflictGroup"));
    return;
  }
  committing.value = true;
  let err: string | null = null;
  if (andPush) {
    const [, e] = await tryCall(() => B.CommitAndPush(subject.value.trim(), body.value.trim()));
    err = e;
  } else {
    const [, e] = await tryCall(() => B.Commit(subject.value.trim(), body.value.trim()));
    err = e;
  }
  committing.value = false;
  if (err) {
    const l = err.toLowerCase();
    if (l.includes("please tell me who you are") || l.includes("user.name") || l.includes("user.email")) {
      app.toast("error", t("changes.noIdentity"), err, 8000);
      app.settingsOpen = true;
    } else if (andPush && err.startsWith("提交成功")) {
      app.toast("warning", t("common.success"), err, 7000);
    } else {
      app.toast("error", t("common.operationFailed"), err);
    }
    return;
  }
  const hash = await B.GetCommitLog(1, 0, "", "", "", "", "").then((cs) => cs?.[0]?.short ?? "");
  app.toast("success", t("changes.commitSuccess", { hash }) + (andPush ? " → ✓" : ""));
  subject.value = "";
  body.value = "";
  refreshPushed();
  window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
}

async function doAmend(kind: "msg" | "append") {
  const warn = kind === "msg"
    ? (headPushed.value ? t("changes.amendWarnPushed") : t("changes.amendWarnLocal"))
    : t("changes.amendAppendWarn");
  const ok = await confirm({
    title: kind === "msg" ? t("changes.amendMessage") : t("changes.amendAppend"),
    body: warn,
    level: headPushed.value ? 3 : 1,
    checkboxText: headPushed.value ? undefined : "",
    confirmText: t("common.confirm"),
  });
  if (!ok) return;
  committing.value = true;
  const [_, err] = kind === "msg"
    ? await tryCall(() => B.AmendMessage(subject.value.trim() || "(amended)", body.value.trim()))
    : await tryCall(() => B.AmendAppendStaged());
  committing.value = false;
  if (err) app.toast("error", t("common.operationFailed"), err);
  else app.toast("success", "✓ amend");
  refreshPushed();
  window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
}
</script>

<template>
  <div class="commit-box">
    <div class="cb-inputs">
      <textarea
        class="input commit-subject"
        v-model="subject"
        :placeholder="t('changes.commitSubjectPlaceholder')"
        rows="1"
        @keydown="onSubjectKeydown"
      ></textarea>
      <textarea
        class="input commit-body"
        v-model="body"
        :placeholder="t('changes.commitBodyPlaceholder')"
        rows="2"
      ></textarea>
      <div class="cb-hint" v-if="subjectTooLong">⚠ 主题行建议 ≤ 72 字符（{{ subject.length }}）</div>
    </div>
    <div class="cb-actions">
      <n-dropdown
        trigger="click"
        :options="amendOptions"
        @select="(k: any) => doAmend(k as any)"
        size="small"
        v-model:show="amendMenu"
      >
        <button class="btn ghost" :title="t('changes.amendMenu')" :disabled="committing">
          <ChevronUp :size="14" />
        </button>
      </n-dropdown>
      <button class="btn primary" :disabled="!canCommit" @click="doCommit(false)" :title="'Ctrl+Enter'">
        <Loader2 v-if="committing" :size="14" class="spin" />
        <CornerDownLeft v-else :size="14" />
        {{ t("changes.commitBtn") }}
        <span class="cb-count" v-if="stagedCount">{{ stagedCount }}</span>
      </button>
      <button class="btn success-btn" :disabled="!canCommit" @click="doCommit(true)" :title="t('changes.commitAndPush')">
        <Send :size="13" />
        {{ t("changes.commitAndPush") }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.commit-box {
  border-top: 1px solid var(--border);
  background: var(--bg-soft);
  padding: 10px 12px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.commit-subject { resize: none; overflow: hidden; min-height: 34px; max-height: 90px; font-size: 13px; }
.commit-body { resize: none; font-size: 12px; min-height: 44px; max-height: 120px; }
.cb-hint { font-size: 11px; color: var(--warning); margin-top: -4px; }
.cb-actions { display: flex; gap: 8px; align-items: center; justify-content: flex-end; }
.success-btn {
  background: var(--success-soft);
  border-color: rgba(62, 207, 154, 0.4);
  color: var(--success);
}
.success-btn:hover:not(:disabled) { background: rgba(62, 207, 154, 0.22); }
.success-btn:disabled { opacity: 0.45; cursor: not-allowed; }
.cb-count {
  font-size: 10px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 999px;
  padding: 0 6px;
  line-height: 15px;
}
</style>
