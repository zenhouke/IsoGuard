import Head from 'next/head';
import { GetServerSideProps } from 'next';
import { useRouter } from 'next/router';
import { useEffect, useState } from 'react';
import BillingPage from '../../components/dashboard/BillingPage';
import { isAuthenticated } from '../../lib/auth/mockAuthService';
import type { Locale } from '../../lib/i18n/context';

interface DashboardBillingPageProps {
  initialLocale: Locale;
}

export default function DashboardBillingPage({ initialLocale }: DashboardBillingPageProps) {
  const router = useRouter();
  const [isClient, setIsClient] = useState(false);
  const [isAuth, setIsAuth] = useState(false);

  useEffect(() => {
    setIsClient(true);
    const authenticated = isAuthenticated();
    setIsAuth(authenticated);
    
    if (!authenticated) {
      router.push('/login');
    }
  }, [router]);

  if (!isClient) {
    return (
      <>
        <Head>
          <title>计费 - WireGuard VPN</title>
          <meta name="description" content="管理您的计费和订阅" />
        </Head>
        <div className="min-h-screen bg-gray-50 flex items-center justify-center">
          <div className="text-center">
            <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p className="mt-4 text-gray-600">加载中...</p>
          </div>
        </div>
      </>
    );
  }

  if (!isAuth) {
    return (
      <>
        <Head>
          <title>计费 - WireGuard VPN</title>
          <meta name="description" content="管理您的计费和订阅" />
        </Head>
        <div className="min-h-screen bg-gray-50 flex items-center justify-center">
          <div className="text-center">
            <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p className="mt-4 text-gray-600">跳转中...</p>
          </div>
        </div>
      </>
    );
  }

  return (
    <>
      <Head>
        <title>计费 - WireGuard VPN</title>
        <meta name="description" content="管理您的计费和订阅" />
      </Head>

      <BillingPage />
    </>
  );
}

export const getServerSideProps: GetServerSideProps = async (context) => {
  const cookieLocale = context.req.cookies.locale as Locale | undefined;
  const initialLocale: Locale = cookieLocale === 'en' || cookieLocale === 'zh' ? cookieLocale : 'zh';

  return {
    props: {
      initialLocale,
    },
  };
};

