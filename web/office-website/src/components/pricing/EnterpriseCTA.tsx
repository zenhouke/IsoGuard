'use client';

import { ArrowRightIcon, DocumentArrowDownIcon } from '@heroicons/react/24/outline';
import { useI18n } from '../../lib/i18n/context';

export default function EnterpriseCTA() {
  const { t, get } = useI18n();
  const benefits = get<string[]>('pricingPage.enterpriseCTA.benefits') || [];

  return (
    <section className="py-16 px-4 bg-gradient-to-br from-primary to-primary/80">
      <div className="container mx-auto max-w-4xl text-center text-white">
        <h2 className="text-3xl font-bold mb-6">
          {t('pricingPage.enterpriseCTA.title')}
        </h2>
        <p className="text-lg mb-8 text-white/90">
          {t('pricingPage.enterpriseCTA.subtitle')}
        </p>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-10 text-left">
          {benefits.map((benefit, index) => (
            <div
              key={index}
              className="flex items-start gap-3 bg-white/10 backdrop-blur-sm rounded-lg p-4"
            >
              <svg
                className="w-6 h-6 text-secondary flex-shrink-0 mt-0.5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M5 13l4 4L19 7"
                />
              </svg>
              <span className="text-white">{benefit}</span>
            </div>
          ))}
        </div>

        <div className="flex flex-col sm:flex-row gap-4 justify-center">
          <button className="inline-flex items-center justify-center gap-2 bg-accent hover:bg-accent/90 text-white px-8 py-3 rounded-lg font-semibold transition-colors">
            {t('pricingPage.enterpriseCTA.cta.primary')}
            <ArrowRightIcon className="w-5 h-5" />
          </button>
          <button className="inline-flex items-center justify-center gap-2 bg-white hover:bg-gray-100 text-primary px-8 py-3 rounded-lg font-semibold transition-colors">
            <DocumentArrowDownIcon className="w-5 h-5" />
            {t('pricingPage.enterpriseCTA.cta.secondary')}
          </button>
        </div>
      </div>
    </section>
  );
}

