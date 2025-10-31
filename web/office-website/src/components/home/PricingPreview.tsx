'use client';

import { motion } from 'framer-motion';
import Link from 'next/link';
import { useI18n } from '../../lib/i18n/context';

const plans = [
  {
    nameKey: 'pricing.free.name',
    priceKey: 'pricing.free.price',
    periodKey: 'pricing.free.period',
    featuresKey: 'pricing.free.features',
    ctaKey: 'pricing.free.cta',
    href: '/signup?plan=free',
    popular: false,
  },
  {
    nameKey: 'pricing.standard.name',
    priceKey: 'pricing.standard.price',
    periodKey: 'pricing.standard.period',
    featuresKey: 'pricing.standard.features',
    badgeKey: 'pricing.standard.badge',
    ctaKey: 'pricing.standard.cta',
    href: '/signup?plan=standard',
    popular: true,
  },
  {
    nameKey: 'pricing.pro.name',
    priceKey: 'pricing.pro.price',
    periodKey: 'pricing.pro.period',
    featuresKey: 'pricing.pro.features',
    ctaKey: 'pricing.pro.cta',
    href: '/signup?plan=pro',
    popular: false,
  },
  {
    nameKey: 'pricing.enterprise.name',
    priceKey: 'pricing.enterprise.price',
    periodKey: 'pricing.enterprise.period',
    featuresKey: 'pricing.enterprise.features',
    ctaKey: 'pricing.enterprise.cta',
    href: '/contact?type=enterprise',
    popular: false,
  },
];

export default function PricingPreview() {
  const { t, get } = useI18n() as any;
  return (
    <section className="py-20 md:py-32 bg-white">
      <div className="container-custom">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center mb-16"
        >
          <h2 className="section-title">{t('pricing.title')}</h2>
          <p className="section-subtitle">{t('pricing.subtitle')}</p>
        </motion.div>

        <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-6 mb-12">
          {plans.map((plan, index) => (
            <motion.div
              key={plan.nameKey}
              initial={{ opacity: 0, y: 30 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: index * 0.1 }}
              className={`relative rounded-2xl p-8 ${
                plan.popular
                  ? 'bg-gradient-to-br from-primary-600 to-primary-800 text-white shadow-2xl scale-105'
                  : 'bg-white border-2 border-gray-200 hover:border-primary-300 hover:shadow-xl'
              } transition-all duration-300`}
            >
              {plan.popular && (
                <div className="absolute -top-4 left-1/2 transform -translate-x-1/2">
                  <span className="bg-accent-500 text-white px-4 py-1 rounded-full text-sm font-bold">
                    {plan.badgeKey ? t(plan.badgeKey as any) : '🔥'}
                  </span>
                </div>
              )}

              <h3
                className={`text-2xl font-bold mb-2 ${
                  plan.popular ? 'text-white' : 'text-gray-900'
                }`}
              >
                {t(plan.nameKey as any)}
              </h3>

              <div className="mb-6">
                <span
                  className={`text-4xl font-bold ${
                    plan.popular ? 'text-white' : 'text-gray-900'
                  }`}
                >
                  {t(plan.priceKey as any)}
                </span>
                <span
                  className={`text-lg ${
                    plan.popular ? 'text-blue-100' : 'text-gray-500'
                  }`}
                >
                  {t(plan.periodKey as any)}
                </span>
              </div>

              <ul className="space-y-3 mb-8">
                {(((get(plan.featuresKey as any) as unknown) as string[]) || []).map((feature: string, i: number) => (
                  <li key={i} className="flex items-center">
                    <svg
                      className={`w-5 h-5 mr-3 flex-shrink-0 ${
                        plan.popular ? 'text-blue-200' : 'text-green-500'
                      }`}
                      fill="currentColor"
                      viewBox="0 0 20 20"
                    >
                      <path
                        fillRule="evenodd"
                        d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
                        clipRule="evenodd"
                      />
                    </svg>
                    <span
                      className={plan.popular ? 'text-blue-50' : 'text-gray-600'}
                    >
                      {feature}
                    </span>
                  </li>
                ))}
              </ul>

              <Link
                href={plan.href}
                className={`block w-full text-center py-3 rounded-lg font-semibold transition-all duration-200 ${
                  plan.popular
                    ? 'bg-white text-primary-900 hover:bg-blue-50'
                    : 'bg-primary-900 text-white hover:bg-primary-800'
                }`}
              >
                {t(plan.ctaKey as any)}
              </Link>
            </motion.div>
          ))}
        </div>

        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center"
        >
          <Link
            href="/pricing"
            className="inline-flex items-center text-primary-600 hover:text-primary-700 font-semibold"
          >
            {t('pricing.viewDetails')}
            <svg className="w-5 h-5 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
            </svg>
          </Link>
        </motion.div>
      </div>
    </section>
  );
}

