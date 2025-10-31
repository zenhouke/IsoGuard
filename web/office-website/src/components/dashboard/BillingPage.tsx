'use client';

import { useState, useEffect } from 'react';
import {
  CheckCircleIcon,
  ArrowDownTrayIcon,
  CreditCardIcon,
  ClockIcon,
  ExclamationCircleIcon,
} from '@heroicons/react/24/outline';
import DashboardNav from './DashboardNav';
import { useI18n } from '../../lib/i18n/context';
import { getBillingData, downloadInvoice, toggleAutoRenew, type BillingData } from '../../lib/api/mockBillingApi';

export default function BillingPage() {
  const { t } = useI18n();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [billingData, setBillingData] = useState<BillingData | null>(null);

  useEffect(() => {
    const fetchBillingData = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await getBillingData();
        
        if (response.success && response.data) {
          setBillingData(response.data);
        } else {
          setError(response.error || '获取计费数据失败');
        }
      } catch (err) {
        setError('网络错误，请稍后重试');
      } finally {
        setLoading(false);
      }
    };

    fetchBillingData();
  }, []);

  const handleDownloadInvoice = async (invoiceId: string) => {
    try {
      const response = await downloadInvoice(invoiceId);
      if (response.success && response.data && response.filename) {
        const url = URL.createObjectURL(response.data);
        const a = document.createElement('a');
        a.href = url;
        a.download = response.filename;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
      } else {
        alert(response.error || '下载失败');
      }
    } catch (err) {
      alert('下载失败，请稍后重试');
    }
  };

  const handleToggleAutoRenew = async () => {
    if (!billingData) return;
    
    const newValue = !billingData.currentPlan.autoRenew;
    try {
      const response = await toggleAutoRenew(newValue);
      if (response.success) {
        setBillingData({
          ...billingData,
          currentPlan: {
            ...billingData.currentPlan,
            autoRenew: newValue,
          },
        });
      } else {
        alert(response.error || '操作失败');
      }
    } catch (err) {
      alert('操作失败，请稍后重试');
    }
  };

  if (loading) {
    return (
      <DashboardNav activeTab="billing">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div className="flex items-center justify-center h-64">
            <div className="text-center">
              <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
              <p className="mt-4 text-gray-600">加载中...</p>
            </div>
          </div>
        </div>
      </DashboardNav>
    );
  }

  if (error || !billingData) {
    return (
      <DashboardNav activeTab="billing">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
          <div className="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
            <p className="text-red-600 font-medium">{error || '加载失败'}</p>
            <button
              onClick={() => window.location.reload()}
              className="mt-4 px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700"
            >
              重新加载
            </button>
          </div>
        </div>
      </DashboardNav>
    );
  }

  const { currentPlan, currentBill, invoices, paymentMethods } = billingData;

  return (
    <DashboardNav activeTab="billing">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* 当前套餐 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('billing.currentPlan.title') || '当前套餐'}
          </h2>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <p className="text-sm text-gray-500 mb-2">
                {t('billing.currentPlan.planName') || '套餐名称'}
              </p>
              <p className="text-2xl font-bold text-gray-900">{currentPlan.name}</p>
              <p className="text-lg text-gray-600 mt-1">
                ${currentPlan.price} / {t(`billing.cycle.${currentPlan.billingCycle}`) || '月'}
              </p>
            </div>

            <div>
              <p className="text-sm text-gray-500 mb-2">
                {t('billing.currentPlan.nextRenewal') || '下次续费'}
              </p>
              <p className="text-xl font-semibold text-gray-900">{currentPlan.renewalDate}</p>
              <div className="mt-2 flex items-center space-x-2">
                <label className="flex items-center cursor-pointer">
                  <input
                    type="checkbox"
                    checked={currentPlan.autoRenew}
                    onChange={handleToggleAutoRenew}
                    className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <span className="ml-2 text-sm text-gray-700">
                    {t('billing.currentPlan.autoRenew') || '自动续费'}
                  </span>
                </label>
              </div>
            </div>
          </div>

          <div className="mt-6 pt-6 border-t border-gray-200">
            <p className="text-sm font-medium text-gray-700 mb-3">
              {t('billing.currentPlan.features') || '套餐包含'}：
            </p>
            <ul className="grid grid-cols-2 gap-2">
              {currentPlan.features.map((feature, index) => (
                <li key={index} className="flex items-center text-sm text-gray-600">
                  <CheckCircleIcon className="h-4 w-4 text-green-500 mr-2 flex-shrink-0" />
                  {feature}
                </li>
              ))}
            </ul>
          </div>

          <div className="mt-6 flex gap-3">
            <button className="px-6 py-2.5 bg-primary-600 text-white rounded-lg font-medium hover:bg-primary-700 transition-colors">
              {t('billing.currentPlan.upgrade') || '升级套餐'}
            </button>
            <button className="px-6 py-2.5 border-2 border-gray-300 text-gray-700 rounded-lg font-medium hover:bg-gray-50 transition-colors">
              {t('billing.currentPlan.switchToYearly') || '切换到年付（节省20%）'}
            </button>
          </div>
        </div>

        {/* 本月账单预览 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('billing.currentBill.title') || '本月账单预览'}
          </h2>

          <div className="space-y-3">
            <div className="flex justify-between items-center">
              <span className="text-gray-600">{t('billing.currentBill.subscription') || '标准版订阅费'}</span>
              <span className="font-semibold text-gray-900">${currentBill.subscriptionFee.toFixed(2)}</span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-gray-600">{t('billing.currentBill.overage') || '超额流量费'} ({billingData.usageDetails.overageBandwidth}GB)</span>
              <span className="font-semibold text-gray-900">${currentBill.overageFee.toFixed(2)}</span>
            </div>
            <div className="border-t border-gray-200 pt-3 flex justify-between items-center">
              <span className="text-gray-600">{t('billing.currentBill.subtotal') || '小计'}</span>
              <span className="font-semibold text-gray-900">${currentBill.subtotal.toFixed(2)}</span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-gray-600">{t('billing.currentBill.tax') || '税费'} (10%)</span>
              <span className="font-semibold text-gray-900">${currentBill.tax.toFixed(2)}</span>
            </div>
            <div className="border-t-2 border-gray-300 pt-3 flex justify-between items-center">
              <span className="text-lg font-bold text-gray-900">{t('billing.currentBill.total') || '总计'}</span>
              <span className="text-2xl font-bold text-primary-600">${currentBill.total.toFixed(2)}</span>
            </div>
          </div>

          <div className="mt-6 bg-blue-50 border border-blue-200 rounded-lg p-4 flex items-start space-x-3">
            <ClockIcon className="h-5 w-5 text-blue-600 flex-shrink-0 mt-0.5" />
            <p className="text-sm text-blue-800">
              {t('billing.currentBill.nextBilling') || '将于'} <span className="font-semibold">{currentBill.nextBillingDate}</span> {t('billing.currentBill.autoDeduct') || '自动扣款'}
            </p>
          </div>
        </div>

        {/* 支付方式 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('billing.paymentMethods.title') || '支付方式'}
          </h2>

          <div className="space-y-4">
            {paymentMethods.map((method) => (
              <div
                key={method.id}
                className="flex items-center justify-between p-4 border-2 border-gray-200 rounded-lg hover:border-primary-300 transition-colors"
              >
                <div className="flex items-center space-x-4">
                  <div className="w-12 h-8 bg-gray-100 rounded flex items-center justify-center">
                    {method.type === 'card' && (
                      <CreditCardIcon className="h-6 w-6 text-gray-600" />
                    )}
                    {method.type === 'paypal' && (
                      <span className="text-xs font-bold text-blue-600">PayPal</span>
                    )}
                  </div>
                  <div>
                    <p className="font-medium text-gray-900">
                      {method.type === 'card' && `**** **** **** ${method.lastFour}`}
                      {method.type === 'paypal' && 'PayPal Account'}
                    </p>
                    <p className="text-sm text-gray-500">
                      {method.type === 'card' && `${t('billing.paymentMethods.expiry') || '有效期'}: ${method.expiryDate}`}
                      {method.isDefault && (
                        <span className="ml-2 px-2 py-0.5 bg-primary-100 text-primary-700 text-xs font-medium rounded">
                          {t('billing.paymentMethods.default') || '默认'}
                        </span>
                      )}
                    </p>
                  </div>
                </div>
                <button className="text-sm text-gray-600 hover:text-red-600 font-medium">
                  {t('billing.paymentMethods.delete') || '删除'}
                </button>
              </div>
            ))}
          </div>

          <button className="mt-4 w-full py-3 border-2 border-dashed border-gray-300 rounded-lg text-gray-600 hover:border-primary-500 hover:text-primary-600 font-medium transition-colors">
            + {t('billing.paymentMethods.add') || '添加新的支付方式'}
          </button>
        </div>

        {/* 账单历史 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('billing.invoices.title') || '账单历史'}
          </h2>

          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.invoiceId') || '账单编号'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.date') || '日期'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.description') || '描述'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.amount') || '金额'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.status') || '状态'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('billing.invoices.action') || '操作'}
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {invoices.map((invoice) => (
                  <tr key={invoice.id} className="hover:bg-gray-50">
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {invoice.id}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                      {invoice.date}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                      {invoice.description}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-semibold text-gray-900">
                      ${invoice.amount}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      {invoice.status === 'paid' && (
                        <span className="px-2 inline-flex items-center text-xs leading-5 font-semibold rounded-full bg-green-100 text-green-800">
                          <CheckCircleIcon className="h-4 w-4 mr-1" />
                          {t('billing.invoices.paid') || '已支付'}
                        </span>
                      )}
                      {invoice.status === 'pending' && (
                        <span className="px-2 inline-flex items-center text-xs leading-5 font-semibold rounded-full bg-yellow-100 text-yellow-800">
                          <ClockIcon className="h-4 w-4 mr-1" />
                          {t('billing.invoices.pending') || '待支付'}
                        </span>
                      )}
                      {invoice.status === 'overdue' && (
                        <span className="px-2 inline-flex items-center text-xs leading-5 font-semibold rounded-full bg-red-100 text-red-800">
                          <ExclamationCircleIcon className="h-4 w-4 mr-1" />
                          {t('billing.invoices.overdue') || '逾期'}
                        </span>
                      )}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      <button
                        onClick={() => handleDownloadInvoice(invoice.id)}
                        className="text-primary-600 hover:text-primary-700 inline-flex items-center font-medium"
                      >
                        <ArrowDownTrayIcon className="h-4 w-4 mr-1" />
                        {t('billing.invoices.download') || '下载'}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <button className="mt-6 text-sm text-primary-600 hover:text-primary-700 font-medium">
            {t('billing.invoices.downloadAll') || '下载全部账单'}
          </button>
        </div>
      </div>
    </DashboardNav>
  );
}

