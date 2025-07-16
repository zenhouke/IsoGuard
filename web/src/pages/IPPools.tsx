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
  Select,
} from 'antd';
import {
  PlusOutlined,
  DeleteOutlined,
  EditOutlined,
  GlobalOutlined,
} from '@ant-design/icons';
import type { IPPool, CreateIPPoolRequest } from '../types/api';
import apiService from '../services/api';

const { Option } = Select;
const { TextArea } = Input;

const IPPools: React.FC = () => {
  const [ipPools, setIPPools] = useState<IPPool[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingPool, setEditingPool] = useState<IPPool | null>(null);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchIPPools();
  }, []);

  const fetchIPPools = async () => {
    setLoading(true);
    try {
      const response = await apiService.listIPPools();
      setIPPools(response.data);
    } catch (error) {
      message.error('获取IP地址池列表失败');
      console.error('Failed to fetch IP pools:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreate = () => {
    setEditingPool(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (pool: IPPool) => {
    setEditingPool(pool);
    form.setFieldsValue({
      name: pool.name,
      cidr: pool.cidr,
      gateway: pool.gateway,
      dns_servers: pool.dns_servers?.join(', '),
      namespace_type: pool.namespace_type,
      description: pool.description,
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await apiService.deleteIPPool(id);
      message.success('删除成功');
      fetchIPPools();
    } catch (error) {
      message.error('删除失败');
      console.error('Failed to delete IP pool:', error);
    }
  };

  const handleSubmit = async (values: CreateIPPoolRequest & { dns_servers?: string }) => {
    const formData = {
      ...values,
      dns_servers: values.dns_servers ? 
        values.dns_servers.split(',').map(dns => dns.trim()).filter(dns => dns) : 
        undefined,
    };

    try {
      if (editingPool) {
        await apiService.updateIPPool(editingPool.id, formData);
        message.success('更新成功');
      } else {
        await apiService.createIPPool(formData);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchIPPools();
    } catch (error) {
      message.error(editingPool ? '更新失败' : '创建失败');
      console.error('Failed to save IP pool:', error);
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
      title: 'CIDR',
      dataIndex: 'cidr',
      key: 'cidr',
    },
    {
      title: '网关',
      dataIndex: 'gateway',
      key: 'gateway',
      render: (gateway: string) => gateway || '未设置',
    },
    {
      title: 'DNS服务器',
      dataIndex: 'dns_servers',
      key: 'dns_servers',
      render: (servers: string[]) => servers?.join(', ') || '未设置',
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
      render: (record: IPPool) => (
        <Space>
          <Button
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            type="link"
            size="small"
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除此IP地址池吗？"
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
                  <GlobalOutlined style={{ marginRight: 8 }} />
                  IP地址池管理
                </h2>
                <p style={{ margin: '8px 0 0 0', color: '#666' }}>
                  管理网络IP地址池，为不同类型的命名空间分配IP段
                </p>
              </div>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={handleCreate}
              >
                创建IP地址池
              </Button>
            </div>
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={ipPools}
          rowKey="id"
          loading={loading}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
          }}
        />
      </Card>

      {/* 创建/编辑IP地址池模态框 */}
      <Modal
        title={editingPool ? '编辑IP地址池' : '创建IP地址池'}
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
            label="池名称"
            rules={[
              { required: true, message: '请输入池名称' },
              { pattern: /^[a-zA-Z0-9-_]+$/, message: '只能包含字母、数字、连字符和下划线' },
            ]}
          >
            <Input placeholder="请输入池名称" />
          </Form.Item>

          <Form.Item
            name="cidr"
            label="CIDR地址段"
            rules={[
              { required: true, message: '请输入CIDR地址段' },
              { pattern: /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/, message: 'CIDR格式不正确，如: 192.168.1.0/24' },
            ]}
          >
            <Input placeholder="如: 192.168.1.0/24" />
          </Form.Item>

          <Form.Item
            name="gateway"
            label="网关地址"
            rules={[
              { pattern: /^(\d{1,3}\.){3}\d{1,3}$/, message: 'IP地址格式不正确' },
            ]}
          >
            <Input placeholder="如: 192.168.1.1" />
          </Form.Item>

          <Form.Item
            name="dns_servers"
            label="DNS服务器"
            tooltip="多个DNS服务器用逗号分隔"
          >
            <Input placeholder="如: 8.8.8.8, 8.8.4.4" />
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

          <Form.Item
            name="description"
            label="描述"
          >
            <TextArea
              rows={3}
              placeholder="请输入描述信息"
              maxLength={500}
              showCount
            />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => setModalVisible(false)}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                {editingPool ? '更新' : '创建'}
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default IPPools; 