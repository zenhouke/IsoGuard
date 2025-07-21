import React from 'react';
import { Card, Row, Col, Statistic } from 'antd';
import {
  CloudServerOutlined,
  ApiOutlined,
  GlobalOutlined,
  UserOutlined,
} from '@ant-design/icons';
import '../styles/dashboard.css';
const Dashboard: React.FC = () => {
  // 模拟数据，后续可以从API获取
  const stats = {
    totalNamespaces: 12,
    totalInterfaces: 24,
    activeInterfaces: 18,
    totalUsers: 8,
  };

  return (
    <div className="dashboard-container">
      <h1 className="dashboard-title">仪表板</h1>
      
      <Row gutter={[24, 24]} className="dashboard-stats">
        <Col xs={24} sm={12} lg={6}>
          <Card className="stats-card namespace-card hover-card">
            <Statistic
              title="网络命名空间"
              value={stats.totalNamespaces}
              prefix={<CloudServerOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card className="stats-card interface-card hover-card">
            <Statistic
              title="WireGuard接口"
              value={stats.totalInterfaces}
              prefix={<ApiOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card className="stats-card active-card hover-card">
            <Statistic
              title="活跃接口"
              value={stats.activeInterfaces}
              prefix={<GlobalOutlined />}
              valueStyle={{ color: '#f59e0b' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card className="stats-card user-card hover-card">
            <Statistic
              title="系统用户"
              value={stats.totalUsers}
              prefix={<UserOutlined />}
            />
          </Card>
        </Col>
      </Row>

      <div className="chart-section">
        <Row gutter={[24, 24]}>
          <Col xs={24} lg={12}>
            <Card title="接口状态分布" className="chart-card">
              <div style={{ height: 200, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#999' }}>
                图表区域 - 接口状态分布
              </div>
            </Card>
          </Col>
          <Col xs={24} lg={12}>
            <Card title="流量统计" className="chart-card">
              <div style={{ height: 200, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#999' }}>
                图表区域 - 流量统计
              </div>
            </Card>
          </Col>
        </Row>
      </div>
    </div>
  );
};

export default Dashboard; 