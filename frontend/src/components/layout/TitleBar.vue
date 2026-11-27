<script setup lang="ts">
// 自定义无边框标题栏（拖拽区 + 窗口控制）
import { ref, onMounted } from "vue";
import { useAppStore } from "../../stores/app";
import { useRepoStore } from "../../stores/repo";
import { useI18n } from "vue-i18n";
import { Settings, Minus, Square, X, Copy, Moon, Sun, Languages, Search } from "lucide-vue-next";
import logoUrl from "../../assets/logo.svg";
import { copyText } from "../../lib/format";

const app = useAppStore();
const repo = useRepoStore();
const { t } = useI18n();
const maximized = ref(false);

async function toggleMax() {
  app.winMaximize();
  maximized.value = !maximized.value;
}

function cycleLang() {
  const next = app.locale === "zh-CN" ? "en-US" : "zh-CN";
  app.saveSettings({ language: next });
}

function toggleTheme() {
  app.saveSettings({ theme: app.isDark ? "light" : "dark" });
}

async function copyRepoPath() {
  if (await copyText(repo.path)) app.toast("success", t("common.copied"));
}
</script>

<template>
  <div class="titlebar drag-region">
    <div class="tb-left">
      <img :src="logoUrl" class="tb-logo no-drag" draggable="false" />
      <span class="tb-name">git<span class="tb-dot">ool</span></span>
      <template v-if="repo.open">
        <span class="tb-sep"></span>
        <span class="tb-repo no-drag" @contextmenu.prevent="copyRepoPath" :title="repo.path">
          {{ repo.name }}
        </span>
        <span class="tb-branch no-drag" v-if="repo.currentBranch">
          <svg width="10" height="10" viewBox="0 0 16 16" fill="none">
            <circle cx="4" cy="4" r="2.4" stroke="currentColor" stroke-width="1.6"/>
            <circle cx="12" cy="4" r="2.4" stroke="currentColor" stroke-width="1.6"/>
            <circle cx="4" cy="12" r="2.4" stroke="currentColor" stroke-width="1.6"/>
            <path d="M4 6.5V9.5M6.5 4H9.5" stroke="currentColor" stroke-width="1.6"/>
          </svg>
          {{ repo.currentBranch || t("workbench.detachedHead") }}
        </span>
      </template>
    </div>

    <div class="tb-right no-drag">
      <button class="tb-btn" @click="app.paletteOpen = true" :title="t('palette.title') + ' (Ctrl+K)'">
        <Search :size="14" />
      </button>
      <button class="tb-btn" @click="cycleLang" :title="t('settings.language')">
        <span class="tb-lang">{{ app.locale === "zh-CN" ? "EN" : "中" }}</span>
      </button>
      <button class="tb-btn" @click="toggleTheme" :title="t('settings.theme')">
        <Sun v-if="app.isDark" :size="14" />
        <Moon v-else :size="14" />
      </button>
      <button class="tb-btn" @click="app.settingsOpen = true" :title="t('settings.title')">
        <Settings :size="14" />
      </button>
      <span class="tb-divider"></span>
      <button class="tb-btn" @click="app.winMinimize()"><Minus :size="14" /></button>
      <button class="tb-btn" @click="toggleMax"><Square :size="12" /></button>
      <button class="tb-btn tb-close" @click="app.winClose()"><X :size="14" /></button>
    </div>
  </div>
</template>

<style scoped>
.titlebar {
  height: var(--titlebar-h);
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--bg-soft);
  border-bottom: 1px solid var(--border);
  padding-left: 10px;
  flex-shrink: 0;
}
.tb-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.tb-logo {
  width: 18px;
  height: 18px;
  border-radius: 5px;
}
.tb-name {
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.01em;
}
.tb-dot {
  color: var(--accent);
}
.tb-sep {
  width: 1px;
  height: 14px;
  background: var(--border-strong);
  margin: 0 2px;
}
.tb-repo {
  font-size: 12px;
  color: var(--text-muted);
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}
.tb-repo:hover { color: var(--text); }
.tb-branch {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--accent);
  background: var(--accent-soft);
  padding: 2px 8px;
  border-radius: 999px;
  max-width: 200px;
  overflow: hidden;
  white-space: nowrap;
}
.tb-right {
  display: flex;
  align-items: center;
  height: 100%;
}
.tb-btn {
  width: 40px;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
  transition: all 0.12s;
}
.tb-btn:hover { background: var(--surface-2); color: var(--text); }
.tb-close:hover { background: #e5484d; color: #fff; }
.tb-lang { font-size: 11px; font-weight: 600; }
.tb-divider {
  width: 1px;
  height: 16px;
  background: var(--border-strong);
  margin: 0 4px;
}
</style>
