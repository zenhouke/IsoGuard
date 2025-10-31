import Head from 'next/head';
import { GetServerSideProps } from 'next';
import PricingHeader from '../components/pricing/PricingHeader';
import PricingPlans from '../components/pricing/PricingPlans';
import OverageBilling from '../components/pricing/OverageBilling';
import FeatureComparison from '../components/pricing/FeatureComparison';
import PricingFAQ from '../components/pricing/PricingFAQ';
import EnterpriseCTA from '../components/pricing/EnterpriseCTA';
import { BillingProvider } from '../lib/pricing/BillingContext';
import type { Locale } from '../lib/i18n/context';
import zhMessages from '../lib/i18n/messages/zh.json';
import enMessages from '../lib/i18n/messages/en.json';

interface PricingPageProps {
  initialLocale: Locale;
  title: string;
  description: string;
}

export default function PricingPage({ title, description }: PricingPageProps) {
  return (
    <>
      <Head>
        <title>{title}</title>
        <meta name="description" content={description} />
      </Head>

      <BillingProvider>
        <div className="min-h-screen bg-background-light">
          {/* 页面标题和切换开关 */}
          <PricingHeader />

          {/* 套餐展示 */}
          <PricingPlans />

          {/* 超额计费说明 */}
          <OverageBilling />

          {/* 功能对比表 */}
          <FeatureComparison />

          {/* 常见问题 */}
          <PricingFAQ />

          {/* 企业定制咨询 */}
          <EnterpriseCTA />
        </div>
      </BillingProvider>
    </>
  );
}

export const getServerSideProps: GetServerSideProps = async (context) => {
  const cookieLocale = context.req.cookies.locale as Locale | undefined;
  const initialLocale: Locale = cookieLocale === 'en' || cookieLocale === 'zh' ? cookieLocale : 'zh';
  
  const messages = initialLocale === 'zh' ? zhMessages : enMessages;

  return {
    props: {
      initialLocale,
      title: messages.pricingPage.metadata.title,
      description: messages.pricingPage.metadata.description,
    },
  };
};

