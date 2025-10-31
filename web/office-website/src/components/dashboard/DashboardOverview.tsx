'use client';

import { useState, useEffect } from 'react';
import {
  ClipboardDocumentIcon,
  CheckCircleIcon,
  ArrowUpRightIcon,
  ArrowDownTrayIcon,
  KeyIcon,
  DocumentTextIcon,
  ChatBubbleLeftRightIcon,
} from '@heroicons/react/24/outline';
import DashboardNav from './DashboardNav';
import { useI18n } from '../../lib/i18n/context';
import { getDashboardData, downloadConfig, resetKey, type DashboardData } from '../../lib/api/mockDashboardApi';

export default function DashboardOverview() {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [dashboardData, setDashboardData] = useState<DashboardData | null>(null);

  // 从 API 获取 Dashboard 数据
  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await getDashboardData();
        
        if (response.success && response.data) {
          setDashboardData(response.data);
        } else {
          setError(response.error || '获取数据失败');
        }
      } catch (err) {
        setError('网络错误，请稍后重试');
      } finally {
        setLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

  const handleCopyIP = () => {
    if (dashboardData?.exitIP) {
      navigator.clipboard.writeText(dashboardData.exitIP);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const handleDownloadConfig = async () => {
    try {
      const response = await downloadConfig();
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

  const handleResetKey = async () => {
    if (!confirm('确定要重置密钥吗？这将使当前配置失效。')) {
      return;
    }
    
    try {
      const response = await resetKey();
      if (response.success) {
        alert(`密钥已重置\n新公钥: ${response.newPublicKey}`);
      } else {
        alert(response.error || '重置失败');
      }
    } catch (err) {
      alert('重置失败，请稍后重试');
    }
  };

  // 加载状态
  if (loading) {
    return (
      <DashboardNav activeTab="overview">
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

  // 错误状态
  if (error || !dashboardData) {
    return (
      <DashboardNav activeTab="overview">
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

  const { currentPlan, usageData, exitIP, connectionStatus, monthlyCost, trafficTrend } = dashboardData;
  const maxTraffic = Math.max(...trafficTrend.map((d) => d.traffic));
  const usagePercentage = (usageData.bandwidth.used / usageData.bandwidth.total) * 100;
  const isEnterprise = currentPlan.userType === 'enterprise';

  return (
    <DashboardNav activeTab="overview">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* 当前套餐信息条 */}
        <div className="mb-8 flex items-center justify-between bg-blue-50 border border-blue-200 rounded-lg px-6 py-4">
          <div className="flex items-center space-x-3">
            <div className="flex-shrink-0">
              <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
                {isEnterprise ? (
                  <svg className="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                  </svg>
                ) : (
                  <svg className="w-6 h-6 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 3v4M3 5h4M6 17v4m-2-2h4m5-16l2.286 6.857L21 12l-5.714 2.143L13 21l-2.286-6.857L5 12l5.714-2.143L13 3z" />
                  </svg>
                )}
              </div>
            </div>
            <div>
              <p className="text-sm text-blue-600 font-medium">
                {isEnterprise ? (t('dashboard.enterprisePlan') || '企业套餐') : (t('dashboard.currentPlan') || '当前套餐')}
              </p>
              <p className="text-lg font-bold text-blue-900">{currentPlan.name}</p>
              {isEnterprise && currentPlan.companyName && (
                <p className="text-sm text-blue-700 mt-1">
                  {currentPlan.companyName} · {currentPlan.employeeCount} {t('dashboard.employees') || '名员工'}
                </p>
              )}
            </div>
          </div>
          <button className="inline-flex items-center px-4 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors">
            {isEnterprise ? (t('dashboard.manageSubscription') || '管理订阅') : (t('dashboard.upgradePlan') || '升级套餐')}
            <ArrowUpRightIcon className="ml-2 h-4 w-4" />
          </button>
        </div>

        {/* 本月使用情况 */}
        <div className="mb-8 bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            {t('dashboard.monthlyUsage.title') || '本月使用情况'}
          </h2>
          
          {/* 流量使用进度条 */}
          <div className="mb-4">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-baseline">
                <span className="text-sm font-medium text-gray-700">
                  {t('dashboard.monthlyUsage.trafficUsage') || '流量使用'}：
                </span>
                <span className="ml-2 text-2xl font-bold text-gray-900">
                  {usageData.bandwidth.used}GB
                </span>
                <span className="ml-1 text-sm text-gray-500">
                  / {usageData.bandwidth.total}GB
                </span>
              </div>
              <span className="text-sm text-gray-500">
                {t('dashboard.monthlyUsage.remaining') || '剩余'} {usageData.bandwidth.daysLeft} {t('dashboard.monthlyUsage.days') || '天'}
              </span>
            </div>
            
            <div className="relative w-full h-3 bg-gray-200 rounded-full overflow-hidden">
              <div
                className={`absolute top-0 left-0 h-full rounded-full transition-all duration-500 ${
                  usagePercentage > 80 ? 'bg-red-500' : usagePercentage > 60 ? 'bg-yellow-500' : 'bg-primary-600'
                }`}
                style={{ width: `${usagePercentage}%` }}
              ></div>
            </div>
            
            <div className="mt-2 text-sm text-gray-600">
              {t('dashboard.monthlyUsage.remainingTraffic') || '剩余流量'}：
              <span className="font-medium text-gray-900 ml-1">
                {usageData.bandwidth.remaining}GB
              </span>
            </div>
          </div>

          {/* 其他指标 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 pt-4 border-t border-gray-200">
            <div>
              <p className="text-sm text-gray-500">
                {t('dashboard.monthlyUsage.currentBandwidth') || '当前带宽'}
              </p>
              <p className="mt-1 text-xl font-semibold text-gray-900">
                {usageData.currentSpeed}Mbps
                <span className="text-sm font-normal text-gray-500 ml-1">
                  / {usageData.maxSpeed}Mbps
                </span>
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">
                {t('dashboard.monthlyUsage.onlineDevices') || '在线设备'}
              </p>
              <p className="mt-1 text-xl font-semibold text-gray-900">
                {usageData.devices.active}
                <span className="text-sm font-normal text-gray-500 ml-1">
                  / {usageData.devices.total} {t('dashboard.monthlyUsage.devices') || '台'}
                </span>
              </p>
            </div>
          </div>
        </div>

        {/* 三个卡片：出口IP、连接状态、本月费用 */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          {/* 出口IP */}
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <h3 className="text-sm font-medium text-gray-500 mb-2">
              {t('dashboard.cards.exitIP') || '出口IP'}
            </h3>
            <div className="flex items-center justify-between">
              <p className="text-xl font-mono font-semibold text-gray-900">
                {exitIP}
              </p>
            </div>
            <button
              onClick={handleCopyIP}
              className="mt-4 w-full inline-flex items-center justify-center px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              {copied ? (
                <>
                  <CheckCircleIcon className="h-4 w-4 mr-2 text-green-500" />
                  {t('dashboard.cards.copied') || '已复制'}
                </>
              ) : (
                <>
                  <ClipboardDocumentIcon className="h-4 w-4 mr-2" />
                  {t('dashboard.cards.copy') || '复制'}
                </>
              )}
            </button>
          </div>

          {/* 连接状态 */}
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <h3 className="text-sm font-medium text-gray-500 mb-2">
              {t('dashboard.cards.connectionStatus') || '连接状态'}
            </h3>
            <div className="flex items-center space-x-2 mb-2">
              {connectionStatus.connected ? (
                <>
                  <div className="flex-shrink-0 w-3 h-3 bg-green-500 rounded-full animate-pulse"></div>
                  <span className="text-xl font-semibold text-green-600">
                    {t('dashboard.cards.connected') || '已连接'}
                  </span>
                </>
              ) : (
                <>
                  <div className="flex-shrink-0 w-3 h-3 bg-red-500 rounded-full"></div>
                  <span className="text-xl font-semibold text-red-600">
                    {t('dashboard.cards.disconnected') || '未连接'}
                  </span>
                </>
              )}
            </div>
            <p className="text-sm text-gray-600">
              {t('dashboard.cards.latency') || '延迟'}：
              <span className="font-medium text-gray-900 ml-1">
                {connectionStatus.latency}ms
              </span>
            </p>
          </div>

          {/* 本月费用 */}
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <h3 className="text-sm font-medium text-gray-500 mb-2">
              {t('dashboard.cards.monthlyCost') || '本月费用'}
            </h3>
            <p className="text-3xl font-bold text-gray-900 mb-2">
              ${monthlyCost.amount}
            </p>
            <p className="text-sm text-gray-600">
              {monthlyCost.overage > 0 ? (
                <span className="text-red-600">
                  {t('dashboard.cards.overage') || '超额费用'}：${monthlyCost.overage}
                </span>
              ) : (
                <span className="text-green-600">
                  {t('dashboard.cards.noOverage') || '无超额费用'}
                </span>
              )}
            </p>
          </div>
        </div>

        {/* 流量趋势图 */}
        <div className="mb-8 bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <div className="flex items-center justify-between mb-6">
            <div>
              <h2 className="text-lg font-semibold text-gray-900">
                {t('dashboard.trafficTrend.title') || '流量趋势图'}
              </h2>
              <p className="text-sm text-gray-500 mt-1">
                {t('dashboard.trafficTrend.subtitle') || '最近7天的流量使用情况'}
              </p>
            </div>
            <div className="text-right">
              <p className="text-xs text-gray-500">{t('dashboard.trafficTrend.peak') || '峰值'}</p>
              <p className="text-lg font-bold text-primary-600">{maxTraffic}GB</p>
            </div>
          </div>
          
          {/* 精致的柱状图 */}
          <div className="relative">
            {/* 网格背景线 */}
            <div className="absolute inset-0 flex flex-col justify-between py-2">
              {[0, 1, 2, 3, 4].map((i) => (
                <div key={i} className="border-t border-gray-100"></div>
              ))}
            </div>
            
            {/* 柱状图 */}
            <div className="relative flex items-end justify-around h-48 px-4 py-2">
              {trafficTrend.map((data, index) => {
                const height = Math.max((data.traffic / maxTraffic) * 100, 8); // 最小高度8%
                return (
                  <div key={index} className="flex flex-col items-center" style={{ width: '60px' }}>
                    {/* 柱子容器 */}
                    <div className="relative w-full h-48 flex items-end justify-center">
                      {/* 柱子 */}
                      <div
                        className="w-10 bg-gradient-to-t from-primary-600 via-primary-500 to-primary-400 rounded-t-md hover:from-primary-700 hover:via-primary-600 hover:to-primary-500 transition-all duration-200 cursor-pointer group relative shadow-md"
                        style={{ height: `${height}%`, minHeight: '16px' }}
                      >
                        {/* 悬浮提示 */}
                        <div className="absolute -top-16 left-1/2 transform -translate-x-1/2 pointer-events-none">
                          <div className="bg-gray-900 text-white text-xs px-3 py-2 rounded-lg opacity-0 group-hover:opacity-100 transition-opacity duration-200 whitespace-nowrap shadow-xl">
                            <div className="font-semibold text-center">{data.traffic}GB</div>
                            <div className="text-[10px] text-gray-300 text-center mt-0.5">{data.day}</div>
                            {/* 箭头 */}
                            <div className="absolute top-full left-1/2 transform -translate-x-1/2">
                              <div className="w-0 h-0 border-l-4 border-r-4 border-t-4 border-transparent border-t-gray-900"></div>
                            </div>
                          </div>
                        </div>
                        
                        {/* 顶部圆点装饰 */}
                        <div className="absolute -top-1 left-1/2 transform -translate-x-1/2 w-2 h-2 bg-primary-300 rounded-full opacity-0 group-hover:opacity-100 transition-opacity"></div>
                      </div>
                    </div>
                    
                    {/* 底部标签 */}
                    <div className="mt-2 flex flex-col items-center">
                      <span className="text-[11px] text-gray-500 font-medium">{data.day}</span>
                      <span className="text-[10px] text-gray-400 mt-0.5">{data.traffic}GB</span>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>

        {/* 快速操作 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            {t('dashboard.quickActions.title') || '快速操作'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <button 
              onClick={handleDownloadConfig}
              className="flex items-center justify-center px-4 py-3 border-2 border-gray-200 rounded-lg text-sm font-medium text-gray-700 hover:border-primary-500 hover:text-primary-600 hover:bg-primary-50 transition-all"
            >
              <ArrowDownTrayIcon className="h-5 w-5 mr-2" />
              {t('dashboard.quickActions.downloadConfig') || '下载配置文件'}
            </button>
            <button 
              onClick={handleResetKey}
              className="flex items-center justify-center px-4 py-3 border-2 border-gray-200 rounded-lg text-sm font-medium text-gray-700 hover:border-primary-500 hover:text-primary-600 hover:bg-primary-50 transition-all"
            >
              <KeyIcon className="h-5 w-5 mr-2" />
              {t('dashboard.quickActions.resetKey') || '重置密钥'}
            </button>
            <a
              href="/docs"
              className="flex items-center justify-center px-4 py-3 border-2 border-gray-200 rounded-lg text-sm font-medium text-gray-700 hover:border-primary-500 hover:text-primary-600 hover:bg-primary-50 transition-all"
            >
              <DocumentTextIcon className="h-5 w-5 mr-2" />
              {t('dashboard.quickActions.viewDocs') || '查看文档'}
            </a>
            <a
              href="mailto:support@example.com"
              className="flex items-center justify-center px-4 py-3 border-2 border-gray-200 rounded-lg text-sm font-medium text-gray-700 hover:border-primary-500 hover:text-primary-600 hover:bg-primary-50 transition-all"
            >
              <ChatBubbleLeftRightIcon className="h-5 w-5 mr-2" />
              {t('dashboard.quickActions.contactSupport') || '联系支持'}
            </a>
          </div>
        </div>
      </div>
    </DashboardNav>
  );
}
