'use client';

import { useState, useEffect } from 'react';
import {
  GlobeAltIcon,
  PlusIcon,
  TrashIcon,
  ArrowDownTrayIcon,
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
  KeyIcon,
  ArrowPathIcon,
} from '@heroicons/react/24/outline';
import DashboardNav from './DashboardNav';
import { useI18n } from '../../lib/i18n/context';
import {
  getPeerNetworkData,
  addPeerSite,
  deletePeerSite,
  testPeerConnection,
  downloadSiteConfig,
  generateKeyPair,
  type PeerNetworkData,
  type PeerSite,
  type AddPeerSiteRequest,
} from '../../lib/api/mockPeerNetworkApi';

export default function PeerNetworkPage() {
  const { t } = useI18n();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<PeerNetworkData | null>(null);
  const [showAddModal, setShowAddModal] = useState(false);
  const [testingConnection, setTestingConnection] = useState<string | null>(null);

  // 新站点表单
  const [newSite, setNewSite] = useState<AddPeerSiteRequest>({
    name: '',
    description: '',
    publicIP: '',
    publicKey: '',
    allowedIPs: [],
    persistentKeepalive: 25,
  });
  const [allowedIPInput, setAllowedIPInput] = useState('');

  // 加载数据
  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await getPeerNetworkData();

      if (response.success && response.data) {
        setData(response.data);
      } else {
        setError(response.error || '获取数据失败');
      }
    } catch (err) {
      setError('网络错误，请稍后重试');
    } finally {
      setLoading(false);
    }
  };

  const handleAddSite = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!newSite.name || !newSite.publicIP || !newSite.publicKey || newSite.allowedIPs.length === 0) {
      alert('请填写所有必填字段');
      return;
    }

    try {
      const response = await addPeerSite(newSite);
      if (response.success) {
        alert('站点添加成功！');
        setShowAddModal(false);
        setNewSite({
          name: '',
          description: '',
          publicIP: '',
          publicKey: '',
          allowedIPs: [],
          persistentKeepalive: 25,
        });
        setAllowedIPInput('');
        fetchData();
      } else {
        alert(response.error || '添加失败');
      }
    } catch (err) {
      alert('添加失败，请稍后重试');
    }
  };

  const handleDeleteSite = async (siteId: string, siteName: string) => {
    if (!confirm(`确定要删除站点 "${siteName}" 吗？`)) {
      return;
    }

    try {
      const response = await deletePeerSite(siteId);
      if (response.success) {
        alert('站点已删除');
        fetchData();
      } else {
        alert(response.error || '删除失败');
      }
    } catch (err) {
      alert('删除失败，请稍后重试');
    }
  };

  const handleTestConnection = async (siteId: string) => {
    setTestingConnection(siteId);
    try {
      const response = await testPeerConnection(siteId);
      if (response.success) {
        alert(`连接成功！延迟: ${response.latency}ms`);
        fetchData();
      } else {
        alert(response.error || '连接测试失败');
      }
    } catch (err) {
      alert('连接测试失败');
    } finally {
      setTestingConnection(null);
    }
  };

  const handleDownloadConfig = async (siteId: string) => {
    try {
      const response = await downloadSiteConfig(siteId);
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

  const handleGenerateKeyPair = async () => {
    try {
      const response = await generateKeyPair();
      if (response.success && response.publicKey) {
        setNewSite({ ...newSite, publicKey: response.publicKey });
        alert(`密钥对已生成！\n\n私钥: ${response.privateKey}\n\n请妥善保管私钥！`);
      }
    } catch (err) {
      alert('生成密钥失败');
    }
  };

  const handleAddAllowedIP = () => {
    if (allowedIPInput && /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\/\d{1,2}$/.test(allowedIPInput)) {
      setNewSite({ ...newSite, allowedIPs: [...newSite.allowedIPs, allowedIPInput] });
      setAllowedIPInput('');
    } else {
      alert('请输入有效的 CIDR 格式 (例如: 10.2.0.0/16)');
    }
  };

  const handleRemoveAllowedIP = (index: number) => {
    const updated = [...newSite.allowedIPs];
    updated.splice(index, 1);
    setNewSite({ ...newSite, allowedIPs: updated });
  };

  // 加载状态
  if (loading) {
    return (
      <DashboardNav activeTab="peer-network">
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
  if (error || !data) {
    return (
      <DashboardNav activeTab="peer-network">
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

  const { config, stats } = data;

  return (
    <DashboardNav activeTab="peer-network">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* 页面标题和说明 */}
        <div className="mb-8">
          <h1 className="text-2xl font-bold text-gray-900 mb-2">
            {t('peerNetwork.title') || '对等网络配置'}
          </h1>
          <p className="text-gray-600">
            {t('peerNetwork.subtitle') || '配置其他站点的公网IP地址，建立站点到站点的安全连接'}
          </p>
        </div>

        {/* 统计信息 */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
                  <GlobeAltIcon className="h-6 w-6 text-blue-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('peerNetwork.stats.totalSites') || '总站点数'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.totalSites}</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
                  <CheckCircleIcon className="h-6 w-6 text-green-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('peerNetwork.stats.connected') || '已连接'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.connectedSites}</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
                  <ArrowPathIcon className="h-6 w-6 text-purple-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('peerNetwork.stats.totalTraffic') || '总流量'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.totalTraffic.toFixed(1)}GB</p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-12 h-12 bg-yellow-100 rounded-lg flex items-center justify-center">
                  <ClockIcon className="h-6 w-6 text-yellow-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm text-gray-500">{t('peerNetwork.stats.avgLatency') || '平均延迟'}</p>
                <p className="text-2xl font-bold text-gray-900">{stats.averageLatency}ms</p>
              </div>
            </div>
          </div>
        </div>

        {/* 本地站点信息 */}
        <div className="bg-gradient-to-r from-blue-50 to-indigo-50 border border-blue-200 rounded-xl p-6 mb-8">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            {t('peerNetwork.localSite.title') || '本地站点信息'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <p className="text-sm text-gray-600 mb-1">{t('peerNetwork.localSite.publicIP') || '公网IP'}</p>
              <p className="font-mono text-gray-900 font-medium">{config.localSiteIP}</p>
            </div>
            <div>
              <p className="text-sm text-gray-600 mb-1">{t('peerNetwork.localSite.publicKey') || '公钥'}</p>
              <p className="font-mono text-gray-900 font-medium text-sm truncate">{config.localPublicKey}</p>
            </div>
            <div>
              <p className="text-sm text-gray-600 mb-1">{t('peerNetwork.localSite.listenPort') || '监听端口'}</p>
              <p className="font-mono text-gray-900 font-medium">{config.localListenPort}</p>
            </div>
          </div>
        </div>

        {/* 对等站点列表 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-8">
          <div className="flex items-center justify-between mb-6">
            <h2 className="text-lg font-semibold text-gray-900">
              {t('peerNetwork.sites.title') || '对等站点列表'}
            </h2>
            <button
              onClick={() => setShowAddModal(true)}
              className="inline-flex items-center px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors"
            >
              <PlusIcon className="h-5 w-5 mr-2" />
              {t('peerNetwork.sites.add') || '添加站点'}
            </button>
          </div>

          {config.sites.length === 0 ? (
            <div className="text-center py-12">
              <GlobeAltIcon className="mx-auto h-12 w-12 text-gray-400" />
              <p className="mt-4 text-gray-500">{t('peerNetwork.sites.empty') || '暂无对等站点'}</p>
            </div>
          ) : (
            <div className="space-y-4">
              {config.sites.map((site) => (
                <div
                  key={site.id}
                  className="border border-gray-200 rounded-lg p-4 hover:border-primary-300 transition-colors"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center space-x-3 mb-2">
                        <h3 className="text-lg font-semibold text-gray-900">{site.name}</h3>
                        {site.status === 'connected' && (
                          <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                            <CheckCircleIcon className="h-3 w-3 mr-1" />
                            {t('peerNetwork.sites.connected') || '已连接'}
                          </span>
                        )}
                        {site.status === 'disconnected' && (
                          <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800">
                            <XCircleIcon className="h-3 w-3 mr-1" />
                            {t('peerNetwork.sites.disconnected') || '未连接'}
                          </span>
                        )}
                      </div>
                      <p className="text-sm text-gray-600 mb-3">{site.description}</p>
                      
                      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
                        <div>
                          <p className="text-gray-500">{t('peerNetwork.sites.publicIP') || '公网IP'}</p>
                          <p className="font-mono font-medium text-gray-900">{site.publicIP}</p>
                        </div>
                        <div>
                          <p className="text-gray-500">{t('peerNetwork.sites.allowedIPs') || '允许IP段'}</p>
                          <p className="font-mono font-medium text-gray-900">{site.allowedIPs.join(', ')}</p>
                        </div>
                        <div>
                          <p className="text-gray-500">{t('peerNetwork.sites.traffic') || '流量'}</p>
                          <p className="font-medium text-gray-900">
                            ↓ {site.transferRx.toFixed(1)}GB / ↑ {site.transferTx.toFixed(1)}GB
                          </p>
                        </div>
                        <div>
                          <p className="text-gray-500">{t('peerNetwork.sites.latency') || '延迟'}</p>
                          <p className="font-medium text-gray-900">
                            {site.latency ? `${site.latency}ms` : '-'}
                          </p>
                        </div>
                      </div>
                      
                      {site.lastHandshake && (
                        <p className="text-xs text-gray-500 mt-2">
                          {t('peerNetwork.sites.lastHandshake') || '最后握手'}: {site.lastHandshake}
                        </p>
                      )}
                    </div>

                    <div className="ml-4 flex flex-col space-y-2">
                      <button
                        onClick={() => handleTestConnection(site.id)}
                        disabled={testingConnection === site.id}
                        className="px-3 py-1.5 text-sm border border-blue-300 text-blue-600 rounded-lg hover:bg-blue-50 transition-colors disabled:opacity-50"
                      >
                        {testingConnection === site.id ? '测试中...' : (t('peerNetwork.sites.test') || '测试连接')}
                      </button>
                      <button
                        onClick={() => handleDownloadConfig(site.id)}
                        className="px-3 py-1.5 text-sm border border-gray-300 text-gray-600 rounded-lg hover:bg-gray-50 transition-colors"
                      >
                        <ArrowDownTrayIcon className="h-4 w-4 inline mr-1" />
                        {t('peerNetwork.sites.download') || '下载配置'}
                      </button>
                      <button
                        onClick={() => handleDeleteSite(site.id, site.name)}
                        className="px-3 py-1.5 text-sm border border-red-300 text-red-600 rounded-lg hover:bg-red-50 transition-colors"
                      >
                        <TrashIcon className="h-4 w-4 inline mr-1" />
                        {t('peerNetwork.sites.delete') || '删除'}
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* 添加站点模态框 */}
        {showAddModal && (
          <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
            <div className="bg-white rounded-xl max-w-2xl w-full max-h-[90vh] overflow-y-auto">
              <div className="p-6 border-b border-gray-200">
                <h3 className="text-xl font-semibold text-gray-900">
                  {t('peerNetwork.addModal.title') || '添加对等站点'}
                </h3>
              </div>

              <form onSubmit={handleAddSite} className="p-6 space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.name') || '站点名称'} *
                  </label>
                  <input
                    type="text"
                    value={newSite.name}
                    onChange={(e) => setNewSite({ ...newSite, name: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
                    placeholder="例如: 北京分公司"
                    required
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.description') || '描述'}
                  </label>
                  <input
                    type="text"
                    value={newSite.description}
                    onChange={(e) => setNewSite({ ...newSite, description: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
                    placeholder="例如: 北京研发中心"
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.publicIP') || '公网IP地址'} *
                  </label>
                  <input
                    type="text"
                    value={newSite.publicIP}
                    onChange={(e) => setNewSite({ ...newSite, publicIP: e.target.value })}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 font-mono"
                    placeholder="例如: 203.0.113.101"
                    required
                  />
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.publicKey') || '对方公钥'} *
                  </label>
                  <div className="flex space-x-2">
                    <input
                      type="text"
                      value={newSite.publicKey}
                      onChange={(e) => setNewSite({ ...newSite, publicKey: e.target.value })}
                      className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 font-mono text-sm"
                      placeholder="Base64 编码的公钥"
                      required
                    />
                    <button
                      type="button"
                      onClick={handleGenerateKeyPair}
                      className="px-4 py-2 border border-primary-300 text-primary-600 rounded-lg hover:bg-primary-50 transition-colors whitespace-nowrap"
                    >
                      <KeyIcon className="h-5 w-5 inline mr-1" />
                      生成密钥
                    </button>
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.allowedIPs') || '允许的IP段 (CIDR)'} *
                  </label>
                  <div className="flex space-x-2 mb-2">
                    <input
                      type="text"
                      value={allowedIPInput}
                      onChange={(e) => setAllowedIPInput(e.target.value)}
                      className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 font-mono"
                      placeholder="例如: 10.2.0.0/16"
                    />
                    <button
                      type="button"
                      onClick={handleAddAllowedIP}
                      className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700"
                    >
                      <PlusIcon className="h-5 w-5" />
                    </button>
                  </div>
                  {newSite.allowedIPs.length > 0 && (
                    <div className="flex flex-wrap gap-2">
                      {newSite.allowedIPs.map((ip, index) => (
                        <span
                          key={index}
                          className="inline-flex items-center px-3 py-1 bg-gray-100 text-gray-700 rounded-full text-sm font-mono"
                        >
                          {ip}
                          <button
                            type="button"
                            onClick={() => handleRemoveAllowedIP(index)}
                            className="ml-2 text-gray-500 hover:text-red-600"
                          >
                            ×
                          </button>
                        </span>
                      ))}
                    </div>
                  )}
                </div>

                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    {t('peerNetwork.addModal.keepalive') || '持久保活 (秒)'}
                  </label>
                  <input
                    type="number"
                    value={newSite.persistentKeepalive}
                    onChange={(e) =>
                      setNewSite({ ...newSite, persistentKeepalive: parseInt(e.target.value) || 25 })
                    }
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
                    min="0"
                    max="60"
                  />
                  <p className="text-xs text-gray-500 mt-1">推荐值: 25秒（0表示禁用）</p>
                </div>

                <div className="flex items-center justify-end space-x-3 pt-4 border-t border-gray-200">
                  <button
                    type="button"
                    onClick={() => {
                      setShowAddModal(false);
                      setNewSite({
                        name: '',
                        description: '',
                        publicIP: '',
                        publicKey: '',
                        allowedIPs: [],
                        persistentKeepalive: 25,
                      });
                      setAllowedIPInput('');
                    }}
                    className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 transition-colors"
                  >
                    {t('peerNetwork.addModal.cancel') || '取消'}
                  </button>
                  <button
                    type="submit"
                    className="px-4 py-2 bg-primary-600 text-white rounded-lg hover:bg-primary-700 transition-colors"
                  >
                    {t('peerNetwork.addModal.submit') || '添加站点'}
                  </button>
                </div>
              </form>
            </div>
          </div>
        )}
      </div>
    </DashboardNav>
  );
}

