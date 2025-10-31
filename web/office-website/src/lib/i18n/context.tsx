'use client';

import { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import zhMessages from './messages/zh.json';
import enMessages from './messages/en.json';

export type Locale = 'zh' | 'en';

type Messages = typeof zhMessages;

interface I18nContextType {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: string) => string;
  get: <T = any>(key: string) => T | undefined;
}

const I18nContext = createContext<I18nContextType | undefined>(undefined);

const messages: Record<Locale, Messages> = {
  zh: zhMessages,
  en: enMessages,
};

export function I18nProvider({ children, initialLocale }: { children: ReactNode; initialLocale?: Locale }) {
  const [locale, setLocaleState] = useState<Locale>(initialLocale || 'zh');

  useEffect(() => {
    // Sync from localStorage or cookie on client (only once on mount)
    try {
      const storageLocale = localStorage.getItem('locale') as Locale;
      const cookieMatch = document.cookie.match(/(?:^|; )locale=(zh|en)/);
      const cookieLocale = (cookieMatch && (cookieMatch[1] as Locale)) || undefined;
      const picked = storageLocale || cookieLocale;
      if (picked && (picked === 'zh' || picked === 'en') && picked !== initialLocale) {
        setLocaleState(picked);
      }
    } catch {}
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const setLocale = (newLocale: Locale) => {
    setLocaleState(newLocale);
    localStorage.setItem('locale', newLocale);
    // also persist to cookie for SSR
    try {
      document.cookie = `locale=${newLocale}; path=/; max-age=${60 * 60 * 24 * 365}`;
    } catch {}
  };

  const resolve = (key: string): any => {
    const keys = key.split('.');
    let value: any = messages[locale];
    
    for (const k of keys) {
      if (value && typeof value === 'object') {
        value = value[k];
      } else {
        return undefined;
      }
    }
    return value;
  };

  const t = (key: string): string => {
    const value = resolve(key);
    return typeof value === 'string' ? value : key;
  };

  const get = <T = any,>(key: string): T | undefined => {
    return resolve(key) as T | undefined;
  };

  return (
    <I18nContext.Provider value={{ locale, setLocale, t, get }}>
      {children}
    </I18nContext.Provider>
  );
}

export function useI18n() {
  const context = useContext(I18nContext);
  if (!context) {
    throw new Error('useI18n must be used within an I18nProvider');
  }
  return context;
}

