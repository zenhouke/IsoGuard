'use client';

import { useState, useEffect } from 'react';
import {
  ComputerDesktopIcon,
  DevicePhoneMobileIcon,
  DeviceTabletIcon,
  PlusIcon,
  TrashIcon,
  ArrowDownTrayIcon,
  SignalIcon,
  GlobeAltIcon,
} from '@heroicons/react/24/outline';
import DashboardNav from './DashboardNav';
import { useI18n } from '../../lib/i18n/context';
import {
  getNetworkData,
  deleteDevice,
  switchNode,
  downloadDeviceConfig,
  type NetworkData,
  type Device,
} from '../../lib/api/mockNetworkApi';

export default function NetworkPage() {
  const { t } = useI18n();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [networkData, setNetworkData] = useState<NetworkData | null>(null);
  const [switching, setSwitching] = useState(false);

  useEffect(() => {
    const fetchNetworkData = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await getNetworkData();
        
        if (response.success && response.data) {
          setNetworkData(response.data);
        } else {
          setError(response.error || '获取网络数据失败');
        }
      } catch (err) {
        setError('网络错误，请稍后重试');
      } finally {
        setLoading(false);
      }
    };

    fetchNetworkData();
  }, []);

  const handleDeleteDevice = async (deviceId: string, deviceName: string) => {
    if (!confirm(`确定要删除设备"${deviceName}"吗？`)) return;

    try {
      const response = await deleteDevice(deviceId);
      if (response.success && networkData) {
        setNetworkData({
          ...networkData,
          devices: networkData.devices.filter((dev) => dev.id !== deviceId),
        });
      } else {
        alert(response.error || '删除失败');
      }
    } catch (err) {
      alert('删除失败，请稍后重试');
    }
  };

  const handleSwitchNode = async (nodeId: string) => {
    setSwitching(true);
    try {
      const response = await switchNode(nodeId);
      if (response.success && networkData) {
        setNetworkData({
          ...networkData,
          currentNode: nodeId,
        });
        alert('节点切换成功！');
      } else {
        alert(response.error || '切换失败');
      }
    } catch (err) {
      alert('切换失败，请稍后重试');
    } finally {
      setSwitching(false);
    }
  };

  const handleDownloadConfig = async (device: Device) => {
    try {
      const response = await downloadDeviceConfig(device.id);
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

  const getDeviceIcon = (type: Device['type']) => {
    switch (type) {
      case 'desktop':
        return ComputerDesktopIcon;
      case 'mobile':
        return DevicePhoneMobileIcon;
      case 'tablet':
        return DeviceTabletIcon;
      default:
        return ComputerDesktopIcon;
    }
  };

  if (loading) {
    return (
      <DashboardNav activeTab="network">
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

  if (error || !networkData) {
    return (
      <DashboardNav activeTab="network">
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

  const { devices, nodes, connectionLogs, stats, currentNode } = networkData;

  return (
    <DashboardNav activeTab="network">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* 网络统计 */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0 bg-blue-100 rounded-lg p-3">
                <ComputerDesktopIcon className="h-6 w-6 text-blue-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('network.stats.totalDevices') || '总设备数'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.totalDevices}</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0 bg-green-100 rounded-lg p-3">
                <SignalIcon className="h-6 w-6 text-green-600" />
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('network.stats.onlineDevices') || '在线设备'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.onlineDevices}</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0 bg-purple-100 rounded-lg p-3">
                <svg className="h-6 w-6 text-purple-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" />
                </svg>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('network.stats.totalTraffic') || '总流量'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.totalTraffic}GB</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0 bg-yellow-100 rounded-lg p-3">
                <svg className="h-6 w-6 text-yellow-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('network.stats.avgLatency') || '平均延迟'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.averageLatency}ms</p>
              </div>
            </div>
          </div>
        </div>

        {/* 节点选择 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-8">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200 flex items-center">
            <GlobeAltIcon className="h-6 w-6 mr-2 text-primary-600" />
            {t('network.nodes.title') || '节点选择'}
          </h2>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {nodes.map((node) => {
              const isCurrentNode = node.id === currentNode;
              const isAvailable = node.status === 'online';
              
              return (
                <div
                  key={node.id}
                  className={`p-4 border-2 rounded-lg cursor-pointer transition-all ${
                    isCurrentNode
                      ? 'border-primary-500 bg-primary-50'
                      : isAvailable
                      ? 'border-gray-200 hover:border-primary-300'
                      : 'border-gray-200 bg-gray-50 cursor-not-allowed'
                  }`}
                  onClick={() => isAvailable && !isCurrentNode && !switching && handleSwitchNode(node.id)}
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center space-x-2">
                        <span className="text-2xl">{node.country === 'CN' ? '🇨🇳' : node.country === 'JP' ? '🇯🇵' : node.country === 'SG' ? '🇸🇬' : '🇺🇸'}</span>
                        <h3 className="font-semibold text-gray-900">{node.name}</h3>
                      </div>
                      <p className="text-sm text-gray-500 mt-1">{node.location}</p>
                      
                      <div className="mt-3 flex items-center space-x-4 text-xs">
                        <div className="flex items-center">
                          <svg className="h-3 w-3 text-gray-400 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
                          </svg>
                          <span className="text-gray-600">{node.latency}ms</span>
                        </div>
                        <div className="flex items-center">
                          <svg className="h-3 w-3 text-gray-400 mr-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
                          </svg>
                          <span className="text-gray-600">{node.load}%</span>
                        </div>
                      </div>
                    </div>
                    
                    <div className="flex flex-col items-end space-y-2">
                      {node.status === 'online' && (
                        <span className="px-2 py-1 bg-green-100 text-green-700 text-xs font-medium rounded">
                          {t('network.nodes.online') || '在线'}
                        </span>
                      )}
                      {node.status === 'maintenance' && (
                        <span className="px-2 py-1 bg-yellow-100 text-yellow-700 text-xs font-medium rounded">
                          {t('network.nodes.maintenance') || '维护中'}
                        </span>
                      )}
                      {isCurrentNode && (
                        <span className="px-2 py-1 bg-blue-100 text-blue-700 text-xs font-medium rounded">
                          {t('network.nodes.current') || '当前'}
                        </span>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </div>

        {/* 设备管理 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-8">
          <div className="flex items-center justify-between mb-6 pb-4 border-b border-gray-200">
            <h2 className="text-xl font-semibold text-gray-900 flex items-center">
              <ComputerDesktopIcon className="h-6 w-6 mr-2 text-primary-600" />
              {t('network.devices.title') || '设备管理'}
            </h2>
            <button className="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors">
              <PlusIcon className="h-5 w-5 mr-2" />
              {t('network.devices.add') || '添加设备'}
            </button>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {devices.map((device) => {
              const DeviceIcon = getDeviceIcon(device.type);
              
              return (
                <div
                  key={device.id}
                  className="p-4 border-2 border-gray-200 rounded-lg hover:border-primary-300 transition-colors"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex items-start space-x-3">
                      <div className={`p-2 rounded-lg ${device.status === 'online' ? 'bg-green-100' : 'bg-gray-100'}`}>
                        <DeviceIcon className={`h-6 w-6 ${device.status === 'online' ? 'text-green-600' : 'text-gray-400'}`} />
                      </div>
                      <div className="flex-1">
                        <h3 className="font-semibold text-gray-900">{device.name}</h3>
                        <p className="text-sm text-gray-500">{device.os}</p>
                        <div className="mt-2 space-y-1 text-xs text-gray-600">
                          <p>IP: {device.ipAddress}</p>
                          <p>{t('network.devices.lastConnected') || '最后连接'}: {device.lastConnected}</p>
                          <p>{t('network.devices.trafficUsed') || '流量使用'}: {device.trafficUsed}GB</p>
                        </div>
                        <div className="mt-2">
                          {device.status === 'online' ? (
                            <span className="px-2 py-1 bg-green-100 text-green-700 text-xs font-medium rounded">
                              {t('network.devices.online') || '在线'}
                            </span>
                          ) : (
                            <span className="px-2 py-1 bg-gray-100 text-gray-600 text-xs font-medium rounded">
                              {t('network.devices.offline') || '离线'}
                            </span>
                          )}
                        </div>
                      </div>
                    </div>
                    
                    <div className="flex flex-col space-y-2">
                      <button
                        onClick={() => handleDownloadConfig(device)}
                        className="p-2 text-primary-600 hover:bg-primary-50 rounded transition-colors"
                        title={t('network.devices.downloadConfig') || '下载配置'}
                      >
                        <ArrowDownTrayIcon className="h-5 w-5" />
                      </button>
                      <button
                        onClick={() => handleDeleteDevice(device.id, device.name)}
                        className="p-2 text-red-600 hover:bg-red-50 rounded transition-colors"
                        title={t('network.devices.delete') || '删除'}
                      >
                        <TrashIcon className="h-5 w-5" />
                      </button>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </div>

        {/* 连接日志 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('network.logs.title') || '连接日志'}
          </h2>

          <div className="overflow-x-auto">
            <table className="min-w-full divide-y divide-gray-200">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('network.logs.time') || '时间'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('network.logs.device') || '设备'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('network.logs.action') || '操作'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('network.logs.duration') || '持续时长'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {t('network.logs.traffic') || '流量'}
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    IP
                  </th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-gray-200">
                {connectionLogs.map((log) => (
                  <tr key={log.id} className="hover:bg-gray-50">
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                      {log.timestamp}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {log.device}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm">
                      {log.action === 'connected' ? (
                        <span className="px-2 py-1 bg-green-100 text-green-700 text-xs font-medium rounded">
                          {t('network.logs.connected') || '已连接'}
                        </span>
                      ) : (
                        <span className="px-2 py-1 bg-gray-100 text-gray-600 text-xs font-medium rounded">
                          {t('network.logs.disconnected') || '已断开'}
                        </span>
                      )}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                      {log.duration || '-'}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                      {log.trafficUsed ? `${log.trafficUsed}GB` : '-'}
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-sm font-mono text-gray-600">
                      {log.ipAddress}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </DashboardNav>
  );
}

