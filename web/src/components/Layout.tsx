import React, { useState } from 'react';
import { Layout, Menu, Button, Avatar, Dropdown, Space, Typography } from 'antd';
import {
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  DashboardOutlined,
  CloudServerOutlined,
  ApiOutlined,
  SettingOutlined,
  UserOutlined,
  LogoutOutlined,
  GlobalOutlined,
  SecurityScanOutlined,
} from '@ant-design/icons';
import { useAuth } from '../hooks/useAuth';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import '../styles/layout.css';

const { Header, Sider, Content } = Layout;
const { Text } = Typography;

const AppLayout: React.FC = () => {
  const [collapsed, setCollapsed] = useState(false);
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = async () => {
    await logout();
    navigate('/login');
  };

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人资料',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  const menuItems = [
    {
      key: '/dashboard',
      icon: <DashboardOutlined />,
      label: '仪表板',
      onClick: () => navigate('/dashboard'),
    },
    {
      key: '/namespaces',
      icon: <CloudServerOutlined />,
      label: '网络命名空间',
      onClick: () => navigate('/namespaces'),
    },
    {
      key: '/interfaces',
      icon: <ApiOutlined />,
      label: 'WireGuard接口',
      onClick: () => navigate('/interfaces'),
    },
    {
      key: '/ip-pools',
      icon: <GlobalOutlined />,
      label: 'IP地址池',
      onClick: () => navigate('/ip-pools'),
    },
    {
      key: '/security',
      icon: <SecurityScanOutlined />,
      label: '安全设置',
      children: [
        {
          key: '/firewall',
          label: '防火墙规则',
          onClick: () => navigate('/firewall'),
        },
        {
          key: '/routes',
          label: '路由管理',
          onClick: () => navigate('/routes'),
        },
      ],
    },
    {
      key: '/settings',
      icon: <SettingOutlined />,
      label: '系统设置',
      onClick: () => navigate('/settings'),
    },
  ];

  return (
    <Layout className="app-layout">
      <Sider trigger={null} collapsible collapsed={collapsed} theme="dark" className="app-sider">
        <div className="app-logo" style={{ fontSize: collapsed ? 16 : 18 }}>
          {collapsed ? 'WG' : 'WireGuard'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          className="app-menu"
        />
      </Sider>
      <Layout>
        <Header className="app-header">
          <div className="app-header-left">
            <Button
              type="text"
              icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              onClick={() => setCollapsed(!collapsed)}
              className="trigger-button"
            />
          </div>
          <div className="app-header-right">
            <Text type="secondary" className="welcome-text">欢迎，</Text>
            <Dropdown menu={{ items: userMenuItems }} trigger={['click']}>
              <Space className="user-dropdown">
                <Avatar icon={<UserOutlined />} className="user-avatar" />
                <Text strong>{user?.username || '用户'}</Text>
              </Space>
            </Dropdown>
          </div>
        </Header>
        <Content className="app-content">
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default AppLayout; 