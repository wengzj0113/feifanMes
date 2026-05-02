import React, { useEffect, useState } from 'react';
import {
  Card, Table, Button, Space, Modal, Input, Form, Select, Tag, message, Popconfirm, Spin, Empty, Row, Col,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, UnorderedListOutlined } from '@ant-design/icons';
import type { Dictionary, DictionaryItem } from '@/types';
import { dictApi } from '@/services/api';
import { formatDateTime } from '@/utils/helpers';
import { useAuthStore } from '@/stores/authStore';

const DictPage: React.FC = () => {
  const { user } = useAuthStore();
  const tenantId = user?.tenantId ?? 1;

  // Dictionary state
  const [dicts, setDicts] = useState<Dictionary[]>([]);
  const [dictsLoading, setDictsLoading] = useState(true);
  const [selectedDict, setSelectedDict] = useState<Dictionary | null>(null);

  // Item state
  const [items, setItems] = useState<DictionaryItem[]>([]);
  const [itemsLoading, setItemsLoading] = useState(false);

  // Dict modal
  const [dictModalOpen, setDictModalOpen] = useState(false);
  const [editingDict, setEditingDict] = useState<Dictionary | null>(null);
  const [dictSubmitting, setDictSubmitting] = useState(false);
  const [dictForm] = Form.useForm();

  // Item modal
  const [itemModalOpen, setItemModalOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<DictionaryItem | null>(null);
  const [itemSubmitting, setItemSubmitting] = useState(false);
  const [itemForm] = Form.useForm();

  useEffect(() => {
    fetchDicts();
  }, []);

  useEffect(() => {
    if (selectedDict) {
      fetchItems(selectedDict.dict_code);
    } else {
      setItems([]);
    }
  }, [selectedDict]);

  // ---- Dictionary CRUD ----

  const fetchDicts = async () => {
    setDictsLoading(true);
    try {
      const result = await dictApi.listDicts({ tenant_id: tenantId });
      const list = (result as any)?.data ?? [];
      setDicts(list);
      if (list.length > 0 && !selectedDict) {
        setSelectedDict(list[0]);
      }
    } catch {
      message.error('获取字典列表失败');
    } finally {
      setDictsLoading(false);
    }
  };

  const openCreateDict = () => {
    setEditingDict(null);
    dictForm.resetFields();
    dictForm.setFieldsValue({ status: 1 });
    setDictModalOpen(true);
  };

  const openEditDict = (dict: Dictionary) => {
    setEditingDict(dict);
    dictForm.setFieldsValue({
      dict_code: dict.dict_code,
      dict_name: dict.dict_name,
      description: dict.description,
      status: dict.status,
    });
    setDictModalOpen(true);
  };

  const handleDictSubmit = async () => {
    const values = await dictForm.validateFields();
    setDictSubmitting(true);
    try {
      if (editingDict) {
        await dictApi.updateDict(editingDict.id, values);
        message.success('字典更新成功');
      } else {
        await dictApi.createDict({ ...values, tenant_id: tenantId });
        message.success('字典创建成功');
      }
      setDictModalOpen(false);
      fetchDicts();
    } catch {
      message.error(editingDict ? '字典更新失败' : '字典创建失败');
    } finally {
      setDictSubmitting(false);
    }
  };

  const handleDeleteDict = async (dict: Dictionary) => {
    try {
      await dictApi.deleteDict(tenantId, dict.dict_code);
      message.success('字典删除成功');
      if (selectedDict?.dict_code === dict.dict_code) {
        setSelectedDict(null);
      }
      fetchDicts();
    } catch {
      message.error('字典删除失败');
    }
  };

  // ---- Item CRUD ----

  const fetchItems = async (dictCode: string) => {
    setItemsLoading(true);
    try {
      const result = await dictApi.listItems({ tenant_id: tenantId, dict_code: dictCode });
      const list = (result as any)?.data ?? [];
      setItems(list);
    } catch {
      message.error('获取字典条目失败');
    } finally {
      setItemsLoading(false);
    }
  };

  const openCreateItem = () => {
    setEditingItem(null);
    itemForm.resetFields();
    itemForm.setFieldsValue({ status: 1, sort_order: 0 });
    setItemModalOpen(true);
  };

  const openEditItem = (item: DictionaryItem) => {
    setEditingItem(item);
    itemForm.setFieldsValue({
      item_code: item.item_code,
      item_name: item.item_name,
      item_value: item.item_value,
      sort_order: item.sort_order,
      parent_code: item.parent_code,
      status: item.status,
    });
    setItemModalOpen(true);
  };

  const handleItemSubmit = async () => {
    const values = await itemForm.validateFields();
    setItemSubmitting(true);
    try {
      if (editingItem) {
        await dictApi.updateItem(editingItem.id, values);
        message.success('条目更新成功');
      } else {
        await dictApi.createItem({ ...values, tenant_id: tenantId, dict_code: selectedDict!.dict_code });
        message.success('条目创建成功');
      }
      setItemModalOpen(false);
      fetchItems(selectedDict!.dict_code);
    } catch {
      message.error(editingItem ? '条目更新失败' : '条目创建失败');
    } finally {
      setItemSubmitting(false);
    }
  };

  const handleDeleteItem = async (id: number) => {
    try {
      await dictApi.deleteItem(id);
      message.success('条目删除成功');
      fetchItems(selectedDict!.dict_code);
    } catch {
      message.error('条目删除失败');
    }
  };

  // ---- Column definitions ----

  const dictColumns = [
    {
      title: '字典编码',
      dataIndex: 'dict_code',
      key: 'dict_code',
      width: 120,
    },
    {
      title: '字典名称',
      dataIndex: 'dict_name',
      key: 'dict_name',
      width: 150,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 70,
      render: (s: number) => (s === 1 ? <Tag color="success">启用</Tag> : <Tag color="default">停用</Tag>),
    },
    {
      title: '操作',
      key: 'actions',
      width: 120,
      render: (_: unknown, record: Dictionary) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEditDict(record)} />
          <Popconfirm title="删除字典会同时删除所有条目，确定？" onConfirm={() => handleDeleteDict(record)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const itemColumns = [
    {
      title: '编码',
      dataIndex: 'item_code',
      key: 'item_code',
      width: 100,
    },
    {
      title: '名称',
      dataIndex: 'item_name',
      key: 'item_name',
      width: 150,
    },
    {
      title: '值',
      dataIndex: 'item_value',
      key: 'item_value',
      width: 100,
      render: (v: string) => v || '-',
    },
    {
      title: '排序',
      dataIndex: 'sort_order',
      key: 'sort_order',
      width: 60,
    },
    {
      title: '父级',
      dataIndex: 'parent_code',
      key: 'parent_code',
      width: 80,
      render: (v: string) => v || '-',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 70,
      render: (s: number) => (s === 1 ? <Tag color="success">启用</Tag> : <Tag color="default">停用</Tag>),
    },
    {
      title: '操作',
      key: 'actions',
      width: 100,
      render: (_: unknown, record: DictionaryItem) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEditItem(record)} />
          <Popconfirm title="确定删除此条目？" onConfirm={() => handleDeleteItem(record.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Row gutter={16}>
        {/* Left: Dictionary List */}
        <Col span={8}>
          <Card
            title={<><UnorderedListOutlined /> 字典列表</>}
            extra={
              <Button type="primary" size="small" icon={<PlusOutlined />} onClick={openCreateDict}>
                新建
              </Button>
            }
          >
            <Table
              dataSource={dicts}
              columns={dictColumns}
              rowKey="id"
              loading={dictsLoading}
              size="small"
              pagination={false}
              scroll={{ y: 500 }}
              locale={{ emptyText: dictsLoading ? <Spin /> : <Empty description="暂无字典" /> }}
              onRow={(record) => ({
                onClick: () => setSelectedDict(record),
                style: {
                  cursor: 'pointer',
                  background: selectedDict?.dict_code === record.dict_code ? '#e6f4ff' : undefined,
                },
              })}
            />
          </Card>
        </Col>

        {/* Right: Dictionary Items */}
        <Col span={16}>
          <Card
            title={
              <span>
                <UnorderedListOutlined /> 字典条目
                {selectedDict && <span style={{ color: '#1677ff', marginLeft: 8 }}>/ {selectedDict.dict_name} ({selectedDict.dict_code})</span>}
              </span>
            }
            extra={
              selectedDict ? (
                <Button type="primary" size="small" icon={<PlusOutlined />} onClick={openCreateItem}>
                  新建条目
                </Button>
              ) : null
            }
          >
            <Table
              dataSource={items}
              columns={itemColumns}
              rowKey="id"
              loading={itemsLoading}
              size="small"
              pagination={false}
              scroll={{ y: 500 }}
              locale={{ emptyText: itemsLoading ? <Spin /> : <Empty description={selectedDict ? '暂无条目，点击"新建条目"添加' : '请先在左侧选择一个字典'} />}}
            />
          </Card>
        </Col>
      </Row>

      {/* Dictionary Modal */}
      <Modal
        title={editingDict ? '编辑字典' : '新建字典'}
        open={dictModalOpen}
        onOk={handleDictSubmit}
        onCancel={() => setDictModalOpen(false)}
        confirmLoading={dictSubmitting}
      >
        <Form form={dictForm} layout="vertical">
          <Form.Item name="dict_code" label="字典编码" rules={[{ required: true, message: '请输入字典编码' }]}>
            <Input placeholder="例如: ORDER_TYPE" disabled={!!editingDict} />
          </Form.Item>
          <Form.Item name="dict_name" label="字典名称" rules={[{ required: true, message: '请输入字典名称' }]}>
            <Input placeholder="例如: 工单类型" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} placeholder="可选" />
          </Form.Item>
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

      {/* Item Modal */}
      <Modal
        title={editingItem ? '编辑条目' : '新建条目'}
        open={itemModalOpen}
        onOk={handleItemSubmit}
        onCancel={() => setItemModalOpen(false)}
        confirmLoading={itemSubmitting}
      >
        <Form form={itemForm} layout="vertical">
          <Form.Item name="item_code" label="条目编码" rules={[{ required: true, message: '请输入条目编码' }]}>
            <Input placeholder="例如: DRAFT" disabled={!!editingItem} />
          </Form.Item>
          <Form.Item name="item_name" label="条目名称" rules={[{ required: true, message: '请输入条目名称' }]}>
            <Input placeholder="例如: 草稿" />
          </Form.Item>
          <Form.Item name="item_value" label="条目值">
            <Input placeholder="可选" />
          </Form.Item>
          <Space size={16}>
            <Form.Item name="sort_order" label="排序号">
              <Input type="number" style={{ width: 100 }} />
            </Form.Item>
            <Form.Item name="parent_code" label="父级编码">
              <Input placeholder="可选" style={{ width: 160 }} />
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

export default DictPage;
