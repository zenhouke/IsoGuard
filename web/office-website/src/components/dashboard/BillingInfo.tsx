'use client';

import { CheckCircleIcon, ArrowDownTrayIcon } from '@heroicons/react/24/solid';

export default function BillingInfo() {
  const invoices = [
    { id: 'INV-2024-001', date: '2025-10-01', amount: 9.99, status: 'paid', pdfUrl: '#' },
    { id: 'INV-2024-002', date: '2025-09-01', amount: 9.99, status: 'paid', pdfUrl: '#' },
    { id: 'INV-2024-003', date: '2025-08-01', amount: 9.99, status: 'paid', pdfUrl: '#' },
  ];

  const currentPlan = {
    name: '个人标准版',
    price: 9.99,
    billingCycle: '月付',
    renewalDate: '2025-11-01',
  };

  return (
    <section className="py-16 px-4">
      <div className="container mx-auto max-w-7xl">
        <h1 className="text-3xl font-bold text-text-dark mb-8">计费信息</h1>

        {/* Current Plan */}
        <div className="bg-white rounded-xl shadow-md p-6 mb-12">
          <h2 className="text-2xl font-bold text-text-dark mb-6">当前套餐</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <p className="text-text-medium text-sm mb-2">套餐名称</p>
              <p className="text-xl font-bold text-text-dark">{currentPlan.name}</p>
            </div>
            <div>
              <p className="text-text-medium text-sm mb-2">价格</p>
              <p className="text-xl font-bold text-text-dark">
                ${currentPlan.price} / {currentPlan.billingCycle}
              </p>
            </div>
            <div>
              <p className="text-text-medium text-sm mb-2">续费日期</p>
              <p className="text-xl font-bold text-text-dark">{currentPlan.renewalDate}</p>
            </div>
            <div className="flex items-end">
              <button className="btn-primary">升级套餐</button>
            </div>
          </div>
        </div>

        {/* Payment Method */}
        <div className="bg-white rounded-xl shadow-md p-6 mb-12">
          <h2 className="text-2xl font-bold text-text-dark mb-6">支付方式</h2>
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center">
              <div className="w-12 h-8 bg-gray-200 rounded mr-4 flex items-center justify-center">
                <span className="text-xs font-bold">VISA</span>
              </div>
              <div>
                <p className="font-medium">**** **** **** 4242</p>
                <p className="text-sm text-text-medium">有效期: 12/2026</p>
              </div>
            </div>
            <button className="text-primary hover:underline">更改</button>
          </div>
        </div>

        {/* Invoices */}
        <div className="bg-white rounded-xl shadow-md p-6">
          <h2 className="text-2xl font-bold text-text-dark mb-6">账单历史</h2>
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    账单编号
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    日期
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    金额
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    状态
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    操作
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {invoices.map((invoice) => (
                  <tr key={invoice.id}>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-text-dark">
                      {invoice.id}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-text-medium">
                      {invoice.date}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                      ${invoice.amount}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      <span className="px-2 inline-flex items-center text-xs leading-5 font-semibold rounded-full bg-green-100 text-green-800">
                        <CheckCircleIcon className="h-4 w-4 mr-1" />
                        已支付
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      <a
                        href={invoice.pdfUrl}
                        className="text-primary hover:text-primary-700 inline-flex items-center"
                      >
                        <ArrowDownTrayIcon className="h-4 w-4 mr-1" />
                        下载
                      </a>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>
  );
}

