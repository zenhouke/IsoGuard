'use client';

export default function UsageStats() {
  const bandwidthData = [
    { date: '10-24', upload: 2.5, download: 5.3 },
    { date: '10-25', upload: 3.1, download: 6.2 },
    { date: '10-26', upload: 2.8, download: 4.9 },
    { date: '10-27', upload: 3.5, download: 7.1 },
    { date: '10-28', upload: 2.9, download: 5.8 },
    { date: '10-29', upload: 3.2, download: 6.5 },
    { date: '10-30', upload: 2.7, download: 5.1 },
  ];

  const deviceStats = [
    { name: 'MacBook Pro', usage: 35, percentage: 38.9 },
    { name: 'iPhone 13', usage: 25, percentage: 27.8 },
    { name: 'Windows PC', usage: 30, percentage: 33.3 },
  ];

  const totalBandwidth = bandwidthData.reduce((sum, day) => sum + day.upload + day.download, 0);
  const maxValue = Math.max(...bandwidthData.map(d => Math.max(d.upload, d.download)));

  return (
    <section className="py-16 px-4">
      <div className="container mx-auto max-w-7xl">
        <h1 className="text-3xl font-bold text-text-dark mb-8">使用量统计</h1>

        {/* Bandwidth Usage Chart */}
        <div className="bg-white rounded-xl shadow-md p-6 mb-12">
          <h2 className="text-2xl font-bold text-text-dark mb-6">流量使用趋势（过去7天）</h2>
          <div className="space-y-4">
            {bandwidthData.map((day, index) => (
              <div key={index} className="flex items-center">
                <div className="w-16 text-sm text-text-medium">{day.date}</div>
                <div className="flex-1 flex items-center space-x-2">
                  <div className="flex-1 bg-gray-100 rounded-full h-8 overflow-hidden">
                    <div className="flex h-full">
                      <div
                        className="bg-primary-500 flex items-center justify-end pr-2 text-xs text-white"
                        style={{ width: `${(day.upload / maxValue) * 100}%` }}
                      >
                        {day.upload > 2 && `${day.upload}GB`}
                      </div>
                      <div
                        className="bg-secondary-500 flex items-center justify-end pr-2 text-xs text-white"
                        style={{ width: `${(day.download / maxValue) * 100}%` }}
                      >
                        {day.download > 2 && `${day.download}GB`}
                      </div>
                    </div>
                  </div>
                  <div className="text-sm text-text-dark font-medium w-24 text-right">
                    {(day.upload + day.download).toFixed(1)} GB
                  </div>
                </div>
              </div>
            ))}
          </div>
          <div className="mt-6 flex items-center justify-center space-x-6">
            <div className="flex items-center">
              <div className="w-4 h-4 bg-primary-500 rounded mr-2"></div>
              <span className="text-sm text-text-medium">上传</span>
            </div>
            <div className="flex items-center">
              <div className="w-4 h-4 bg-secondary-500 rounded mr-2"></div>
              <span className="text-sm text-text-medium">下载</span>
            </div>
          </div>
        </div>

        {/* Device Usage */}
        <div className="bg-white rounded-xl shadow-md p-6 mb-12">
          <h2 className="text-2xl font-bold text-text-dark mb-6">设备使用统计</h2>
          <div className="space-y-6">
            {deviceStats.map((device, index) => (
              <div key={index}>
                <div className="flex justify-between items-center mb-2">
                  <span className="text-sm font-medium text-text-dark">{device.name}</span>
                  <span className="text-sm text-text-medium">{device.usage}GB ({device.percentage}%)</span>
                </div>
                <div className="w-full bg-gray-200 rounded-full h-3">
                  <div
                    className="bg-primary-600 h-3 rounded-full transition-all duration-500"
                    style={{ width: `${device.percentage}%` }}
                  ></div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Connection History */}
        <div className="bg-white rounded-xl shadow-md p-6">
          <h2 className="text-2xl font-bold text-text-dark mb-6">连接历史</h2>
          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    连接时间
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    断开时间
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    设备
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    持续时长
                  </th>
                  <th
                    scope="col"
                    className="px-6 py-3 text-left text-xs font-medium text-text-medium uppercase tracking-wider"
                  >
                    流量
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                <tr>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    2025-10-30 09:15
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    2025-10-30 11:30
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-medium">
                    MacBook Pro
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-medium">
                    2小时15分钟
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    3.8 GB
                  </td>
                </tr>
                <tr>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    2025-10-29 14:20
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    2025-10-29 18:45
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-medium">
                    iPhone 13
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-medium">
                    4小时25分钟
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-text-dark">
                    2.3 GB
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>
  );
}

