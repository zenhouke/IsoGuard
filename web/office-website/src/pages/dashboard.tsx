import Head from 'next/head';
import { GetServerSideProps } from 'next';
import { useRouter } from 'next/router';
import { useEffect, useState } from 'react';
import DashboardOverview from '../components/dashboard/DashboardOverview';
import { isAuthenticated } from '../lib/auth/mockAuthService';
import type { Locale } from '../lib/i18n/context';

interface DashboardPageProps {
  initialLocale: Locale;
}

export default function DashboardPage({ initialLocale }: DashboardPageProps) {
  const router = useRouter();
  const [isClient, setIsClient] = useState(false);
  const [isAuth, setIsAuth] = useState(false);

  useEffect(() => {
    // 标记客户端已挂载
    setIsClient(true);
    
    // 检查用户是否登录
    const authenticated = isAuthenticated();
    setIsAuth(authenticated);
    
    if (!authenticated) {
      router.push('/login');
    }
  }, [router]);

  // 在客户端挂载前显示加载状态
  if (!isClient) {
    return (
      <>
        <Head>
          <title>控制面板 - WireGuard VPN</title>
          <meta name="description" content="管理您的 WireGuard VPN 服务" />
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

  // 客户端挂载后，如果未认证，显示加载状态（等待跳转）
  if (!isAuth) {
    return (
      <>
        <Head>
          <title>控制面板 - WireGuard VPN</title>
          <meta name="description" content="管理您的 WireGuard VPN 服务" />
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
        <title>控制面板 - WireGuard VPN</title>
        <meta name="description" content="管理您的 WireGuard VPN 服务" />
      </Head>

      <DashboardOverview />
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

