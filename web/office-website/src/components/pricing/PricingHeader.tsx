'use client';

import { useI18n } from '../../lib/i18n/context';
import { useBilling } from '../../lib/pricing/BillingContext';

export default function PricingHeader() {
  const { t } = useI18n();
  const { billingCycle, setBillingCycle } = useBilling();

  return (
    <section className="py-20 px-4 bg-gradient-to-b from-primary/5 to-transparent">
      <div className="container mx-auto max-w-7xl text-center">
        <h1 className="text-4xl md:text-5xl font-bold text-text-dark mb-4">
          {t('pricingPage.header.title')}
        </h1>
        <p className="text-xl text-text-medium mb-8">
          {t('pricingPage.header.subtitle')}
        </p>

        {/* 月付/年付切换 */}
        <div className="inline-flex items-center bg-white rounded-full p-1 shadow-md">
          <button
            onClick={() => setBillingCycle('monthly')}
            className={`px-6 py-2 rounded-full transition-all ${
              billingCycle === 'monthly'
                ? 'bg-primary text-white'
                : 'text-text-medium hover:text-text-dark'
            }`}
          >
            {t('pricingPage.header.monthly')}
          </button>
          <button
            onClick={() => setBillingCycle('yearly')}
            className={`px-6 py-2 rounded-full transition-all ${
              billingCycle === 'yearly'
                ? 'bg-primary text-white'
                : 'text-text-medium hover:text-text-dark'
            }`}
          >
            {t('pricingPage.header.yearly')}
            <span className="ml-2 text-sm bg-accent/20 text-accent px-2 py-0.5 rounded-full">
              {t('pricingPage.header.yearlyDiscount')}
            </span>
          </button>
        </div>
      </div>
    </section>
  );
}

