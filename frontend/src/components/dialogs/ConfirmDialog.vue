<script setup lang="ts">
// 全局分级确认对话框
import { computed } from "vue";
import { NModal } from "naive-ui";
import { useI18n } from "vue-i18n";
import { AlertTriangle, ShieldAlert } from "lucide-vue-next";
import { confirmState, settleConfirm, confirmCanSubmit } from "../../lib/confirm";
import { copyText } from "../../lib/format";

const { t } = useI18n();

const word = computed(() => confirmState.confirmWord);
const level = computed(() => confirmState.level);
const danger = computed(() => confirmState.danger || level.value >= 2);

async function doCopy(text: string) {
  if (await copyText(text)) {
    // 静默复制
  }
}
</script>

<template>
  <n-modal
    v-model:show="confirmState.open"
    :mask-closable="level < 3"
    :close-on-esc="level < 3"
    transform-origin="center"
  >
    <div class="confirm-card" :class="{ danger }">
      <div class="confirm-head">
        <div class="confirm-icon" :class="{ danger }">
          <ShieldAlert v-if="level >= 2" :size="18" />
          <AlertTriangle v-else :size="18" />
        </div>
        <div class="flex-1">
          <div class="confirm-title">{{ confirmState.title }}</div>
          <div class="confirm-level">
            <span class="badge" :class="level === 1 ? 'neutral' : 'danger'">
              {{ t("dialog.levelL" + level) }}
            </span>
          </div>
        </div>
      </div>

      <div class="confirm-body" v-if="confirmState.body">{{ confirmState.body }}</div>
      <div class="confirm-detail selectable mono" v-if="confirmState.detail" @dblclick="doCopy(confirmState.detail)">
        {{ confirmState.detail }}
        <button class="btn small ghost" style="margin-top: 6px" @click="doCopy(confirmState.detail)">
          {{ t("common.copyDetails") }}
        </button>
      </div>

      <!-- L3 风险勾选 -->
      <label v-if="level === 3" class="risk-check">
        <input type="checkbox" v-model="confirmState.checked" />
        <span>{{ confirmState.checkboxText || t("dialog.riskCheckbox") }}</span>
      </label>

      <!-- L2/L3 输入确认词 -->
      <div v-if="word" class="confirm-input">
        <div class="confirm-input-label">
          {{ t("dialog.typeToConfirm", { word }) }}
        </div>
        <input class="input mono" v-model="confirmState.input" :placeholder="word" spellcheck="false" />
      </div>

      <div class="confirm-actions">
        <button class="btn" @click="settleConfirm(false)">{{ confirmState.cancelText || t("common.cancel") }}</button>
        <button
          class="btn"
          :class="{ danger: danger, primary: !danger }"
          :disabled="!confirmCanSubmit()"
          @click="settleConfirm(true)"
        >
          {{ confirmState.confirmText || t("common.confirm") }}
        </button>
      </div>
    </div>
  </n-modal>
</template>

<style scoped>
.confirm-card {
  width: 460px;
  max-width: calc(100vw - 60px);
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: 14px;
  padding: 20px;
  box-shadow: var(--shadow);
}
.confirm-card.danger { border-color: rgba(244, 105, 110, 0.45); }
.confirm-head { display: flex; gap: 12px; align-items: center; }
.confirm-icon {
  width: 38px; height: 38px;
  border-radius: 10px;
  display: flex; align-items: center; justify-content: center;
  background: var(--accent-soft);
  color: var(--accent);
  flex-shrink: 0;
}
.confirm-icon.danger {
  background: var(--danger-soft);
  color: var(--danger);
}
.confirm-title { font-size: 14.5px; font-weight: 600; line-height: 1.4; }
.confirm-level { margin-top: 4px; }
.confirm-body {
  margin-top: 12px;
  font-size: 12.5px;
  color: var(--text-muted);
  line-height: 1.65;
  white-space: pre-wrap;
}
.confirm-detail {
  margin-top: 10px;
  font-size: 11.5px;
  background: var(--bg-soft);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 10px;
  max-height: 120px;
  overflow: auto;
  color: var(--text-muted);
  white-space: pre-wrap;
  word-break: break-all;
}
.risk-check {
  margin-top: 14px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
  cursor: pointer;
  font-size: 12.5px;
  color: var(--danger);
  line-height: 1.5;
}
.risk-check input { accent-color: var(--danger-strong); margin-top: 2px; }
.confirm-input { margin-top: 14px; }
.confirm-input-label { font-size: 12px; color: var(--text-muted); margin-bottom: 6px; }
.confirm-actions {
  margin-top: 18px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
