import { createI18n } from "vue-i18n";
import zhCN from "./zh-CN";
import enUS from "./en-US";

export type Locale = "zh-CN" | "en-US";

const i18n = createI18n({
  legacy: false,
  locale: "zh-CN",
  fallbackLocale: "zh-CN",
  messages: {
    "zh-CN": zhCN,
    "en-US": enUS,
  },
});

export function detectSystemLocale(): Locale {
  const lang = (navigator.language || "zh-CN").toLowerCase();
  if (lang.startsWith("zh")) return "zh-CN";
  return "en-US";
}

export default i18n;
