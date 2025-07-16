import React, { useState, useEffect } from 'react';
import {
  Table,
  Button,
  Modal,
  Form,
  Input,
  Select,
  Space,
  message,
  Popconfirm,
  Tag,
  Card,
  Row,
  Col,
} from 'antd';
import {
  PlusOutlined,
  DeleteOutlined,
  EditOutlined,
  CloudServerOutlined,
  SettingOutlined,
} from '@ant-design/icons';
import type { NetworkNamespace, CreateNamespaceRequest } from '../types/api';
import apiService from '../services/api';

const { Option } = Select;

const Namespaces: React.FC = () => {
  const [namespaces, setNamespaces] = useState<NetworkNamespace[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingNamespace, setEditingNamespace] = useState<NetworkNamespace | null>(null);
  const [form] = Form.useForm();
  const [interfaceModalVisible, setInterfaceModalVisible] = useState(false);
  const [selectedNamespace, setSelectedNamespace] = useState<NetworkNamespace | null>(null);

  useEffect(() => {
    fetchNamespaces();
  }, []);

  const fetchNamespaces = async () => {
    setLoading(true);
    try {
      const response = await apiService.listNamespaces();
      setNamespaces(response.data.items);
    } catch (error) {
      message.error('获取命名空间列表失败');
      console.error('Failed to fetch namespaces:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = () => {
    setEditingNamespace(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (namespace: NetworkNamespace) => {
    setEditingNamespace(namespace);
    form.setFieldsValue({
      name: namespace.name,
      namespace_type: namespace.namespace_type,
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await apiService.deleteNamespace(id);
      message.success('删除成功');
      fetchNamespaces();
    } catch (error) {
      message.error('删除失败');
      console.error('Failed to delete namespace:', error);
    }
  };

  const handleSubmit = async (values: CreateNamespaceRequest) => {
    try {
      if (editingNamespace) {
        // 更新操作
        message.info('更新功能待实现');
      } else {
        // 创建操作
        await apiService.createNamespace(values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchNamespaces();
    } catch (error) {
      message.error(editingNamespace ? '更新失败' : '创建失败');
      console.error('Failed to save namespace:', error);
    }
  };

  const handleCreateInterface = (namespace: NetworkNamespace) => {
    setSelectedNamespace(namespace);
    setInterfaceModalVisible(true);
  };

  const handleCreateWireGuardInterface = async (values: { interface_name: string }) => {
    if (!selectedNamespace) return;
    
    try {
      await apiService.createWireGuardInterface(selectedNamespace.id, values.interface_name);
      message.success('WireGuard接口创建成功');
      setInterfaceModalVisible(false);
    } catch (error) {
      message.error('创建WireGuard接口失败');
      console.error('Failed to create WireGuard interface:', error);
    }
  };

  const getStatusTag = (status: string) => {
    return (
      <Tag color={status === 'active' ? 'green' : 'red'}>
        {status === 'active' ? '活跃' : '非活跃'}
      </Tag>
    );
  };

  const getTypeTag = (type: string) => {
    const colors = {
      development: 'blue',
      testing: 'orange',
      production: 'red',
      user: 'green',
    };
    const labels = {
      development: '开发',
      testing: '测试',
      production: '生产',
      user: '用户',
    };
    return (
      <Tag color={colors[type as keyof typeof colors]}>
        {labels[type as keyof typeof labels] || type}
      </Tag>
    );
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '类型',
      dataIndex: 'namespace_type',
      key: 'namespace_type',
      render: (type: string) => getTypeTag(type),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => getStatusTag(status),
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
      render: (record: NetworkNamespace) => (
        <Space>
          <Button
            icon={<SettingOutlined />}
            onClick={() => handleCreateInterface(record)}
            type="link"
            size="small"
          >
            创建接口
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
            title="确定要删除此命名空间吗？"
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
                  <CloudServerOutlined style={{ marginRight: 8 }} />
                  网络命名空间管理
                </h2>
                <p style={{ margin: '8px 0 0 0', color: '#666' }}>
                  管理网络隔离命名空间，为不同环境提供独立的网络空间
                </p>
              </div>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={handleCreate}
              >
                创建命名空间
              </Button>
            </div>
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={namespaces}
          rowKey="id"
          loading={loading}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
          }}
        />
      </Card>

      {/* 创建/编辑命名空间模态框 */}
      <Modal
        title={editingNamespace ? '编辑命名空间' : '创建命名空间'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        footer={null}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          <Form.Item
            name="name"
            label="命名空间名称"
            rules={[
              { required: true, message: '请输入命名空间名称' },
              { pattern: /^[a-zA-Z0-9-_]+$/, message: '只能包含字母、数字、连字符和下划线' },
            ]}
          >
            <Input placeholder="请输入命名空间名称" />
          </Form.Item>

          <Form.Item
            name="namespace_type"
            label="命名空间类型"
            rules={[{ required: true, message: '请选择命名空间类型' }]}
          >
            <Select placeholder="请选择命名空间类型">
              <Option value="development">开发环境</Option>
              <Option value="testing">测试环境</Option>
              <Option value="production">生产环境</Option>
              <Option value="user">用户环境</Option>
            </Select>
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => setModalVisible(false)}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                {editingNamespace ? '更新' : '创建'}
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* 创建WireGuard接口模态框 */}
      <Modal
        title="创建WireGuard接口"
        open={interfaceModalVisible}
        onCancel={() => setInterfaceModalVisible(false)}
        footer={null}
      >
        <Form
          layout="vertical"
          onFinish={handleCreateWireGuardInterface}
          initialValues={{ interface_name: 'wg0' }}
        >
          <Form.Item
            name="interface_name"
            label="接口名称"
            rules={[
              { required: true, message: '请输入接口名称' },
              { pattern: /^wg\d+$/, message: '接口名称格式应为 wgX (如: wg0, wg1)' },
            ]}
          >
            <Input placeholder="请输入接口名称 (如: wg0)" />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => setInterfaceModalVisible(false)}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                创建接口
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default Namespaces; 