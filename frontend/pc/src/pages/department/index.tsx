import React, { useEffect, useState, useCallback } from 'react';
import {
  Card, Tree, Button, Space, Modal, Input, Form, message, Popconfirm, Spin, Empty, Typography,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ApartmentOutlined } from '@ant-design/icons';
import type { Department } from '@/types';
import { departmentApi } from '@/services/api';

const { Text } = Typography;

const DepartmentPage: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [treeData, setTreeData] = useState<Department[]>([]);
  const [selectedDept, setSelectedDept] = useState<Department | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingDept, setEditingDept] = useState<Department | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  const fetchTree = useCallback(async () => {
    setLoading(true);
    try {
      const list = await departmentApi.tree();
      setTreeData(list);
    } catch {
      message.error('获取部门树失败');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchTree();
  }, [fetchTree]);

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
const convertToAntdTree = (depts: Department[]): any[] => {
    return depts.map((d) => ({
      key: d.id,
      title: (
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: '2px 0',
            cursor: 'pointer',
          }}
          onClick={() => setSelectedDept(d)}
        >
          <span>
            <ApartmentOutlined style={{ marginRight: 8, color: '#1677ff' }} />
            {d.name}
            <Text type="secondary" style={{ marginLeft: 8, fontSize: 12 }}>
              ({d.code})
            </Text>
          </span>
          <Space size={0} onClick={(e) => e.stopPropagation()}>
            <Button
              type="link"
              size="small"
              icon={<EditOutlined />}
              onClick={() => openEdit(d)}
            />
            <Popconfirm
              title="确定删除此部门？"
              description="删除部门可能影响相关工单"
              onConfirm={() => handleDelete(d.id)}
            >
              <Button type="link" size="small" danger icon={<DeleteOutlined />} />
            </Popconfirm>
          </Space>
        </div>
      ),
      children: d.children ? convertToAntdTree(d.children) : undefined,
    }));
  };

  const openCreate = (parent?: Department) => {
    setEditingDept(null);
    form.resetFields();
    if (parent) {
      form.setFieldsValue({ parentId: parent.id });
    }
    setModalOpen(true);
  };

  const openEdit = (dept: Department) => {
    setEditingDept(dept);
    form.setFieldsValue({
      name: dept.name,
      code: dept.code,
      parentId: dept.parentId,
      sortOrder: dept.sortOrder,
    });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      if (editingDept) {
        await departmentApi.update(editingDept.id, values);
        message.success('更新成功');
      } else {
        await departmentApi.create(values);
        message.success('创建成功');
      }
      setModalOpen(false);
      fetchTree();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || (editingDept ? '更新失败' : '创建失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await departmentApi.delete(id);
      message.success('删除成功');
      setSelectedDept(null);
      fetchTree();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '删除失败，该部门下可能存在子部门或关联工单');
    }
  };

  const antdTreeData = convertToAntdTree(treeData);

  return (
    <div>
      <Card
        title="部门管理"
        extra={
          <Space>
            {selectedDept && (
              <Button size="small" icon={<PlusOutlined />} onClick={() => openCreate(selectedDept)}>
                添加子部门
              </Button>
            )}
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openCreate()}>
              新建部门
            </Button>
          </Space>
        }
      >
        {loading ? (
          <div style={{ textAlign: 'center', padding: 40 }}>
            <Spin />
          </div>
        ) : antdTreeData.length === 0 ? (
          <Empty description="暂无部门数据，请先创建部门" />
        ) : (
          <Tree
            treeData={antdTreeData}
            defaultExpandAll
            showLine={{ showLeafIcon: false }}
          />
        )}
      </Card>

      <Modal
        title={editingDept ? '编辑部门' : '新建部门'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="部门名称" rules={[{ required: true, message: '请输入部门名称' }]}>
            <Input placeholder="例如: 机加工车间" />
          </Form.Item>
          <Form.Item name="code" label="部门编码" rules={[{ required: true, message: '请输入部门编码' }]}>
            <Input placeholder="例如: DEPT_MACHINING" disabled={!!editingDept} />
          </Form.Item>
          <Form.Item name="parentId" label="上级部门">
            <Input placeholder="留空为顶级部门" disabled />
          </Form.Item>
          <Form.Item name="sortOrder" label="排序号">
            <Input type="number" placeholder="数字越小越靠前" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default DepartmentPage;
