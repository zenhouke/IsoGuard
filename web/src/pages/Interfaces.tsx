import React, { useState, useEffect } from 'react';
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Space,
  message,
  Popconfirm,
  Tag,
  Card,
  Row,
  Col,
  Typography,
  Descriptions,
  InputNumber,
} from 'antd';
import {
  PlusOutlined,
  DeleteOutlined,
  EditOutlined,
  ApiOutlined,
  EyeOutlined,
  CopyOutlined,
} from '@ant-design/icons';
import type { WGInterface, CreateInterfaceRequest } from '../types/api';
import apiService from '../services/api';

const { Text, Paragraph } = Typography;

const Interfaces: React.FC = () => {
  const [interfaces, setInterfaces] = useState<WGInterface[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [configModalVisible, setConfigModalVisible] = useState(false);
  const [selectedInterface, setSelectedInterface] = useState<WGInterface | null>(null);
  const [editingInterface, setEditingInterface] = useState<WGInterface | null>(null);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchInterfaces();
  }, []);

  const fetchInterfaces = async () => {
    setLoading(true);
    try {
      const response = await apiService.listInterfaces();
      setInterfaces(response.data);
    } catch (error) {
      message.error('获取接口列表失败');
      console.error('Failed to fetch interfaces:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = () => {
    setEditingInterface(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (wgInterface: WGInterface) => {
    setEditingInterface(wgInterface);
    form.setFieldsValue({
      name: wgInterface.name,
      listen_port: wgInterface.listen_port,
      endpoint: wgInterface.endpoint,
      allowed_ips: wgInterface.allowed_ips?.join(', '),
      persistent_keepalive: wgInterface.persistent_keepalive,
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await apiService.deleteInterface(id);
      message.success('删除成功');
      fetchInterfaces();
    } catch (error) {
      message.error('删除失败');
      console.error('Failed to delete interface:', error);
    }
  };

  const handleSubmit = async (values: CreateInterfaceRequest) => {
    const formData: CreateInterfaceRequest = {
      ...values,
      allowed_ips: values.allowed_ips ? 
        values.allowed_ips.toString().split(',').map((ip: string) => ip.trim()).filter((ip: string) => ip) : 
        ['0.0.0.0/0', '::/0'],
    };

    try {
      if (editingInterface) {
        await apiService.updateInterface(editingInterface.id, formData);
        message.success('更新成功');
      } else {
        await apiService.createInterface(formData);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchInterfaces();
    } catch (error) {
      message.error(editingInterface ? '更新失败' : '创建失败');
      console.error('Failed to save interface:', error);
    }
  };

  const handleViewConfig = async (wgInterface: WGInterface) => {
    try {
      const response = await apiService.getInterfaceConfig(wgInterface.id);
      setSelectedInterface({
        ...wgInterface,
        config: response.data,
      });
      setConfigModalVisible(true);
    } catch (error) {
      message.error('获取配置失败');
      console.error('Failed to get interface config:', error);
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text).then(() => {
      message.success('已复制到剪贴板');
    }).catch(() => {
      message.error('复制失败');
    });
  };

  const getStatusTag = (status: string) => {
    return (
      <Tag color={status === 'active' ? 'green' : 'red'}>
        {status === 'active' ? '活跃' : '非活跃'}
      </Tag>
    );
  };

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '接口名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '监听端口',
      dataIndex: 'listen_port',
      key: 'listen_port',
      render: (port: number | null) => port || '未设置',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => getStatusTag(status),
    },
    {
      title: '命名空间',
      dataIndex: 'namespace_name',
      key: 'namespace_name',
      render: (name: string) => name || '未分配',
    },
    {
      title: '接收字节',
      dataIndex: 'rx_bytes',
      key: 'rx_bytes',
      render: (bytes: number) => formatBytes(bytes),
    },
    {
      title: '发送字节',
      dataIndex: 'tx_bytes',
      key: 'tx_bytes',
      render: (bytes: number) => formatBytes(bytes),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (time: string) => new Date(time).toLocaleString(),
    },
    {
      title: '操作',
      key: 'actions',
      render: (record: WGInterface) => (
        <Space>
          <Button
            icon={<EyeOutlined />}
            onClick={() => handleViewConfig(record)}
            type="link"
            size="small"
          >
            查看配置
          </Button>
          <Button
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            type="link"
            size="small"
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除此接口吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
          >
            <Button
              icon={<DeleteOutlined />}
              type="link"
              danger
              size="small"
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col span={24}>
          <Card>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <div>
                <h2 style={{ margin: 0, display: 'flex', alignItems: 'center' }}>
                  <ApiOutlined style={{ marginRight: 8 }} />
                  WireGuard接口管理
                </h2>
                <p style={{ margin: '8px 0 0 0', color: '#666' }}>
                  管理WireGuard网络接口，配置VPN连接和网络隧道
                </p>
              </div>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={handleCreate}
              >
                创建接口
              </Button>
            </div>
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={interfaces}
          rowKey="id"
          loading={loading}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
          }}
        />
      </Card>

      {/* 创建/编辑接口模态框 */}
      <Modal
        title={editingInterface ? '编辑接口' : '创建接口'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          <Form.Item
            name="name"
            label="接口名称"
            rules={[
              { required: true, message: '请输入接口名称' },
              { pattern: /^wg\d+$/, message: '接口名称格式应为 wgX (如: wg0, wg1)' },
            ]}
          >
            <Input placeholder="请输入接口名称 (如: wg0)" />
          </Form.Item>

          <Form.Item
            name="listen_port"
            label="监听端口"
            rules={[
              { type: 'number', min: 1, max: 65535, message: '端口范围应在 1-65535 之间' },
            ]}
          >
            <InputNumber
              placeholder="请输入监听端口 (留空则自动分配)"
              style={{ width: '100%' }}
              min={1}
              max={65535}
            />
          </Form.Item>

          <Form.Item
            name="endpoint"
            label="端点地址"
          >
            <Input placeholder="请输入端点地址 (如: example.com:51820)" />
          </Form.Item>

          <Form.Item
            name="allowed_ips"
            label="允许的IP地址"
            tooltip="多个IP用逗号分隔，留空则默认允许所有流量"
          >
            <Input placeholder="如: 0.0.0.0/0, ::/0" />
          </Form.Item>

          <Form.Item
            name="persistent_keepalive"
            label="保活间隔 (秒)"
            initialValue={25}
          >
            <InputNumber
              placeholder="保活间隔"
              style={{ width: '100%' }}
              min={0}
              max={300}
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => setModalVisible(false)}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                {editingInterface ? '更新' : '创建'}
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* 配置查看模态框 */}
      <Modal
        title="WireGuard配置"
        open={configModalVisible}
        onCancel={() => setConfigModalVisible(false)}
        footer={[
          <Button key="close" onClick={() => setConfigModalVisible(false)}>
            关闭
          </Button>,
        ]}
        width={800}
      >
        {selectedInterface && (
          <div>
            <Descriptions title="接口信息" bordered column={2} style={{ marginBottom: 16 }}>
              <Descriptions.Item label="接口名称">{selectedInterface.name}</Descriptions.Item>
              <Descriptions.Item label="状态">{getStatusTag(selectedInterface.status)}</Descriptions.Item>
              <Descriptions.Item label="公钥">
                <Space>
                  <Text code copyable>{selectedInterface.public_key}</Text>
                  <Button
                    icon={<CopyOutlined />}
                    size="small"
                    onClick={() => copyToClipboard(selectedInterface.public_key)}
                  />
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="监听端口">{selectedInterface.listen_port || '未设置'}</Descriptions.Item>
              <Descriptions.Item label="端点地址" span={2}>
                {selectedInterface.endpoint || '未设置'}
              </Descriptions.Item>
              <Descriptions.Item label="允许的IP" span={2}>
                {selectedInterface.allowed_ips?.join(', ') || '未设置'}
              </Descriptions.Item>
            </Descriptions>

            {selectedInterface.config ? (
              <Card title="配置文件" size="small">
                <Paragraph>
                  <pre style={{ 
                    background: '#f5f5f5', 
                    padding: 16, 
                    borderRadius: 4,
                    overflow: 'auto'
                  }}>
                    {JSON.stringify(selectedInterface.config, null, 2)}
                  </pre>
                </Paragraph>
                <Button
                  icon={<CopyOutlined />}
                  onClick={() => copyToClipboard(JSON.stringify(selectedInterface.config || {}, null, 2))}
                >
                  复制配置
                </Button>
              </Card>
            ) : null}
          </div>
        )}
      </Modal>
    </div>
  );
};

export default Interfaces; 