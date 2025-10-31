import Head from 'next/head';
import { GetServerSideProps } from 'next';
import { useRouter } from 'next/router';
import { useEffect } from 'react';
import DashboardOverview from '../components/dashboard/DashboardOverview';
import { isAuthenticated } from '../lib/auth/mockAuthService';
import type { Locale } from '../lib/i18n/context';

interface DashboardPageProps {
  initialLocale: Locale;
}

export default function DashboardPage({ initialLocale }: DashboardPageProps) {
  const router = useRouter();

  useEffect(() => {
    // 检查用户是否登录
    if (!isAuthenticated()) {
      router.push('/login');
    }
  }, [router]);

  if (!isAuthenticated()) {
    return null; // 或者显示加载中状态
  }

  return (
    <>
      <Head>
        <title>控制面板 - WireGuard VPN</title>
        <meta name="description" content="管理您的 WireGuard VPN 服务" />
      </Head>

      <div className="min-h-screen bg-background-light">
        <DashboardOverview />
      </div>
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

