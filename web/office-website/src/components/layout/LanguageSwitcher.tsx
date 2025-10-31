'use client';

import { useI18n, Locale } from '../../lib/i18n/context';
import { motion } from 'framer-motion';

const localeData: Record<Locale, { short: string; full: string }> = {
  zh: { short: '中', full: '中文' },
  en: { short: 'EN', full: 'English' },
};

export default function LanguageSwitcher() {
  const { locale, setLocale } = useI18n();

  const handleToggle = () => {
    setLocale(locale === 'zh' ? 'en' : 'zh');
  };

  return (
    <motion.button
      onClick={handleToggle}
      className="group relative inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-gray-100 hover:bg-gray-200 transition-colors duration-200"
      whileHover={{ scale: 1.05 }}
      whileTap={{ scale: 0.95 }}
      aria-label="Change language"
      title={`Switch to ${locale === 'zh' ? 'English' : '中文'}`}
    >
      {/* 地球图标 */}
      <svg
        className="w-4 h-4 text-gray-600"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth={2}
          d="M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9"
        />
      </svg>
      
      {/* 语言文字 */}
      <span className="text-sm font-medium text-gray-700">
        {localeData[locale].short}
      </span>
      
      {/* Hover 提示 */}
      <span className="absolute -bottom-9 left-1/2 -translate-x-1/2 bg-gray-900 text-white text-xs px-2 py-1 rounded opacity-0 group-hover:opacity-100 transition-opacity duration-200 whitespace-nowrap pointer-events-none z-50">
        {locale === 'zh' ? 'Switch to English' : '切换到中文'}
      </span>
    </motion.button>
  );
}
