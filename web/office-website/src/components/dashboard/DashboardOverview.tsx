'use client';

import { ArrowUpIcon, ArrowDownIcon } from '@heroicons/react/24/solid';
import { getUsageData } from '../../lib/mock-api';

export default function DashboardOverview() {
  const usageData = getUsageData();

  const stats = [
    { 
      name: '本月流量使用', 
      value: `${usageData.bandwidth.used}GB`, 
      total: `${usageData.bandwidth.total}GB`,
      change: '+12%',
      trend: 'up'
    },
    { 
      name: '活跃设备', 
      value: usageData.devices.active.toString(), 
      total: `${usageData.devices.total}台`,
      change: '无变化',
      trend: 'neutral'
    },
    { 
      name: '本月费用', 
      value: `$${usageData.billing.current}`, 
      total: '',
      change: '-5%',
      trend: 'down'
    },
    { 
      name: '连接时长', 
      value: `${usageData.connectionTime}小时`, 
      total: '',
      change: '+8%',
      trend: 'up'
    },
  ];

  return (
    <div className="container mx-auto max-w-7xl px-4 py-12">
      {/* 页面标题 */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-text-dark mb-2">控制面板</h1>
        <p className="text-text-medium">欢迎回来！这里是您的服务概览</p>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-12">
        {stats.map((stat) => (
          <div
            key={stat.name}
            className="bg-white rounded-xl p-6 shadow-md hover:shadow-lg transition-shadow"
          >
            <p className="text-sm text-text-medium mb-2">{stat.name}</p>
            <div className="flex items-baseline justify-between">
              <p className="text-3xl font-bold text-text-dark">{stat.value}</p>
              {stat.total && (
                <p className="text-sm text-text-medium">/ {stat.total}</p>
              )}
            </div>
            <div className="mt-4 flex items-center">
              {stat.trend === 'up' && (
                <ArrowUpIcon className="w-4 h-4 text-green-500 mr-1" />
              )}
              {stat.trend === 'down' && (
                <ArrowDownIcon className="w-4 h-4 text-red-500 mr-1" />
              )}
              <span className={`text-sm ${
                stat.trend === 'up' ? 'text-green-500' : 
                stat.trend === 'down' ? 'text-red-500' : 
                'text-text-medium'
              }`}>
                {stat.change}
              </span>
              <span className="text-sm text-text-medium ml-2">较上月</span>
            </div>
          </div>
        ))}
      </div>

      {/* 快速操作 */}
      <div className="bg-white rounded-xl p-8 shadow-md mb-12">
        <h2 className="text-2xl font-bold text-text-dark mb-6">快速操作</h2>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <button className="px-6 py-4 bg-primary text-white rounded-lg hover:bg-primary/90 transition-colors">
            添加新设备
          </button>
          <button className="px-6 py-4 bg-white border-2 border-primary text-primary rounded-lg hover:bg-primary/5 transition-colors">
            下载配置文件
          </button>
          <button className="px-6 py-4 bg-white border-2 border-gray-300 text-text-dark rounded-lg hover:bg-gray-50 transition-colors">
            查看使用详情
          </button>
        </div>
      </div>

      {/* 最近活动 */}
      <div className="bg-white rounded-xl p-8 shadow-md">
        <h2 className="text-2xl font-bold text-text-dark mb-6">最近活动</h2>
        <div className="space-y-4">
          {usageData.recentActivity.map((activity, index) => (
            <div
              key={index}
              className="flex items-center justify-between py-4 border-b last:border-b-0"
            >
              <div>
                <p className="font-medium text-text-dark">{activity.action}</p>
                <p className="text-sm text-text-medium">{activity.device}</p>
              </div>
              <div className="text-right">
                <p className="text-sm text-text-medium">{activity.time}</p>
                <p className={`text-sm font-medium ${
                  activity.status === 'success' ? 'text-green-500' : 'text-red-500'
                }`}>
                  {activity.status === 'success' ? '成功' : '失败'}
                </p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

