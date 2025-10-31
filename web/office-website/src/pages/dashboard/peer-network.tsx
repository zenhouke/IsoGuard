import Head from 'next/head';
import { GetServerSideProps } from 'next';
import { useRouter } from 'next/router';
import { useEffect, useState } from 'react';
import PeerNetworkPage from '../../components/dashboard/PeerNetworkPage';
import { isAuthenticated, isEnterpriseUser } from '../../lib/auth/mockAuthService';
import type { Locale } from '../../lib/i18n/context';

interface DashboardPeerNetworkPageProps {
  initialLocale: Locale;
}

export default function DashboardPeerNetworkPage({ initialLocale }: DashboardPeerNetworkPageProps) {
  const router = useRouter();
  const [isClient, setIsClient] = useState(false);
  const [isAuth, setIsAuth] = useState(false);
  const [isEnterprise, setIsEnterprise] = useState(false);

  useEffect(() => {
    setIsClient(true);
    const authenticated = isAuthenticated();
    const enterprise = isEnterpriseUser();
    setIsAuth(authenticated);
    setIsEnterprise(enterprise);
    
    if (!authenticated) {
      router.push('/login');
    } else if (!enterprise) {
      // 非企业用户重定向到 dashboard
      router.push('/dashboard');
    }
  }, [router]);

  if (!isClient) {
    return (
      <>
        <Head>
          <title>对等网络配置 - WireGuard VPN</title>
          <meta name="description" content="配置站点到站点VPN连接" />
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

  if (!isAuth || !isEnterprise) {
    return (
      <>
        <Head>
          <title>对等网络配置 - WireGuard VPN</title>
          <meta name="description" content="配置站点到站点VPN连接" />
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
        <title>对等网络配置 - WireGuard VPN</title>
        <meta name="description" content="配置站点到站点VPN连接" />
      </Head>

      <PeerNetworkPage />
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

