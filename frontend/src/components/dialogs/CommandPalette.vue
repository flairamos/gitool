<script setup lang="ts">
// Git 命令查询助手（Ctrl+K 命令面板，PRD 3.16）
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from "vue";
import { useI18n } from "vue-i18n";
import Fuse from "fuse.js";
import { Search, Copy, ExternalLink, ArrowRight, BookOpen } from "lucide-vue-next";
import B from "../../lib/api";
import { COMMAND_DB, CMD_CATEGORIES, type CmdDoc } from "../../lib/commands";
import { copyText } from "../../lib/format";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useUiStore } from "../../stores/ui";

const { t, locale } = useI18n();
const app = useAppStore();
const repo = useRepoStore();
const ui = useUiStore();

const query = ref("");
const cat = ref("all");
const selectedIdx = ref(0);
const inputEl = ref<HTMLInputElement | null>(null);
const listEl = ref<HTMLDivElement | null>(null);

const fuse = new Fuse(COMMAND_DB, {
  keys: [
    { name: "cmd", weight: 2 },
    { name: "keywords", weight: 3 },
    { name: "zh", weight: 1.5 },
    { name: "en", weight: 1 },
    { name: "syntax", weight: 0.5 },
  ],
  threshold: 0.35,
  ignoreLocation: true,
});

const results = computed<CmdDoc[]>(() => {
  let list: CmdDoc[];
  if (query.value.trim()) {
    list = fuse.search(query.value.trim()).map((r) => r.item);
  } else {
    list = [...COMMAND_DB];
  }
  if (cat.value !== "all") {
    list = list.filter((c) => c.cat === cat.value);
  }
  return list;
});

watchQueryEffects();
function watchQueryEffects() {
  // 输入即搜：重置选中
}

function catLabel(key: string): string {
  const c = CMD_CATEGORIES.find((x) => x.key === key);
  if (!c) return key;
  return locale.value === "zh-CN" ? c.zh : c.en;
}

function catClass(catKey: string): string {
  switch (catKey) {
    case "branch": return "accent";
    case "commit": return "success";
    case "sync": return "warning";
    case "undo": return "danger";
    case "remote": return "accent";
    case "tag": return "success";
    case "stash": return "warning";
    case "inspect": return "neutral";
    case "config": return "neutral";
    default: return "neutral";
  }
}

function riskLabel(r: string): string {
  if (r === "high") return t("palette.riskHigh");
  if (r === "mid") return t("palette.riskMid");
  return t("palette.riskLow");
}

async function copyCmd(c: CmdDoc) {
  if (await copyText(c.example)) app.toast("success", t("common.copied"), c.example);
}

function openDocs(c: CmdDoc) {
  const name = c.cmd.replace(/^git\s+/, "").split(/\s|:/)[0] || c.cmd;
  const base = c.cmd.startsWith("git ") ? `https://git-scm.com/docs/git-${name.replace(/\.gitignore.*/, "ignore").replace(/credential.*/, "credentials")}` : "https://git-scm.com/docs";
  B.OpenURL(base);
}

// 在工具中打开（跳转功能页）
function openInTool(c: CmdDoc) {
  if (!repo.open) {
    app.toast("warning", t("palette.openToolHere"));
    return;
  }
  const jump = c.jump;
  if (jump === "changes") ui.tab = "changes";
  else if (jump === "history") ui.tab = "history";
  else if (jump === "remotes") ui.tab = "remotes";
  else if (jump === "branches") ui.branchQuickOpen = true;
  else if (jump === "stash") ui.stashPanelOpen = true;
  else if (jump === "tags") ui.tagDialog = { open: true, ref: "" };
  else if (jump === "settings") app.settingsOpen = true;
  else if (jump === "sync-fetch" || jump === "sync-pull" || jump === "sync-push") {
    window.dispatchEvent(new CustomEvent("gitool:cmd", { detail: jump.replace("sync-", "") }));
  }
  app.paletteOpen = false;
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === "ArrowDown") {
    e.preventDefault();
    selectedIdx.value = Math.min(selectedIdx.value + 1, results.value.length - 1);
    scrollSelected();
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    selectedIdx.value = Math.max(selectedIdx.value - 1, 0);
    scrollSelected();
  } else if (e.key === "Enter") {
    e.preventDefault();
    const c = results.value[selectedIdx.value];
    if (c) copyCmd(c);
  } else if (e.key === "Escape") {
    app.paletteOpen = false;
  }
}

function scrollSelected() {
  nextTick(() => {
    const el = listEl.value?.querySelector(".cmd-card.selected");
    el?.scrollIntoView({ block: "nearest" });
  });
}

watchQuery();
function watchQuery() {
  // query 变化时重置选中
}

import { watch } from "vue";
watch([query, cat], () => {
  selectedIdx.value = 0;
});

onMounted(() => {
  nextTick(() => inputEl.value?.focus());
  window.addEventListener("keydown", onKeydown);
});
onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown));

function close() {
  app.paletteOpen = false;
}
</script>

<template>
  <div class="palette-mask" @click.self="close">
    <div class="palette-card">
      <div class="pal-search">
        <Search :size="16" class="text-faint" />
        <input
          ref="inputEl"
          class="pal-input"
          v-model="query"
          :placeholder="t('palette.placeholder')"
          spellcheck="false"
        />
        <span class="pal-esc">ESC</span>
      </div>

      <div class="pal-cats">
        <button
          v-for="c in CMD_CATEGORIES"
          :key="c.key"
          class="cat-btn"
          :class="{ active: cat === c.key }"
          @click="cat = c.key"
        >
          {{ locale === "zh-CN" ? c.zh : c.en }}
        </button>
        <span class="flex-1"></span>
        <span class="text-faint" style="font-size: 11px">{{ t("palette.resultsCount", { n: results.length }) }}</span>
      </div>

      <div class="pal-list" ref="listEl">
        <div v-if="results.length === 0" class="pal-empty">{{ t("palette.noResult") }}</div>
        <div
          v-for="(c, i) in results"
          :key="c.id"
          class="cmd-card"
          :class="{ selected: i === selectedIdx }"
          @mouseenter="selectedIdx = i"
          @click="copyCmd(c)"
        >
          <div class="cc-main">
            <div class="cc-line1">
              <span class="cc-cmd mono">{{ c.cmd }}</span>
              <span class="badge" :class="catClass(c.cat)">{{ catLabel(c.cat) }}</span>
              <span class="badge" :class="c.risk === 'high' ? 'danger' : c.risk === 'mid' ? 'warning' : 'success'">
                {{ t("palette.risk") }}: {{ riskLabel(c.risk) }}
              </span>
            </div>
            <div class="cc-desc">{{ locale === "zh-CN" ? c.zh : c.en }} <span v-if="locale === 'zh-CN'" class="text-faint">{{ c.en }}</span></div>
            <div class="cc-syntax mono text-faint">{{ c.syntax }}</div>
            <div class="cc-example mono"><span class="text-success">$</span> {{ c.example }}</div>
            <div class="cc-params" v-if="c.params.length > 0">
              <span v-for="p in c.params" :key="p" class="cc-param mono">{{ p }}</span>
            </div>
          </div>
          <div class="cc-actions">
            <button class="pal-act" :title="t('palette.copyCmd')" @click.stop="copyCmd(c)">
              <Copy :size="13" />
            </button>
            <button v-if="c.jump" class="pal-act accent" :title="t('palette.openInTool')" @click.stop="openInTool(c)">
              <ArrowRight :size="13" />
            </button>
            <button class="pal-act" :title="t('palette.docs')" @click.stop="openDocs(c)">
              <BookOpen :size="13" />
            </button>
          </div>
        </div>
      </div>

      <div class="pal-foot">
        <span><kbd>↑↓</kbd> {{ t("common.search") }}</span>
        <span><kbd>Enter</kbd> {{ t("palette.copyCmd") }}</span>
        <span><kbd>Esc</kbd> {{ t("common.close") }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.palette-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.55);
  z-index: 1900;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding-top: 8vh;
}
.palette-card {
  width: 720px;
  max-width: calc(100vw - 60px);
  max-height: 76vh;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 16px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: var(--shadow);
  animation: fadeIn 0.15s ease;
}
.pal-search {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--border);
}
.pal-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 14px;
  font-family: var(--sans);
}
.pal-input::placeholder { color: var(--text-faint); }
.pal-esc {
  font-size: 10px;
  color: var(--text-faint);
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  padding: 1px 5px;
}
.pal-cats {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-bottom: 1px solid var(--border);
  flex-wrap: wrap;
}
.cat-btn {
  border: 1px solid var(--border-strong);
  background: transparent;
  color: var(--text-muted);
  font-size: 11px;
  padding: 3px 10px;
  border-radius: 999px;
  cursor: pointer;
  font-family: var(--sans);
}
.cat-btn:hover { color: var(--text); border-color: var(--text-faint); }
.cat-btn.active { background: var(--accent-soft); color: var(--accent); border-color: var(--accent); }
.pal-list { flex: 1; overflow-y: auto; padding: 8px; }
.pal-empty { padding: 40px; text-align: center; color: var(--text-faint); font-size: 12.5px; }
.cmd-card {
  display: flex;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 10px;
  cursor: pointer;
  border: 1px solid transparent;
}
.cmd-card:hover, .cmd-card.selected { background: var(--surface-2); border-color: var(--border); }
.cmd-card.selected { border-color: var(--accent); }
.cc-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
.cc-line1 { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.cc-cmd { font-size: 13.5px; font-weight: 700; color: var(--text); }
.cc-desc { font-size: 12px; color: var(--text-muted); }
.cc-syntax { font-size: 11px; color: var(--text-faint); }
.cc-example { font-size: 11px; color: var(--text-muted); background: var(--bg-soft); border-radius: 6px; padding: 4px 8px; width: fit-content; }
.cc-params { display: flex; gap: 6px; flex-wrap: wrap; }
.cc-param {
  font-size: 10px;
  color: var(--text-faint);
  background: var(--surface-3);
  border-radius: 4px;
  padding: 1px 6px;
}
.cc-actions { display: flex; flex-direction: column; gap: 5px; flex-shrink: 0; }
.pal-act {
  display: inline-flex;
  padding: 6px;
  border-radius: 7px;
  border: 1px solid var(--border-strong);
  background: var(--surface);
  color: var(--text-muted);
  cursor: pointer;
}
.pal-act:hover { color: var(--text); border-color: var(--text-faint); }
.pal-act.accent:hover { color: var(--accent); border-color: var(--accent); }
.pal-foot {
  display: flex;
  gap: 18px;
  padding: 9px 16px;
  border-top: 1px solid var(--border);
  color: var(--text-faint);
  font-size: 11px;
}
.pal-foot kbd {
  background: var(--surface-3);
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  padding: 0 5px;
  font-size: 10px;
  font-family: var(--mono);
}
</style>
