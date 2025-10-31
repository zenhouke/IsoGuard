'use client';

import { useI18n } from '../../lib/i18n/context';

export default function OverageBilling() {
  const { t } = useI18n();

  const overageItems = [
    { nameKey: 'traffic', priceKey: 'trafficPrice' },
    { nameKey: 'users', priceKey: 'usersPrice' },
    { nameKey: 'ip', priceKey: 'ipPrice' },
    { nameKey: 'bandwidth', priceKey: 'bandwidthPrice' },
  ];

  return (
    <section className="py-16 px-4 bg-white">
      <div className="container mx-auto max-w-4xl">
        <h2 className="text-3xl font-bold text-center text-text-dark mb-4">
          {t('pricingPage.overage.title')}
        </h2>
        <p className="text-center text-text-medium mb-12">
          {t('pricingPage.overage.subtitle')}
        </p>

        <div className="bg-background-light rounded-2xl p-8 shadow-md">
          <div className="space-y-4 mb-6">
            {overageItems.map((item) => (
              <div
                key={item.nameKey}
                className="flex justify-between items-center py-3 border-b border-gray-200 last:border-b-0"
              >
                <span className="text-text-dark font-medium">
                  {t(`pricingPage.overage.items.${item.nameKey}`)}
                </span>
                <span className="text-primary font-semibold">
                  {t(`pricingPage.overage.items.${item.priceKey}`)}
                </span>
              </div>
            ))}
          </div>

          <p className="text-text-medium text-center">
            {t('pricingPage.overage.note')}
          </p>
        </div>
      </div>
    </section>
  );
}

