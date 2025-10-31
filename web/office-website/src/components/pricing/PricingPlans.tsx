'use client';

import { CheckIcon } from '@heroicons/react/24/solid';
import { FireIcon } from '@heroicons/react/24/solid';
import { useI18n } from '../../lib/i18n/context';
import { useBilling } from '../../lib/pricing/BillingContext';

export default function PricingPlans() {
  const { t, get } = useI18n();
  const { billingCycle } = useBilling();

  const personalPlans = [
    {
      key: 'free',
      popular: false,
      ctaStyle: 'secondary' as const,
    },
    {
      key: 'standard',
      popular: true,
      ctaStyle: 'primary' as const,
    },
    {
      key: 'pro',
      popular: false,
      ctaStyle: 'primary' as const,
    },
  ];

  const enterprisePlans = [
    {
      key: 'standard',
      ctaStyle: 'primary' as const,
    },
    {
      key: 'pro',
      ctaStyle: 'primary' as const,
    },
    {
      key: 'custom',
      ctaStyle: 'secondary' as const,
    },
  ];

  return (
    <section className="py-16 px-4">
      <div className="container mx-auto max-w-7xl">
        {/* 个人用户套餐 */}
        <div className="mb-16">
          <h2 className="text-3xl font-bold text-center text-text-dark mb-12">
            {t('pricingPage.plans.personal.title')}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            {personalPlans.map((plan) => {
              const features = get<string[]>(`pricingPage.plans.personal.${plan.key}.features`) || [];
              const priceKey = billingCycle === 'yearly' ? 'priceYearly' : 'priceMonthly';
              const periodKey = billingCycle === 'yearly' ? 'periodYearly' : 'period';
              
              return (
                <div
                  key={plan.key}
                  className={`relative bg-white rounded-2xl shadow-lg p-8 transition-transform hover:scale-105 ${
                    plan.popular ? 'ring-2 ring-accent' : ''
                  }`}
                >
                  {plan.popular && (
                    <div className="absolute top-0 right-0 bg-accent text-white px-4 py-1 rounded-bl-2xl rounded-tr-2xl flex items-center gap-1">
                      <FireIcon className="w-4 h-4" />
                      <span className="text-sm font-semibold">
                        {t(`pricingPage.plans.personal.${plan.key}.popular`)}
                      </span>
                    </div>
                  )}

                  <div className="text-center mb-6">
                    <h3 className="text-2xl font-bold text-text-dark mb-2">
                      {t(`pricingPage.plans.personal.${plan.key}.name`)}
                    </h3>
                    <p className="text-sm text-text-medium mb-4">
                      {t(`pricingPage.plans.personal.${plan.key}.description`)}
                    </p>
                    <div className="flex items-baseline justify-center">
                      <span className="text-4xl font-bold text-primary">
                        {t(`pricingPage.plans.personal.${plan.key}.${priceKey}`)}
                      </span>
                      <span className="text-text-medium ml-1">
                        {t(`pricingPage.plans.personal.${plan.key}.${periodKey}`)}
                      </span>
                    </div>
                  </div>

                  <ul className="space-y-3 mb-8">
                    {features.map((feature, index) => (
                      <li key={index} className="flex items-start gap-2">
                        <CheckIcon className="w-5 h-5 text-secondary flex-shrink-0 mt-0.5" />
                        <span className="text-text-dark">{feature}</span>
                      </li>
                    ))}
                  </ul>

                  <button
                    className={`w-full py-3 rounded-lg font-semibold transition-colors ${
                      plan.ctaStyle === 'primary'
                        ? 'bg-accent text-white hover:bg-accent/90'
                        : 'bg-gray-100 text-text-dark hover:bg-gray-200'
                    }`}
                  >
                    {t(`pricingPage.plans.personal.${plan.key}.cta`)}
                  </button>
                </div>
              );
            })}
          </div>
        </div>

        {/* 企业用户套餐 */}
        <div>
          <h2 className="text-3xl font-bold text-center text-text-dark mb-12">
            {t('pricingPage.plans.enterprise.title')}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            {enterprisePlans.map((plan) => {
              const features = get<string[]>(`pricingPage.plans.enterprise.${plan.key}.features`) || [];
              const priceKey = billingCycle === 'yearly' ? 'priceYearly' : 'priceMonthly';
              const periodKey = billingCycle === 'yearly' ? 'periodYearly' : 'period';
              
              return (
                <div
                  key={plan.key}
                  className="bg-white rounded-2xl shadow-lg p-8 transition-transform hover:scale-105"
                >
                  <div className="text-center mb-6">
                    <h3 className="text-2xl font-bold text-text-dark mb-2">
                      {t(`pricingPage.plans.enterprise.${plan.key}.name`)}
                    </h3>
                    <p className="text-sm text-text-medium mb-4">
                      {t(`pricingPage.plans.enterprise.${plan.key}.description`)}
                    </p>
                    <div className="flex items-baseline justify-center">
                      <span className="text-4xl font-bold text-primary">
                        {t(`pricingPage.plans.enterprise.${plan.key}.${priceKey}`)}
                      </span>
                      <span className="text-text-medium ml-1">
                        {t(`pricingPage.plans.enterprise.${plan.key}.${periodKey}`)}
                      </span>
                    </div>
                  </div>

                  <ul className="space-y-3 mb-8">
                    {features.map((feature, index) => (
                      <li key={index} className="flex items-start gap-2">
                        <CheckIcon className="w-5 h-5 text-secondary flex-shrink-0 mt-0.5" />
                        <span className="text-text-dark">{feature}</span>
                      </li>
                    ))}
                  </ul>

                  <button
                    className={`w-full py-3 rounded-lg font-semibold transition-colors ${
                      plan.ctaStyle === 'primary'
                        ? 'bg-accent text-white hover:bg-accent/90'
                        : 'bg-gray-100 text-text-dark hover:bg-gray-200'
                    }`}
                  >
                    {t(`pricingPage.plans.enterprise.${plan.key}.cta`)}
                  </button>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </section>
  );
}

