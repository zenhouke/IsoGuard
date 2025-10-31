'use client';

import { motion } from 'framer-motion';
import Link from 'next/link';
import { useI18n } from '../../lib/i18n/context';

export default function CTASection() {
  const { t } = useI18n();
  return (
    <section className="py-20 md:py-32 bg-white relative overflow-hidden">
      {/* 背景装饰圆形 */}
      <div className="absolute top-0 left-0 w-96 h-96 bg-primary-200 rounded-full mix-blend-multiply filter blur-3xl opacity-20 -translate-x-1/2 -translate-y-1/2"></div>
      <div className="absolute bottom-0 right-0 w-96 h-96 bg-secondary-200 rounded-full mix-blend-multiply filter blur-3xl opacity-20 translate-x-1/2 translate-y-1/2"></div>

      <div className="container-custom relative z-10">
        <motion.div
          initial={{ opacity: 0, y: 30 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center max-w-3xl mx-auto"
        >
          <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold text-gray-900 mb-6">
            {t('cta.title')}
          </h2>

          <p className="text-xl text-gray-600 mb-8">
            {t('cta.subtitle')}
          </p>

          <div className="flex flex-col sm:flex-row gap-4 justify-center mb-8">
            <Link
              href="/signup"
              className="btn-primary text-lg px-8 py-4 inline-flex items-center justify-center"
            >
              {t('cta.primary')}
              <svg className="w-5 h-5 ml-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
              </svg>
            </Link>
            <Link
              href="/contact"
              className="btn-secondary text-lg px-8 py-4 inline-flex items-center justify-center"
            >
              {t('cta.secondary')}
            </Link>
          </div>

          <p className="text-gray-500">
            {t('cta.haveAccount')}
            <Link href="/login" className="text-primary-600 hover:text-primary-700 font-semibold ml-2">
              {t('cta.login')}
            </Link>
          </p>

          {/* 信任标识 */}
          <div className="mt-12 pt-12 border-t border-gray-200">
            <p className="text-sm text-gray-500 mb-6">{t('cta.trustedBy')}</p>
            <div className="flex flex-wrap justify-center items-center gap-8 opacity-50">
              {/* 这里可以添加客户 Logo */}
              <div className="text-2xl font-bold text-gray-400">Company 1</div>
              <div className="text-2xl font-bold text-gray-400">Company 2</div>
              <div className="text-2xl font-bold text-gray-400">Company 3</div>
              <div className="text-2xl font-bold text-gray-400">Company 4</div>
            </div>
          </div>
        </motion.div>
      </div>
    </section>
  );
}

