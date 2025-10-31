import type { AppProps } from 'next/app';
import { useRouter } from 'next/router';
import '../styles/globals.css';
import { I18nProvider, type Locale } from '../lib/i18n/context';
import Navbar from '../components/layout/Navbar';
import Footer from '../components/layout/Footer';

export default function App({ Component, pageProps }: AppProps) {
  // 从 pageProps 中获取初始 locale，默认为 'zh'
  const initialLocale: Locale = pageProps.initialLocale || 'zh';
  const router = useRouter();
  
  // 不需要显示导航栏和页脚的页面
  const noLayoutPages = ['/login', '/signup', '/404'];
  const showLayout = !noLayoutPages.includes(router.pathname) && !router.pathname.startsWith('/dashboard');

  return (
    <I18nProvider initialLocale={initialLocale}>
      <div className="flex flex-col min-h-screen">
        {showLayout && <Navbar />}
        <main className={showLayout ? 'flex-grow' : ''}>
          <Component {...pageProps} />
        </main>
        {showLayout && <Footer />}
      </div>
    </I18nProvider>
  );
}

