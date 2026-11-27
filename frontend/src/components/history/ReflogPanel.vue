<script setup lang="ts">
// reflog 时间线侧栏（PRD 3.14 第五层找回）
import { ref, onMounted, computed } from "vue";
import { useI18n } from "vue-i18n";
import { NDropdown } from "naive-ui";
import { History, GitBranch, Play, X } from "lucide-vue-next";
import B, { tryCall, type ReflogEntry } from "../../lib/api";
import { useAppStore } from "../../stores/app";
import { useUiStore } from "../../stores/ui";
import { relTime } from "../../lib/format";
import { confirm } from "../../lib/confirm";

const { t } = useI18n();
const app = useAppStore();
const ui = useUiStore();

const entries = ref<ReflogEntry[]>([]);
const loading = ref(true);

onMounted(async () => {
  const [es] = await tryCall(() => B.GetReflog());
  entries.value = es ?? [];
  loading.value = false;
});

const menu = ref<{ show: boolean; x: number; y: number; e: ReflogEntry | null }>({
  show: false, x: 0, y: 0, e: null,
});

const menuOpts = computed(() => [
  { label: t("history.reflogBranch"), key: "branch", icon: () => h(GitBranch, { size: 13 }) },
  { label: t("history.reflogCheckout"), key: "checkout", icon: () => h(Play, { size: 13 }) },
]);

import { h } from "vue";

async function onMenu(key: string) {
  const e = menu.value.e;
  if (!e) return;
  if (key === "branch") {
    const name = "recover-" + e.short;
    const ok = await confirm({
      title: t("history.reflogBranch"),
      body: `${name} → ${e.short} (${e.action})`,
      level: 1,
      confirmText: t("common.confirm"),
    });
    if (!ok) return;
    const [, err] = await tryCall(() => B.RecoverCreateBranch(name, e.hash));
    if (err) app.toast("error", t("common.error"), err);
    else {
      app.toast("success", t("branches.created", { name }));
      ui.reflogOpen = false;
      window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
    }
  } else if (key === "checkout") {
    const ok = await confirm({
      title: t("history.reflogCheckout"),
      body: t("history.checkoutDetachedWarn"),
      level: 1,
      confirmText: t("common.confirm"),
    });
    if (!ok) return;
    const [, err] = await tryCall(() => B.RecoverCheckout(e.hash));
    if (err) app.toast("error", t("common.error"), err);
    else {
      ui.reflogOpen = false;
      window.dispatchEvent(new CustomEvent("gitool:repo-updated"));
    }
  }
}

function actionLabel(action: string): string {
  const i = action.indexOf(":");
  return i > 0 ? action.slice(0, i) : action;
}
function actionDetail(action: string): string {
  const i = action.indexOf(":");
  return i > 0 ? action.slice(i + 1).trim() : "";
}
</script>

<template>
  <div class="reflog-panel">
    <div class="rp-head">
      <History :size="14" class="text-accent" />
      <b>{{ t("history.reflogTitle") }}</b>
      <div class="flex-1"></div>
      <button class="icon-x" @click="ui.reflogOpen = false"><X :size="14" /></button>
    </div>
    <div class="rp-hint">{{ t("history.reflogHint") }}</div>
    <div class="rp-body">
      <div v-if="loading" class="rp-loading">{{ t("common.loading") }}</div>
      <div v-else-if="entries.length === 0" class="rp-loading">{{ t("history.reflogEmpty") }}</div>
      <div
        v-for="e in entries"
        :key="e.index"
        class="rp-row"
        @contextmenu.prevent="menu = { show: true, x: $event.clientX, y: $event.clientY, e }"
      >
        <span class="rp-idx mono">HEAD@{ {{ e.index }} }</span>
        <div class="rp-info">
          <span class="rp-action">{{ actionLabel(e.action) }}</span>
          <span class="rp-detail ellipsis">{{ actionDetail(e.action) }}</span>
        </div>
        <span class="rp-hash mono text-faint">{{ e.short }}</span>
        <span class="rp-time">{{ relTime(e.when) }}</span>
      </div>
    </div>
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="menu.x"
      :y="menu.y"
      :options="menuOpts"
      :show="menu.show"
      :on-clickoutside="() => (menu.show = false)"
      @select="(k: string) => { menu.show = false; onMenu(k) }"
      size="small"
    />
  </div>
</template>

<style scoped>
.reflog-panel {
  width: 280px;
  flex-shrink: 0;
  border-left: 1px solid var(--border);
  background: var(--bg-soft);
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.rp-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px 8px;
  font-size: 13px;
}
.icon-x {
  border: none;
  background: transparent;
  color: var(--text-faint);
  cursor: pointer;
  display: inline-flex;
  padding: 3px;
  border-radius: 5px;
}
.icon-x:hover { background: var(--surface-3); color: var(--text); }
.rp-hint {
  font-size: 11px;
  color: var(--text-faint);
  padding: 0 14px 10px;
  border-bottom: 1px solid var(--border);
  line-height: 1.6;
}
.rp-body { flex: 1; overflow-y: auto; padding: 6px; }
.rp-loading { padding: 24px; text-align: center; color: var(--text-faint); font-size: 12px; }
.rp-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 6px;
  cursor: context-menu;
  font-size: 11.5px;
}
.rp-row:hover { background: var(--surface-2); }
.rp-idx { color: var(--accent); font-size: 10.5px; flex-shrink: 0; width: 62px; }
.rp-info { flex: 1; min-width: 0; display: flex; flex-direction: column; }
.rp-action { font-size: 11px; font-weight: 600; }
.rp-detail { font-size: 10px; color: var(--text-faint); }
.rp-hash { font-size: 10px; }
.rp-time { font-size: 10px; color: var(--text-faint); flex-shrink: 0; }
</style>
