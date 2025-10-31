'use client';

import { motion } from 'framer-motion';
import Link from 'next/link';
import { useI18n } from '../../lib/i18n/context';

const useCases = [
  {
    icon: (
      <svg className="w-16 h-16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
      </svg>
    ),
    titleKey: 'useCases.personal.title',
    descKey: 'useCases.personal.desc',
    featuresKey: 'useCases.personal.features',
    href: '/solutions/personal',
  },
  {
    icon: (
      <svg className="w-16 h-16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
      </svg>
    ),
    titleKey: 'useCases.enterprise.title',
    descKey: 'useCases.enterprise.desc',
    featuresKey: 'useCases.enterprise.features',
    href: '/solutions/enterprise',
  },
  {
    icon: (
      <svg className="w-16 h-16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
    ),
    titleKey: 'useCases.global.title',
    descKey: 'useCases.global.desc',
    featuresKey: 'useCases.global.features',
    href: '/solutions/global',
  },
  {
    icon: (
      <svg className="w-16 h-16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />
      </svg>
    ),
    titleKey: 'useCases.dev.title',
    descKey: 'useCases.dev.desc',
    featuresKey: 'useCases.dev.features',
    href: '/solutions/developers',
  },
];

export default function UseCasesSection() {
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
          <h2 className="section-title">{t('useCases.title')}</h2>
          <p className="section-subtitle">{t('useCases.subtitle')}</p>
        </motion.div>

        <div className="grid md:grid-cols-2 gap-8">
          {useCases.map((useCase, index) => (
            <motion.div
              key={useCase.titleKey}
              initial={{ opacity: 0, y: 30 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: index * 0.1 }}
              className="card group hover:border-primary-300 border-2 border-transparent transition-all duration-300"
            >
              <div className="text-primary-600 group-hover:text-primary-700 transition-colors mb-6">
                {useCase.icon}
              </div>

              <h3 className="text-2xl font-bold text-gray-900 mb-3">
                {t(useCase.titleKey)}
              </h3>

              <p className="text-gray-600 mb-6">
                {t(useCase.descKey)}
              </p>

              <ul className="space-y-3 mb-6">
                {(((get(useCase.featuresKey) as unknown) as string[]) || []).map((feature: string, i: number) => (
                  <li key={i} className="flex items-center text-gray-700">
                    <svg className="w-5 h-5 text-green-500 mr-3 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                    </svg>
                    {feature}
                  </li>
                ))}
              </ul>

              <Link
                href={useCase.href}
                className="inline-flex items-center text-primary-600 hover:text-primary-700 font-semibold group"
              >
                {t('useCases.more')}
                <svg className="w-5 h-5 ml-2 group-hover:translate-x-1 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                </svg>
              </Link>
            </motion.div>
          ))}
        </div>
      </div>
    </section>
  );
}

