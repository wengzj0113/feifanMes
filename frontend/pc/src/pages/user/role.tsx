import React, { useEffect, useState } from 'react';
import {
  Card, Table, Button, Space, Modal, Input, Form, Tag, message, Popconfirm, Switch, Spin, Empty, Checkbox, Divider,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import type { Role } from '@/types';
import http, { roleApi } from '@/services/api';
import { mapRoleFromApi } from '@/utils/mapRoleFromApi';
import { getStoredTenantId } from '@/utils/authTenant';
import { formatDateTime } from '@/utils/helpers';

const ALL_PERMISSIONS: { key: string; label: string; children: { key: string; label: string }[] }[] = [
  {
    key: 'work_order',
    label: '工单管理',
    children: [
      { key: 'work_order:view', label: '查看工单' },
      { key: 'work_order:create', label: '创建工单' },
      { key: 'work_order:edit', label: '编辑工单' },
      { key: 'work_order:delete', label: '删除工单' },
      { key: 'work_order:publish', label: '发布工单' },
      { key: 'work_order:grab', label: '抢单' },
      { key: 'work_order:report', label: '报工' },
      { key: 'work_order:assign', label: '分配工单' },
    ],
  },
  {
    key: 'quality',
    label: '质检管理',
    children: [
      { key: 'quality:view', label: '查看质检' },
      { key: 'quality:inspect', label: '执行检验' },
      { key: 'quality:review', label: '审核质检' },
    ],
  },
  {
    key: 'user',
    label: '用户管理',
    children: [
      { key: 'user:view', label: '查看用户' },
      { key: 'user:create', label: '创建用户' },
      { key: 'user:edit', label: '编辑用户' },
      { key: 'user:delete', label: '删除用户' },
      { key: 'user:reset_password', label: '重置密码' },
    ],
  },
  {
    key: 'role',
    label: '角色管理',
    children: [
      { key: 'role:view', label: '查看角色' },
      { key: 'role:create', label: '创建角色' },
      { key: 'role:edit', label: '编辑角色' },
      { key: 'role:delete', label: '删除角色' },
    ],
  },
  {
    key: 'department',
    label: '部门管理',
    children: [
      { key: 'dept:view', label: '查看部门' },
      { key: 'dept:create', label: '创建部门' },
      { key: 'dept:edit', label: '编辑部门' },
      { key: 'dept:delete', label: '删除部门' },
    ],
  },
  {
    key: 'material',
    label: '物料管理',
    children: [
      { key: 'material:view', label: '查看物料' },
      { key: 'material:create', label: '创建物料' },
      { key: 'material:edit', label: '编辑物料' },
      { key: 'material:delete', label: '删除物料' },
    ],
  },
  {
    key: 'notification',
    label: '通知管理',
    children: [
      { key: 'notification:view', label: '查看通知' },
      { key: 'notification:template', label: '管理模板' },
    ],
  },
  {
    key: 'settings',
    label: '系统设置',
    children: [
      { key: 'settings:view', label: '查看设置' },
      { key: 'settings:edit', label: '编辑设置' },
    ],
  },
  {
    key: 'report',
    label: '数据报表',
    children: [
      { key: 'report:view', label: '查看报表' },
    ],
  },
];

const RolePage: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [roles, setRoles] = useState<Role[]>([]);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<Role | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    setLoading(true);
    try {
      const tenantId = getStoredTenantId();
      const res = await http.get('/roles', {
        params: {
          pageSize: 100,
          ...(tenantId ? { tenant_id: tenantId } : {}),
        },
      });
      const body = res.data as Record<string, unknown>;
      const rawList = Array.isArray(body.roles)
        ? body.roles
        : Array.isArray(body.data)
          ? body.data
          : [];
      setRoles((rawList as Record<string, unknown>[]).map(mapRoleFromApi));
    } catch {
      message.error('获取角色列表失败');
    } finally {
      setLoading(false);
    }
  };

  const openCreate = () => {
    setEditingRole(null);
    form.resetFields();
    form.setFieldsValue({ status: 1, permissions: [] });
    setModalOpen(true);
  };

  const openEdit = (role: Role) => {
    setEditingRole(role);
    form.setFieldsValue({
      code: role.code,
      name: role.name,
      description: role.description,
      status: role.status,
      permissions: role.permissions || [],
    });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      if (editingRole) {
        await roleApi.update(editingRole.id, values);
        message.success('更新成功');
      } else {
        await roleApi.create(values);
        message.success('创建成功');
      }
      setModalOpen(false);
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || (editingRole ? '更新失败' : '创建失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await roleApi.delete(id);
      message.success('删除成功');
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '删除失败');
    }
  };

  const flatPermissionKeys = ALL_PERMISSIONS.flatMap((g) => g.children.map((c) => c.key));

  const columns = [
    {
      title: '角色编码',
      dataIndex: 'code',
      key: 'code',
      width: 120,
    },
    {
      title: '角色名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '权限数',
      key: 'permCount',
      width: 80,
      render: (_: unknown, record: Role) => <Tag color="blue">{record.permissions?.length || 0}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (s: number) => (s === 1 ? <Tag color="success">启用</Tag> : <Tag color="error">禁用</Tag>),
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
      render: (_: unknown, record: Role) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Popconfirm title="确定删除此角色？" onConfirm={() => handleDelete(record.id)}>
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
        title="角色管理"
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建角色
          </Button>
        }
      >
        <Table
          dataSource={roles}
          columns={columns}
          rowKey="id"
          loading={loading}
          pagination={false}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无角色数据" /> }}
        />
      </Card>

      <Modal
        title={editingRole ? '编辑角色' : '新建角色'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="code" label="角色编码" rules={[{ required: true, message: '请输入角色编码' }]}>
            <Input disabled={!!editingRole} placeholder="例如: ADMIN, WORKER, QC" />
          </Form.Item>
          <Form.Item name="name" label="角色名称" rules={[{ required: true, message: '请输入角色名称' }]}>
            <Input placeholder="例如: 管理员, 工人, 质检员" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} placeholder="角色描述（可选）" />
          </Form.Item>
          <Form.Item name="status" label="状态" valuePropName="checked" getValueFromEvent={(v: boolean) => (v ? 1 : 0)}>
            <Switch checkedChildren="启用" unCheckedChildren="禁用" />
          </Form.Item>
          <Divider>权限配置</Divider>
          <Form.Item name="permissions" label="权限">
            <Checkbox.Group style={{ width: '100%' }}>
              {ALL_PERMISSIONS.map((group) => (
                <div key={group.key} style={{ marginBottom: 12 }}>
                  <div style={{ fontWeight: 500, marginBottom: 4 }}>{group.label}</div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                    {group.children.map((perm) => (
                      <Checkbox key={perm.key} value={perm.key}>
                        {perm.label}
                      </Checkbox>
                    ))}
                  </div>
                </div>
              ))}
            </Checkbox.Group>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default RolePage;
