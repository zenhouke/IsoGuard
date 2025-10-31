'use client';

import { CheckIcon, XMarkIcon } from '@heroicons/react/24/solid';
import { useI18n } from '../../lib/i18n/context';

export default function FeatureComparison() {
  const { t } = useI18n();

  const features = [
    {
      nameKey: 'traffic',
      free: '5GB',
      standard: '100GB',
      pro: t('pricingPage.comparison.values.unlimited'),
      entStandard: t('pricingPage.comparison.values.perUser'),
      entPro: t('pricingPage.comparison.values.unlimited'),
    },
    {
      nameKey: 'bandwidth',
      free: '5Mbps',
      standard: '50Mbps',
      pro: t('pricingPage.comparison.values.noLimit'),
      entStandard: '100Mbps',
      entPro: t('pricingPage.comparison.values.noLimit'),
    },
    {
      nameKey: 'ipType',
      free: t('pricingPage.comparison.values.shared'),
      standard: t('pricingPage.comparison.values.dedicated'),
      pro: t('pricingPage.comparison.values.multiRegion'),
      entStandard: t('pricingPage.comparison.values.shared'),
      entPro: t('pricingPage.comparison.values.dedicated'),
    },
    {
      nameKey: 'devices',
      free: '1',
      standard: '3',
      pro: '10',
      entStandard: '-',
      entPro: '-',
    },
    {
      nameKey: 'users',
      free: '-',
      standard: '-',
      pro: '-',
      entStandard: t('pricingPage.comparison.values.users5to20'),
      entPro: t('pricingPage.comparison.values.users20to50'),
    },
    {
      nameKey: 'networking',
      free: false,
      standard: false,
      pro: false,
      entStandard: true,
      entPro: true,
    },
    {
      nameKey: 'namespace',
      free: true,
      standard: true,
      pro: true,
      entStandard: true,
      entPro: true,
    },
    {
      nameKey: 'wireguard',
      free: true,
      standard: true,
      pro: true,
      entStandard: true,
      entPro: true,
    },
    {
      nameKey: 'stats',
      free: true,
      standard: true,
      pro: true,
      entStandard: true,
      entPro: true,
    },
    {
      nameKey: 'api',
      free: false,
      standard: false,
      pro: true,
      entStandard: true,
      entPro: true,
    },
    {
      nameKey: 'audit',
      free: false,
      standard: false,
      pro: false,
      entStandard: false,
      entPro: true,
    },
    {
      nameKey: 'support',
      free: t('pricingPage.comparison.values.basic'),
      standard: t('pricingPage.comparison.values.email'),
      pro: t('pricingPage.comparison.values.phone'),
      entStandard: t('pricingPage.comparison.values.phone'),
      entPro: t('pricingPage.comparison.values.support247'),
    },
    {
      nameKey: 'sla',
      free: '-',
      standard: '99%',
      pro: '99.9%',
      entStandard: '99.9%',
      entPro: '99.95%',
    },
  ];

  const renderValue = (value: string | boolean) => {
    if (typeof value === 'boolean') {
      return value ? (
        <CheckIcon className="w-5 h-5 text-secondary mx-auto" />
      ) : (
        <XMarkIcon className="w-5 h-5 text-gray-300 mx-auto" />
      );
    }
    return <span className="text-text-dark">{value}</span>;
  };

  return (
    <section className="py-16 px-4 bg-background-light">
      <div className="container mx-auto max-w-7xl">
        <h2 className="text-3xl font-bold text-center text-text-dark mb-12">
          {t('pricingPage.comparison.title')}
        </h2>

        <div className="bg-white rounded-2xl shadow-lg overflow-hidden">
          {/* 桌面版表格 */}
          <div className="hidden md:block overflow-x-auto">
            <table className="w-full">
              <thead className="bg-primary text-white">
                <tr>
                  <th className="px-6 py-4 text-left font-semibold">
                    {t('pricingPage.comparison.features.traffic').split('/')[0] || '功能特性'}
                  </th>
                  <th className="px-6 py-4 text-center font-semibold">
                    {t('pricingPage.comparison.plans.free')}
                  </th>
                  <th className="px-6 py-4 text-center font-semibold">
                    {t('pricingPage.comparison.plans.standard')}
                  </th>
                  <th className="px-6 py-4 text-center font-semibold">
                    {t('pricingPage.comparison.plans.pro')}
                  </th>
                  <th className="px-6 py-4 text-center font-semibold">
                    {t('pricingPage.comparison.plans.entStandard')}
                  </th>
                  <th className="px-6 py-4 text-center font-semibold">
                    {t('pricingPage.comparison.plans.entPro')}
                  </th>
                </tr>
              </thead>
              <tbody>
                {features.map((feature, index) => (
                  <tr
                    key={feature.nameKey}
                    className={index % 2 === 0 ? 'bg-gray-50' : 'bg-white'}
                  >
                    <td className="px-6 py-4 font-medium text-text-dark">
                      {t(`pricingPage.comparison.features.${feature.nameKey}`)}
                    </td>
                    <td className="px-6 py-4 text-center">
                      {renderValue(feature.free)}
                    </td>
                    <td className="px-6 py-4 text-center">
                      {renderValue(feature.standard)}
                    </td>
                    <td className="px-6 py-4 text-center">
                      {renderValue(feature.pro)}
                    </td>
                    <td className="px-6 py-4 text-center">
                      {renderValue(feature.entStandard)}
                    </td>
                    <td className="px-6 py-4 text-center">
                      {renderValue(feature.entPro)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* 移动版卡片 */}
          <div className="md:hidden p-4 space-y-4">
            {features.map((feature) => (
              <div key={feature.nameKey} className="border-b border-gray-200 pb-4">
                <h3 className="font-semibold text-text-dark mb-3">
                  {t(`pricingPage.comparison.features.${feature.nameKey}`)}
                </h3>
                <div className="grid grid-cols-2 gap-2 text-sm">
                  <div>
                    <span className="text-text-medium">
                      {t('pricingPage.comparison.plans.free')}:
                    </span>{' '}
                    {renderValue(feature.free)}
                  </div>
                  <div>
                    <span className="text-text-medium">
                      {t('pricingPage.comparison.plans.standard')}:
                    </span>{' '}
                    {renderValue(feature.standard)}
                  </div>
                  <div>
                    <span className="text-text-medium">
                      {t('pricingPage.comparison.plans.pro')}:
                    </span>{' '}
                    {renderValue(feature.pro)}
                  </div>
                  <div>
                    <span className="text-text-medium">
                      {t('pricingPage.comparison.plans.entStandard')}:
                    </span>{' '}
                    {renderValue(feature.entStandard)}
                  </div>
                  <div className="col-span-2">
                    <span className="text-text-medium">
                      {t('pricingPage.comparison.plans.entPro')}:
                    </span>{' '}
                    {renderValue(feature.entPro)}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
