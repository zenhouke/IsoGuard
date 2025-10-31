import React from 'react';
import { GetStaticProps } from 'next';
import Head from 'next/head';
import Link from 'next/link';
import { getAllDocs, getDocCategories, Doc, Locale } from '@/lib/docs/markdown';
import { useI18n } from '@/lib/i18n/context';
import {
  BookOpenIcon,
  RocketLaunchIcon,
  ShieldCheckIcon,
  DocumentTextIcon,
  AcademicCapIcon,
  CommandLineIcon,
  CubeIcon,
  ArrowRightIcon,
  MagnifyingGlassIcon,
  SparklesIcon,
  ClockIcon,
} from '@heroicons/react/24/outline';

interface DocsIndexProps {
  docs: Doc[];
  categories: Record<string, Doc[]>;
  initialLocale: Locale;
}

export default function DocsIndex({ docs, categories, initialLocale }: DocsIndexProps) {
  const { locale, t } = useI18n();
  // 推荐文档
  const featuredDocs = [
    {
      slug: 'netns-isolation-architecture',
      icon: ShieldCheckIcon,
      color: 'blue',
      badge: '技术架构',
    },
    {
      slug: 'officall-website',
      icon: RocketLaunchIcon,
      color: 'purple',
      badge: '产品设计',
    },
  ];

  const getFeaturedDoc = (slug: string) => {
    return docs.find((doc) => doc.slug === slug);
  };

  return (
    <>
      <Head>
        <title>{t('docs.title')} - WireGuard VPN</title>
        <meta
          name="description"
          content={t('docs.description')}
        />
      </Head>

      <div className="min-h-screen bg-gradient-to-b from-gray-50 to-white">
        {/* Hero Section */}
        <div className="relative overflow-hidden bg-gradient-to-br from-primary-900 via-primary-800 to-secondary-700">
          {/* Background Pattern */}
          <div className="absolute inset-0 opacity-10">
            <div className="absolute inset-0" style={{
              backgroundImage: `url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='1'%3E%3Cpath d='M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E")`,
            }}></div>
          </div>

          <div className="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 sm:py-28">
            <div className="text-center">
              {/* Icon with glow effect */}
              <div className="inline-flex items-center justify-center w-20 h-20 bg-white/10 backdrop-blur-sm rounded-2xl mb-6 shadow-xl">
                <BookOpenIcon className="w-10 h-10 text-white" />
              </div>
              
              <h1 className="text-5xl sm:text-6xl font-bold text-white mb-6 tracking-tight">
                {t('docs.hero.title')}
              </h1>
              <p className="text-xl sm:text-2xl text-blue-100 max-w-3xl mx-auto leading-relaxed mb-8">
                {t('docs.hero.subtitle')}
              </p>

              {/* Stats */}
              <div className="flex items-center justify-center gap-8 text-white/80 text-sm mb-10">
                <div className="flex items-center gap-2">
                  <DocumentTextIcon className="w-5 h-5" />
                  <span>{docs.length} {t('docs.stats.documents')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <SparklesIcon className="w-5 h-5" />
                  <span>{t('docs.stats.updated')}</span>
                </div>
                <div className="flex items-center gap-2">
                  <ClockIcon className="w-5 h-5" />
                  <span>{t('docs.stats.quickStart')}</span>
                </div>
              </div>

              {/* Search Bar */}
              <div className="max-w-2xl mx-auto">
                <div className="relative group">
                  <div className="absolute inset-0 bg-gradient-to-r from-accent-400 to-accent-600 rounded-xl blur opacity-25 group-hover:opacity-40 transition"></div>
                  <div className="relative">
                    <MagnifyingGlassIcon className="absolute left-5 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400" />
                    <input
                      type="text"
                      placeholder={t('docs.search.placeholder')}
                      className="w-full pl-14 pr-6 py-4 bg-white rounded-xl text-gray-900 placeholder-gray-500 shadow-2xl focus:outline-none focus:ring-2 focus:ring-accent-500 transition"
                    />
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Wave Divider */}
          <div className="absolute bottom-0 left-0 right-0">
            <svg viewBox="0 0 1440 120" className="w-full h-12 sm:h-16" preserveAspectRatio="none">
              <path
                d="M0,64L80,69.3C160,75,320,85,480,80C640,75,800,53,960,48C1120,43,1280,53,1360,58.7L1440,64L1440,120L1360,120C1280,120,1120,120,960,120C800,120,640,120,480,120C320,120,160,120,80,120L0,120Z"
                fill="currentColor"
                className="text-gray-50"
              />
            </svg>
          </div>
        </div>

        {/* Featured Docs */}
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
          <div className="flex items-center justify-between mb-8">
            <div>
              <h2 className="text-3xl font-bold text-gray-900">{t('docs.featured.title')}</h2>
              <p className="text-gray-600 mt-2">{t('docs.featured.subtitle')}</p>
            </div>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-16">
            {featuredDocs.map((featured) => {
              const doc = getFeaturedDoc(featured.slug);
              if (!doc) return null;

              const Icon = featured.icon;
              const gradients = {
                blue: 'from-blue-500 to-blue-600',
                purple: 'from-purple-500 to-purple-600',
                green: 'from-green-500 to-green-600',
              }[featured.color];

              const bgColors = {
                blue: 'bg-blue-50',
                purple: 'bg-purple-50',
                green: 'bg-green-50',
              }[featured.color];

              return (
                <Link
                  key={doc.slug}
                  href={`/docs/${doc.slug}`}
                  className="group relative"
                >
                  <div className="relative bg-white rounded-2xl shadow-lg hover:shadow-2xl transition-all duration-300 overflow-hidden border border-gray-100">
                    {/* Gradient Header */}
                    <div className={`h-2 bg-gradient-to-r ${gradients}`}></div>
                    
                    <div className="p-8">
                      {/* Icon and Badge */}
                      <div className="flex items-start justify-between mb-4">
                        <div className={`p-4 ${bgColors} rounded-xl group-hover:scale-110 transition-transform duration-300`}>
                          <Icon className="w-8 h-8 text-gray-700" />
                        </div>
                        <span className={`px-3 py-1 text-xs font-semibold rounded-full bg-gradient-to-r ${gradients} text-white`}>
                          {featured.badge}
                        </span>
                      </div>

                      {/* Content */}
                      <h3 className="text-2xl font-bold text-gray-900 mb-3 group-hover:text-primary-700 transition-colors">
                        {doc.metadata.title}
                      </h3>
                      {doc.metadata.description && (
                        <p className="text-gray-600 line-clamp-3 mb-4 leading-relaxed">
                          {doc.metadata.description}
                        </p>
                      )}

                      {/* Read More */}
                      <div className="flex items-center text-primary-600 font-semibold group-hover:text-primary-700">
                        <span>{t('docs.featured.readMore')}</span>
                        <ArrowRightIcon className="w-4 h-4 ml-2 group-hover:translate-x-2 transition-transform" />
                      </div>
                    </div>

                    {/* Decorative Element */}
                    <div className="absolute top-0 right-0 w-32 h-32 bg-gradient-to-br from-transparent to-gray-50 rounded-bl-full opacity-50"></div>
                  </div>
                </Link>
              );
            })}
          </div>

          {/* All Docs by Category */}
          <div className="space-y-12">
            {Object.entries(categories).map(([category, categoryDocs], idx) => {
              const categoryIcons = {
                '快速开始': AcademicCapIcon,
                '技术架构': CubeIcon,
                'API 参考': CommandLineIcon,
              };
              const CategoryIcon = categoryIcons[category as keyof typeof categoryIcons] || DocumentTextIcon;

              return (
                <div key={category}>
                  {/* Category Header */}
                  <div className="flex items-center gap-3 mb-6">
                    <div className="p-2 bg-primary-100 rounded-lg">
                      <CategoryIcon className="w-6 h-6 text-primary-700" />
                    </div>
                    <div>
                      <h2 className="text-2xl font-bold text-gray-900">{category}</h2>
                      <p className="text-sm text-gray-500">{categoryDocs.length} 篇文档</p>
                    </div>
                  </div>

                  {/* Category Docs Grid */}
                  <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                    {categoryDocs.map((doc) => (
                      <Link
                        key={doc.slug}
                        href={`/docs/${doc.slug}`}
                        className="group"
                      >
                        <div className="h-full bg-white rounded-xl border-2 border-gray-100 hover:border-primary-300 hover:shadow-lg transition-all duration-300 p-6">
                          <div className="flex items-start gap-4 mb-3">
                            <div className="p-2 bg-gray-50 rounded-lg group-hover:bg-primary-50 transition-colors">
                              <DocumentTextIcon className="w-5 h-5 text-gray-400 group-hover:text-primary-600 transition-colors" />
                            </div>
                            <div className="flex-1 min-w-0">
                              <h3 className="font-bold text-gray-900 mb-2 group-hover:text-primary-700 transition-colors line-clamp-2">
                                {doc.metadata.title}
                              </h3>
                              {doc.metadata.description && (
                                <p className="text-sm text-gray-600 line-clamp-2 leading-relaxed">
                                  {doc.metadata.description}
                                </p>
                              )}
                            </div>
                          </div>
                          
                          {/* Footer */}
                          <div className="flex items-center justify-between mt-4 pt-4 border-t border-gray-100">
                            {doc.metadata.date && (
                              <span className="text-xs text-gray-500">{doc.metadata.date}</span>
                            )}
                            <ArrowRightIcon className="w-4 h-4 text-gray-400 group-hover:text-primary-600 group-hover:translate-x-1 transition-all ml-auto" />
                          </div>
                        </div>
                      </Link>
                    ))}
                  </div>
                </div>
              );
            })}
          </div>

          {/* Quick Help Section */}
          <div className="mt-20 relative overflow-hidden rounded-3xl">
            <div className="absolute inset-0 bg-gradient-to-br from-primary-900 via-primary-800 to-secondary-700"></div>
            <div className="absolute inset-0 opacity-10">
              <div className="absolute inset-0" style={{
                backgroundImage: `url("data:image/svg+xml,%3Csvg width='40' height='40' viewBox='0 0 40 40' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='%23ffffff' fill-opacity='1' fill-rule='evenodd'%3E%3Cpath d='M0 40L40 0H20L0 20M40 40V20L20 40'/%3E%3C/g%3E%3C/svg%3E")`,
              }}></div>
            </div>
            
            <div className="relative p-12">
              <div className="text-center mb-10">
                <h2 className="text-3xl font-bold text-white mb-3">{t('docs.help.title')}</h2>
                <p className="text-blue-100 text-lg">{t('docs.help.subtitle')}</p>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-3 gap-6 max-w-5xl mx-auto">
                <Link
                  href="/support"
                  className="group relative bg-white/10 backdrop-blur-sm rounded-2xl p-6 hover:bg-white/20 transition-all duration-300 border border-white/20"
                >
                  <div className="text-4xl mb-4">💬</div>
                  <h3 className="text-xl font-bold text-white mb-2">{t('docs.help.support.title')}</h3>
                  <p className="text-blue-100 text-sm leading-relaxed">
                    {t('docs.help.support.description')}
                  </p>
                  <div className="absolute bottom-6 right-6">
                    <ArrowRightIcon className="w-5 h-5 text-white/60 group-hover:text-white group-hover:translate-x-1 transition-all" />
                  </div>
                </Link>

                <Link
                  href="/docs/api"
                  className="group relative bg-white/10 backdrop-blur-sm rounded-2xl p-6 hover:bg-white/20 transition-all duration-300 border border-white/20"
                >
                  <div className="text-4xl mb-4">🔧</div>
                  <h3 className="text-xl font-bold text-white mb-2">{t('docs.help.api.title')}</h3>
                  <p className="text-blue-100 text-sm leading-relaxed">
                    {t('docs.help.api.description')}
                  </p>
                  <div className="absolute bottom-6 right-6">
                    <ArrowRightIcon className="w-5 h-5 text-white/60 group-hover:text-white group-hover:translate-x-1 transition-all" />
                  </div>
                </Link>

                <Link
                  href="/community"
                  className="group relative bg-white/10 backdrop-blur-sm rounded-2xl p-6 hover:bg-white/20 transition-all duration-300 border border-white/20"
                >
                  <div className="text-4xl mb-4">👥</div>
                  <h3 className="text-xl font-bold text-white mb-2">{t('docs.help.community.title')}</h3>
                  <p className="text-blue-100 text-sm leading-relaxed">
                    {t('docs.help.community.description')}
                  </p>
                  <div className="absolute bottom-6 right-6">
                    <ArrowRightIcon className="w-5 h-5 text-white/60 group-hover:text-white group-hover:translate-x-1 transition-all" />
                  </div>
                </Link>
              </div>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}

export const getStaticProps: GetStaticProps = async ({ locale }) => {
  const currentLocale = (locale || 'zh') as Locale;
  const docs = getAllDocs(currentLocale);
  const categories = getDocCategories(currentLocale);

  return {
    props: {
      docs,
      categories,
      initialLocale: currentLocale,
    },
  };
};

