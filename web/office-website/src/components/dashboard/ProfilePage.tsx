'use client';

import { useState, useEffect } from 'react';
import {
  UserCircleIcon,
  PencilIcon,
  ClipboardDocumentIcon,
  CheckCircleIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  BellIcon,
  ExclamationTriangleIcon,
  BuildingOfficeIcon,
  UsersIcon,
} from '@heroicons/react/24/outline';
import DashboardNav from './DashboardNav';
import { useI18n } from '../../lib/i18n/context';
import { getUserProfile, type ProfileData } from '../../lib/api/mockProfileApi';
import { getCurrentUser } from '../../lib/auth/mockAuthService';

export default function ProfilePage() {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [profileData, setProfileData] = useState<ProfileData | null>(null);
  const [currentUser, setCurrentUser] = useState<ReturnType<typeof getCurrentUser>>(null);

  // 获取当前登录用户信息
  useEffect(() => {
    const user = getCurrentUser();
    setCurrentUser(user);
  }, []);

  // 从 API 获取用户数据
  useEffect(() => {
    const fetchProfile = async () => {
      try {
        setLoading(true);
        setError(null);
        const response = await getUserProfile();
        
        if (response.success && response.data) {
          setProfileData(response.data);
        } else {
          setError(response.error || '获取用户信息失败');
        }
      } catch (err) {
        setError('网络错误，请稍后重试');
      } finally {
        setLoading(false);
      }
    };

    fetchProfile();
  }, []);

  const handleCopyUserId = () => {
    if (profileData?.user.userId) {
      navigator.clipboard.writeText(profileData.user.userId);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  // 加载状态
  if (loading) {
    return (
      <DashboardNav activeTab="profile">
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
  if (error || !profileData) {
    return (
      <DashboardNav activeTab="profile">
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

  const { user: userData, account: accountStatus, security: securitySettings, preferences } = profileData;

  return (
    <DashboardNav activeTab="profile">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">

        {/* 基本信息 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('profile.basicInfo.title') || '基本信息'}
          </h2>

          {/* 头像 */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {t('profile.basicInfo.avatar') || '头像'}
            </label>
            <div className="flex items-center space-x-4">
              <div className="w-20 h-20 bg-gray-200 rounded-full flex items-center justify-center">
                {userData.avatar ? (
                  <img src={userData.avatar} alt="Avatar" className="w-full h-full rounded-full object-cover" />
                ) : (
                  <UserCircleIcon className="w-16 h-16 text-gray-400" />
                )}
              </div>
              <button className="px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500">
                {t('profile.basicInfo.changeAvatar') || '更换头像'}
              </button>
            </div>
          </div>

          {/* 用户名 */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {t('profile.basicInfo.username') || '用户名'}
            </label>
            <div className="flex items-center space-x-4">
              <input
                type="text"
                value={userData.name}
                className="flex-1 px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
                readOnly
              />
              <button className="px-4 py-2 border border-primary-600 text-primary-600 rounded-lg text-sm font-medium hover:bg-primary-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500">
                {t('profile.basicInfo.edit') || '编辑'}
              </button>
            </div>
          </div>

          {/* 邮箱 */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {t('profile.basicInfo.email') || '邮箱'}
            </label>
            <div className="flex items-center space-x-4">
              <div className="flex-1 px-4 py-2 border border-gray-300 rounded-lg bg-gray-50 flex items-center justify-between">
                <span className="text-gray-900">{userData.email}</span>
                {userData.emailVerified && (
                  <span className="flex items-center text-sm text-green-600">
                    <CheckCircleIcon className="h-4 w-4 mr-1" />
                    {t('profile.basicInfo.verified') || '已验证'}
                  </span>
                )}
              </div>
            </div>
          </div>

          {/* 手机号 */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {t('profile.basicInfo.phone') || '手机号'}
            </label>
            <div className="flex items-center space-x-4">
              <div className="flex-1 px-4 py-2 border border-gray-300 rounded-lg bg-gray-50 flex items-center justify-between">
                <span className="text-gray-900">{userData.phone}</span>
                {userData.phoneVerified && (
                  <span className="flex items-center text-sm text-green-600">
                    <CheckCircleIcon className="h-4 w-4 mr-1" />
                    {t('profile.basicInfo.verified') || '已验证'}
                  </span>
                )}
              </div>
              <button className="px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50">
                {t('profile.basicInfo.modify') || '修改'}
              </button>
            </div>
          </div>

          {/* 用户ID */}
          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {t('profile.basicInfo.userId') || '用户ID'}
            </label>
            <div className="flex items-center space-x-4">
              <div className="flex-1 px-4 py-2 border border-gray-300 rounded-lg bg-gray-50 font-mono text-sm">
                {userData.userId}
              </div>
              <button
                onClick={handleCopyUserId}
                className="px-4 py-2 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 flex items-center"
              >
                {copied ? (
                  <>
                    <CheckCircleIcon className="h-4 w-4 mr-1 text-green-500" />
                    {t('profile.basicInfo.copied') || '已复制'}
                  </>
                ) : (
                  <>
                    <ClipboardDocumentIcon className="h-4 w-4 mr-1" />
                    {t('profile.basicInfo.copy') || '复制'}
                  </>
                )}
              </button>
            </div>
          </div>

          {/* 企业信息（仅企业用户显示） */}
          {currentUser?.userType === 'enterprise' && (
            <div className="mb-6 p-4 bg-gradient-to-r from-blue-50 to-indigo-50 border border-blue-200 rounded-lg">
              <div className="flex items-center mb-3">
                <BuildingOfficeIcon className="h-5 w-5 text-blue-600 mr-2" />
                <h3 className="text-sm font-semibold text-gray-900">
                  {t('profile.basicInfo.enterpriseInfo') || '企业信息'}
                </h3>
                <span className="ml-2 px-2 py-0.5 text-[10px] font-semibold bg-gradient-to-r from-blue-500 to-purple-500 text-white rounded-full">
                  Enterprise
                </span>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div>
                  <p className="text-xs text-gray-600 mb-1">{t('profile.basicInfo.userType') || '用户类型'}</p>
                  <p className="font-medium text-gray-900">{t('profile.basicInfo.enterpriseUser') || '企业用户'}</p>
                </div>
                {currentUser.companyName && (
                  <div>
                    <p className="text-xs text-gray-600 mb-1">{t('profile.basicInfo.companyName') || '公司名称'}</p>
                    <p className="font-medium text-gray-900">{currentUser.companyName}</p>
                  </div>
                )}
                {currentUser.employeeCount && (
                  <div>
                    <p className="text-xs text-gray-600 mb-1">{t('profile.basicInfo.employeeCount') || '员工数量'}</p>
                    <div className="flex items-center">
                      <UsersIcon className="h-4 w-4 text-blue-600 mr-1" />
                      <p className="font-medium text-gray-900">{currentUser.employeeCount} {t('dashboard.employees') || '名员工'}</p>
                    </div>
                  </div>
                )}
              </div>
            </div>
          )}

          {/* 注册时间和最后登录 */}
          <div className="pt-4 border-t border-gray-200 text-sm text-gray-600">
            <span>
              {t('profile.basicInfo.registeredAt') || '注册时间'}：{userData.registeredAt}
            </span>
            <span className="mx-4">|</span>
            <span>
              {t('profile.basicInfo.lastLogin') || '上次登录'}：{userData.lastLogin}
            </span>
          </div>
        </div>

        {/* 账户状态 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('profile.accountStatus.title') || '账户状态'}
          </h2>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-500">
                  {t('profile.accountStatus.planType') || '套餐类型'}
                </p>
                <p className="mt-1 text-lg font-semibold text-gray-900">{accountStatus.plan}</p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-primary-600 border border-primary-600 rounded-lg hover:bg-primary-50">
                {t('profile.accountStatus.manageSubscription') || '管理订阅'}
              </button>
            </div>

            <div>
              <p className="text-sm text-gray-500">
                {t('profile.accountStatus.accountStatus') || '账户状态'}
              </p>
              <p className="mt-1 flex items-center">
                <CheckCircleIcon className="h-5 w-5 text-green-500 mr-2" />
                <span className="text-lg font-semibold text-green-600">
                  {t('profile.accountStatus.normal') || '正常'}
                </span>
              </p>
            </div>

            <div>
              <p className="text-sm text-gray-500">
                {t('profile.accountStatus.memberLevel') || '会员等级'}
              </p>
              <p className="mt-1 text-lg font-semibold text-gray-900">
                {accountStatus.memberLevel}
                <span className="text-sm font-normal text-gray-500 ml-2">
                  ({t('profile.accountStatus.using') || '使用'} {accountStatus.memberDuration})
                </span>
              </p>
            </div>

            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-gray-500">
                  {t('profile.accountStatus.pointsBalance') || '积分余额'}
                </p>
                <p className="mt-1 text-lg font-semibold text-gray-900">
                  {accountStatus.points.toLocaleString()} {t('profile.accountStatus.points') || '分'}
                </p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50">
                {t('profile.accountStatus.pointsMall') || '积分商城'}
              </button>
            </div>
          </div>
        </div>

        {/* 安全设置 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('profile.security.title') || '安全设置'}
          </h2>

          <div className="space-y-6">
            {/* 登录密码 */}
            <div className="flex items-center justify-between py-4 border-b border-gray-100">
              <div>
                <p className="font-medium text-gray-900">
                  {t('profile.security.loginPassword') || '登录密码'}
                </p>
                <p className="mt-1 text-sm text-gray-500">
                  {t('profile.security.lastChanged') || '上次修改'}：{securitySettings.passwordLastChanged}
                </p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-primary-600 border border-primary-600 rounded-lg hover:bg-primary-50">
                {t('profile.security.changePassword') || '修改密码'}
              </button>
            </div>

            {/* 两步验证 */}
            <div className="flex items-center justify-between py-4 border-b border-gray-100">
              <div>
                <p className="font-medium text-gray-900 flex items-center">
                  {t('profile.security.twoFactor') || '两步验证 (2FA)'}
                  {securitySettings.twoFactorEnabled && (
                    <CheckCircleIcon className="h-5 w-5 text-green-500 ml-2" />
                  )}
                </p>
                <p className="mt-1 text-sm text-gray-500">
                  {t('profile.security.status') || '状态'}：
                  {securitySettings.twoFactorEnabled ? (
                    <span className="text-green-600 font-medium ml-1">
                      {t('profile.security.enabled') || '已启用'} ({securitySettings.twoFactorMethod})
                    </span>
                  ) : (
                    <span className="text-gray-600 ml-1">
                      {t('profile.security.disabled') || '未启用'}
                    </span>
                  )}
                </p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50">
                {t('profile.security.manage') || '管理'}
              </button>
            </div>

            {/* 登录设备管理 */}
            <div className="flex items-center justify-between py-4 border-b border-gray-100">
              <div>
                <p className="font-medium text-gray-900">
                  {t('profile.security.deviceManagement') || '登录设备管理'}
                </p>
                <p className="mt-1 text-sm text-gray-500">
                  {t('profile.security.activeDevices') || '当前活跃设备'}：
                  <span className="font-medium text-gray-900 ml-1">
                    {securitySettings.activeDevices} {t('profile.security.devices') || '台'}
                  </span>
                </p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50">
                {t('profile.security.viewDetails') || '查看详情'}
              </button>
            </div>

            {/* API密钥 */}
            <div className="flex items-center justify-between py-4">
              <div>
                <p className="font-medium text-gray-900">
                  {t('profile.security.apiKeys') || 'API密钥'}
                </p>
                <p className="mt-1 text-sm text-gray-500">
                  {t('profile.security.created') || '已创建'}：
                  <span className="font-medium text-gray-900 ml-1">
                    {securitySettings.apiKeys} {t('profile.security.keys') || '个'}
                  </span>
                </p>
              </div>
              <button className="px-4 py-2 text-sm font-medium text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50">
                {t('profile.security.manageKeys') || '管理密钥'}
              </button>
            </div>
          </div>
        </div>

        {/* 偏好设置 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('profile.preferences.title') || '偏好设置'}
          </h2>

          <div className="space-y-6">
            {/* 语言偏好 */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {t('profile.preferences.language') || '语言偏好'}
              </label>
              <select
                value={preferences.language}
                className="w-full md:w-1/2 px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="zh">简体中文</option>
                <option value="en">English</option>
              </select>
            </div>

            {/* 时区 */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {t('profile.preferences.timezone') || '时区'}
              </label>
              <select
                value={preferences.timezone}
                className="w-full md:w-1/2 px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="Asia/Shanghai">(UTC+8) 中国标准时间 - 北京</option>
                <option value="America/New_York">(UTC-5) 美国东部时间 - 纽约</option>
                <option value="Europe/London">(UTC+0) 格林威治时间 - 伦敦</option>
              </select>
            </div>

            {/* 通知偏好 */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-3">
                {t('profile.preferences.notifications') || '通知偏好'}
              </label>
              <div className="space-y-3">
                <label className="flex items-center">
                  <input
                    type="checkbox"
                    checked={preferences.emailNotifications}
                    className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <span className="ml-3 text-sm text-gray-700">
                    {t('profile.preferences.emailNotifications') || '邮件通知（账单、系统消息）'}
                  </span>
                </label>
                <label className="flex items-center">
                  <input
                    type="checkbox"
                    checked={preferences.smsNotifications}
                    className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <span className="ml-3 text-sm text-gray-700">
                    {t('profile.preferences.smsNotifications') || '短信通知（安全告警）'}
                  </span>
                </label>
                <label className="flex items-center">
                  <input
                    type="checkbox"
                    checked={preferences.pushNotifications}
                    className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  />
                  <span className="ml-3 text-sm text-gray-700">
                    {t('profile.preferences.pushNotifications') || '浏览器推送通知'}
                  </span>
                </label>
              </div>
            </div>

            {/* 流量告警阈值 */}
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {t('profile.preferences.trafficThreshold') || '流量告警阈值'}
              </label>
              <div className="flex items-center space-x-4">
                <select
                  value={preferences.trafficThreshold}
                  className="w-32 px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500"
                >
                  <option value={70}>70%</option>
                  <option value={80}>80%</option>
                  <option value={90}>90%</option>
                </select>
                <span className="text-sm text-gray-500">
                  {t('profile.preferences.thresholdDescription') || '当流量使用达到此比例时提醒'}
                </span>
              </div>
            </div>
          </div>
        </div>

        {/* 账户操作 */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 mb-6">
          <h2 className="text-xl font-semibold text-gray-900 mb-6 pb-4 border-b border-gray-200">
            {t('profile.accountActions.title') || '账户操作'}
          </h2>

          <div className="flex flex-wrap gap-4">
            <button className="px-6 py-2.5 border border-gray-300 rounded-lg text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500">
              {t('profile.accountActions.exportData') || '导出个人数据'}
            </button>
            <button className="px-6 py-2.5 border border-yellow-600 text-yellow-600 rounded-lg text-sm font-medium hover:bg-yellow-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-yellow-500">
              {t('profile.accountActions.pauseService') || '暂停服务'}
            </button>
            <button className="px-6 py-2.5 border border-red-600 text-red-600 rounded-lg text-sm font-medium hover:bg-red-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 flex items-center">
              <ExclamationTriangleIcon className="h-4 w-4 mr-2" />
              {t('profile.accountActions.deleteAccount') || '注销账户'}
            </button>
          </div>
        </div>

        {/* 保存按钮 */}
        <div className="flex justify-end">
          <button className="px-8 py-3 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500">
            {t('profile.saveChanges') || '保存更改'}
          </button>
        </div>
      </div>
    </DashboardNav>
  );
}

