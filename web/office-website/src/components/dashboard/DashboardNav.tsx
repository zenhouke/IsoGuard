'use client';

import { Fragment, useState, useEffect } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/router';
import { Menu, Transition } from '@headlessui/react';
import {
  BellIcon,
  UserCircleIcon,
  ChartBarIcon,
  CreditCardIcon,
  GlobeAltIcon,
  DocumentTextIcon,
  ChatBubbleLeftRightIcon,
  Cog6ToothIcon,
  ShieldCheckIcon,
  ArrowRightOnRectangleIcon,
  ServerIcon,
} from '@heroicons/react/24/outline';
import { useI18n } from '../../lib/i18n/context';
import { mockLogout, isEnterpriseUser } from '../../lib/auth/mockAuthService';

interface DashboardNavProps {
  activeTab?: string;
  children?: React.ReactNode;
}

interface NavTab {
  id: string;
  name: string;
  icon: React.ComponentType<{ className?: string }>;
  href: string;
  badge?: string;
}

export default function DashboardNav({ activeTab = 'overview', children }: DashboardNavProps) {
  const router = useRouter();
  const { t } = useI18n();
  const [isEnterprise, setIsEnterprise] = useState(false);

  useEffect(() => {
    setIsEnterprise(isEnterpriseUser());
  }, []);

  const baseTabs: NavTab[] = [
    { id: 'overview', name: t('dashboard.nav.overview') || '概览', icon: ChartBarIcon, href: '/dashboard' },
    { id: 'billing', name: t('dashboard.nav.billing') || '计费', icon: CreditCardIcon, href: '/dashboard/billing' },
    { id: 'network', name: t('dashboard.nav.network') || '网络', icon: GlobeAltIcon, href: '/dashboard/network' },
  ];

  // 企业专属菜单项
  const enterpriseTabs: NavTab[] = isEnterprise ? [
    { id: 'peer-network', name: t('dashboard.nav.peerNetwork') || '对等网络', icon: ServerIcon, href: '/dashboard/peer-network', badge: 'Enterprise' },
  ] : [];

  const commonTabs: NavTab[] = [
    { id: 'profile', name: t('dashboard.nav.profile') || '个人中心', icon: UserCircleIcon, href: '/dashboard/profile' },
    { id: 'docs', name: t('dashboard.nav.docs') || '文档', icon: DocumentTextIcon, href: '/docs' },
    { id: 'support', name: t('dashboard.nav.support') || '支持', icon: ChatBubbleLeftRightIcon, href: '/support' },
  ];

  const tabs: NavTab[] = [...baseTabs, ...enterpriseTabs, ...commonTabs];

  const handleLogout = () => {
    mockLogout();
    router.push('/login');
  };

  return (
    <div className="flex h-screen bg-gray-50">
      {/* 侧边栏 */}
      <aside className="w-64 bg-white border-r border-gray-200 flex flex-col">
        {/* Logo */}
        <div className="h-16 flex items-center px-6 border-b border-gray-200">
          <Link href="/dashboard" className="flex items-center">
            <GlobeAltIcon className="h-8 w-8 text-primary-600" />
            <span className="ml-2 text-lg font-bold text-gray-900">WireGuard VPN</span>
          </Link>
        </div>

        {/* 导航菜单 */}
        <nav className="flex-1 px-3 py-4 space-y-1 overflow-y-auto">
          {tabs.map((tab) => {
            const Icon = tab.icon;
            const isActive = activeTab === tab.id;
            return (
              <Link
                key={tab.id}
                href={tab.href}
                className={`
                  flex items-center justify-between px-3 py-2.5 rounded-lg font-medium text-sm transition-colors
                  ${
                    isActive
                      ? 'bg-primary-50 text-primary-700'
                      : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900'
                  }
                `}
              >
                <div className="flex items-center space-x-3">
                  <Icon className="h-5 w-5 flex-shrink-0" />
                  <span>{tab.name}</span>
                </div>
                {tab.badge && (
                  <span className="px-2 py-0.5 text-[10px] font-semibold bg-gradient-to-r from-blue-500 to-purple-500 text-white rounded-full">
                    {tab.badge}
                  </span>
                )}
              </Link>
            );
          })}
        </nav>

        {/* 底部用户信息 */}
        <div className="border-t border-gray-200 p-3">
          <Menu as="div" className="relative">
            <Menu.Button className="w-full flex items-center space-x-3 px-3 py-2 rounded-lg hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 transition-colors">
              <UserCircleIcon className="h-8 w-8 text-gray-400 flex-shrink-0" />
              <div className="flex-1 text-left min-w-0">
                <p className="text-sm font-medium text-gray-700 truncate">张三</p>
                <p className="text-xs text-gray-500 truncate">zhang@example.com</p>
              </div>
              <svg className="h-5 w-5 text-gray-400 flex-shrink-0" viewBox="0 0 20 20" fill="currentColor">
                <path fillRule="evenodd" d="M5.293 7.293a1 1 0 011.414 0L10 10.586l3.293-3.293a1 1 0 111.414 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 010-1.414z" clipRule="evenodd" />
              </svg>
            </Menu.Button>

            <Transition
              as={Fragment}
              enter="transition ease-out duration-100"
              enterFrom="transform opacity-0 scale-95"
              enterTo="transform opacity-100 scale-100"
              leave="transition ease-in duration-75"
              leaveFrom="transform opacity-100 scale-100"
              leaveTo="transform opacity-0 scale-95"
            >
              <Menu.Items className="absolute bottom-full left-0 right-0 mb-2 bg-white divide-y divide-gray-100 rounded-lg shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
                <div className="py-1">
                  <Menu.Item>
                    {({ active }) => (
                      <Link
                        href="/dashboard/profile"
                        className={`${
                          active ? 'bg-gray-100' : ''
                        } flex items-center px-4 py-2 text-sm text-gray-700`}
                      >
                        <UserCircleIcon className="mr-3 h-5 w-5 text-gray-400" />
                        {t('dashboard.menu.profile') || '个人中心'}
                      </Link>
                    )}
                  </Menu.Item>
                  <Menu.Item>
                    {({ active }) => (
                      <Link
                        href="/dashboard/security"
                        className={`${
                          active ? 'bg-gray-100' : ''
                        } flex items-center px-4 py-2 text-sm text-gray-700`}
                      >
                        <ShieldCheckIcon className="mr-3 h-5 w-5 text-gray-400" />
                        {t('dashboard.menu.security') || '安全设置'}
                      </Link>
                    )}
                  </Menu.Item>
                  <Menu.Item>
                    {({ active }) => (
                      <Link
                        href="/dashboard/settings"
                        className={`${
                          active ? 'bg-gray-100' : ''
                        } flex items-center px-4 py-2 text-sm text-gray-700`}
                      >
                        <Cog6ToothIcon className="mr-3 h-5 w-5 text-gray-400" />
                        {t('dashboard.menu.settings') || '偏好设置'}
                      </Link>
                    )}
                  </Menu.Item>
                </div>
                <div className="py-1">
                  <Menu.Item>
                    {({ active }) => (
                      <button
                        onClick={handleLogout}
                        className={`${
                          active ? 'bg-gray-100' : ''
                        } flex items-center w-full px-4 py-2 text-sm text-red-600`}
                      >
                        <ArrowRightOnRectangleIcon className="mr-3 h-5 w-5" />
                        {t('dashboard.menu.logout') || '登出'}
                      </button>
                    )}
                  </Menu.Item>
                </div>
              </Menu.Items>
            </Transition>
          </Menu>
        </div>
      </aside>

      {/* 右侧内容区域 */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* 顶部栏 */}
        <header className="h-16 bg-white border-b border-gray-200 flex items-center justify-between px-6">
          <h1 className="text-xl font-semibold text-gray-900">
            {tabs.find((tab) => tab.id === activeTab)?.name || t('dashboard.title')}
          </h1>
          
          {/* 通知图标 */}
          <div className="flex items-center space-x-4">
            <button className="relative p-2 text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-primary-500 rounded-lg transition-colors">
              <BellIcon className="h-6 w-6" />
              <span className="absolute top-1 right-1 block h-2 w-2 rounded-full bg-red-500 ring-2 ring-white"></span>
            </button>
          </div>
        </header>

        {/* 主内容区域 - 可滚动 */}
        <main className="flex-1 overflow-y-auto">
          {children}
        </main>
      </div>
    </div>
  );
}

