'use client';

import { useI18n, Locale } from '../../lib/i18n/context';

export default function AuthLanguageSwitcher() {
  const { locale, setLocale } = useI18n();

  const handleToggle = () => {
    setLocale(locale === 'zh' ? 'en' : 'zh');
  };

  return (
    <button
      onClick={handleToggle}
      className="fixed top-4 right-4 z-50 inline-flex items-center gap-2 px-3 py-2 rounded-lg bg-white/90 backdrop-blur-sm border border-gray-200 hover:bg-white shadow-md hover:shadow-lg transition-all duration-200"
      aria-label="Change language"
      title={`Switch to ${locale === 'zh' ? 'English' : '中文'}`}
    >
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
      <span className="text-sm font-medium text-gray-700">
        {locale === 'zh' ? '中文' : 'EN'}
      </span>
    </button>
  );
}

