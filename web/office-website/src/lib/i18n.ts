// 简化的国际化配置
export const locales = ['zh', 'en'] as const;
export type Locale = (typeof locales)[number];

export const defaultLocale: Locale = 'zh';

// 获取翻译内容
export function getTranslations(locale: Locale) {
  try {
    return require(`../messages/${locale}.json`);
  } catch (error) {
    console.warn(`Could not load translations for locale: ${locale}`);
    return require(`../messages/${defaultLocale}.json`);
  }
}

// 语言名称映射
export const localeNames: Record<Locale, string> = {
  zh: '中文',
  en: 'English',
};

