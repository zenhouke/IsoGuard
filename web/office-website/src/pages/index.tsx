import Head from 'next/head';
import { GetServerSideProps } from 'next';
import HeroSection from '../components/home/HeroSection';
import FeaturesSection from '../components/home/FeaturesSection';
import ArchitectureSection from '../components/home/ArchitectureSection';
import PricingPreview from '../components/home/PricingPreview';
import UseCasesSection from '../components/home/UseCasesSection';
import TestimonialsSection from '../components/home/TestimonialsSection';
import StatsSection from '../components/home/StatsSection';
import CTASection from '../components/home/CTASection';
import type { Locale } from '../lib/i18n/context';

interface HomePageProps {
  initialLocale: Locale;
}

export default function HomePage({ initialLocale }: HomePageProps) {
  return (
    <>
      <Head>
        <title>WireGuard VPN - 企业级网络隔离的 VPN 服务</title>
        <meta
          name="description"
          content="基于 Linux 命名空间的完全隔离 | 独立出口IP | 零信任架构。提供企业级安全保障和高性能网络服务。"
        />
        <meta name="keywords" content="WireGuard, VPN, 企业VPN, 网络隔离, SD-WAN, 独立IP" />
        <meta property="og:title" content="WireGuard VPN - 企业级网络隔离的 VPN 服务" />
        <meta
          property="og:description"
          content="基于 Linux 命名空间的完全隔离 | 独立出口IP | 零信任架构"
        />
        <meta property="og:type" content="website" />
      </Head>

      <div className="overflow-hidden">
        <HeroSection />
        <FeaturesSection />
        <ArchitectureSection />
        <PricingPreview />
        <UseCasesSection />
        <TestimonialsSection />
        <StatsSection />
        <CTASection />
      </div>
    </>
  );
}

export const getServerSideProps: GetServerSideProps = async (context) => {
  // 从 cookie 中读取 locale
  const cookieLocale = context.req.cookies.locale as Locale | undefined;
  const initialLocale: Locale = cookieLocale === 'en' || cookieLocale === 'zh' ? cookieLocale : 'zh';

  return {
    props: {
      initialLocale,
    },
  };
};

