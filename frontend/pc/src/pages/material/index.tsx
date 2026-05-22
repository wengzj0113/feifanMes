import React, { useEffect, useState } from 'react';
import {
  Card, Table, Button, Space, Modal, Input, Form, Select, Tag, message, Popconfirm, Spin, Empty,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import type { Material } from '@/types';
import { materialApi } from '@/services/api';
import { formatDateTime } from '@/utils/helpers';

const MaterialPage: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<Material[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [searchKeyword, setSearchKeyword] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editingMaterial, setEditingMaterial] = useState<Material | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchData();
  }, [page]);

  const fetchData = async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = { page, pageSize };
      if (searchKeyword) params.keyword = searchKeyword;
      const result = await materialApi.list(params);
      setData(result.data ?? []);
      setTotal(result.total ?? 0);
    } catch {
      message.error('获取物料列表失败');
    } finally {
      setLoading(false);
    }
  };

  const openCreate = () => {
    setEditingMaterial(null);
    form.resetFields();
    form.setFieldsValue({ status: 1, unit: '个' });
    setModalOpen(true);
  };

  const openEdit = (material: Material) => {
    setEditingMaterial(material);
    form.setFieldsValue({
      code: material.code,
      name: material.name,
      spec: material.spec,
      unit: material.unit,
      category: material.category,
      status: material.status,
    });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      if (editingMaterial) {
        await materialApi.update(editingMaterial.id, values);
        message.success('更新成功');
      } else {
        await materialApi.create(values);
        message.success('创建成功');
      }
      setModalOpen(false);
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || (editingMaterial ? '更新失败' : '创建失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await materialApi.delete(id);
      message.success('删除成功');
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '删除失败');
    }
  };

  const columns = [
    {
      title: '物料编码',
      dataIndex: 'code',
      key: 'code',
      width: 120,
    },
    {
      title: '物料名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
    },
    {
      title: '规格型号',
      dataIndex: 'spec',
      key: 'spec',
      width: 150,
    },
    {
      title: '单位',
      dataIndex: 'unit',
      key: 'unit',
      width: 70,
    },
    {
      title: '分类',
      dataIndex: 'category',
      key: 'category',
      width: 100,
      render: (cat: string) => <Tag>{cat || '-'}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (s: number) => (s === 1 ? <Tag color="success">启用</Tag> : <Tag color="default">停用</Tag>),
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 150,
      render: (d: string) => formatDateTime(d),
    },
    {
      title: '操作',
      key: 'actions',
      width: 150,
      render: (_: unknown, record: Material) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Popconfirm title="确定删除此物料？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Card
        title={`物料管理 (${total})`}
        extra={
          <Space>
            <Input.Search
              placeholder="搜索物料名称/编码"
              onSearch={(val) => { setSearchKeyword(val); setPage(1); }}
              style={{ width: 240 }}
              allowClear
            />
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
              新建物料
            </Button>
          </Space>
        }
      >
        <Table
          dataSource={data}
          columns={columns}
          rowKey="id"
          loading={loading}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t) => `共 ${t} 条`,
            onChange: setPage,
          }}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无物料数据" /> }}
        />
      </Card>

      <Modal
        title={editingMaterial ? '编辑物料' : '新建物料'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="物料编码" rules={[{ required: true, message: '请输入物料编码' }]}>
            <Input placeholder="例如: MAT-001" disabled={!!editingMaterial} />
          </Form.Item>
          <Form.Item name="name" label="物料名称" rules={[{ required: true, message: '请输入物料名称' }]}>
            <Input placeholder="例如: 铝合金板材" />
          </Form.Item>
          <Form.Item name="spec" label="规格型号">
            <Input placeholder="例如: 1000x2000x3mm" />
          </Form.Item>
          <Space size={16}>
            <Form.Item name="unit" label="单位" rules={[{ required: true }]}>
              <Select
                style={{ width: 120 }}
                options={[
                  { value: '个', label: '个' },
                  { value: '件', label: '件' },
                  { value: '套', label: '套' },
                  { value: 'kg', label: '千克' },
                  { value: 'm', label: '米' },
                  { value: '张', label: '张' },
                  { value: '批', label: '批' },
                ]}
              />
            </Form.Item>
            <Form.Item name="category" label="分类">
              <Select
                style={{ width: 160 }}
                allowClear
                options={[
                  { value: '原材料', label: '原材料' },
                  { value: '半成品', label: '半成品' },
                  { value: '成品', label: '成品' },
                  { value: '辅料', label: '辅料' },
                  { value: '包材', label: '包材' },
                ]}
              />
            </Form.Item>
          </Space>
          <Form.Item name="status" label="状态">
            <Select
              options={[
                { value: 1, label: '启用' },
                { value: 0, label: '停用' },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default MaterialPage;
