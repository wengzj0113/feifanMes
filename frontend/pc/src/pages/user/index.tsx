import React, { useEffect, useState, useRef } from 'react';
import {
  Card, Table, Button, Space, Modal, Input, Form, Select, Tag, message, Popconfirm, Spin, Empty, Avatar,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, KeyOutlined, UserOutlined } from '@ant-design/icons';
import type { User, Role } from '@/types';
import http, { userApi } from '@/services/api';
import { mapRoleFromApi } from '@/utils/mapRoleFromApi';
import { getStoredTenantId } from '@/utils/authTenant';
import { formatDateTime } from '@/utils/helpers';

const UserPage: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [users, setUsers] = useState<User[]>([]);
  const [total, setTotal] = useState(0);
  const [roles, setRoles] = useState<Role[]>([]);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [modalOpen, setModalOpen] = useState(false);
  const [passwordModalOpen, setPasswordModalOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<User | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [resetPwdUserId, setResetPwdUserId] = useState<number | null>(null);
  const [resetPwd, setResetPwd] = useState('');
  const [form] = Form.useForm();
  const cancelledRef = useRef(false);

  useEffect(() => {
    cancelledRef.current = false;
    fetchData();
    fetchRoles();
    return () => { cancelledRef.current = true; };
  }, [page]);

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await userApi.list({ page, pageSize });
      if (cancelledRef.current) return;
      setUsers(result.data?.data ?? []);
      setTotal(result.data?.total ?? 0);
    } catch {
      if (!cancelledRef.current) message.error('获取用户列表失败');
    } finally {
      if (!cancelledRef.current) setLoading(false);
    }
  };

  const fetchRoles = async () => {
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
      const list = (rawList as Record<string, unknown>[]).map(mapRoleFromApi);
      if (!cancelledRef.current) setRoles(list);
    } catch {
      // fetchRoles failed
    }
  };

  const openCreate = () => {
    setEditingUser(null);
    form.resetFields();
    form.setFieldsValue({ status: 1 });
    setModalOpen(true);
  };

  const openEdit = (user: User) => {
    setEditingUser(user);
    form.setFieldsValue({
      username: user.username,
      nickname: user.nickname,
      roles: user.roles,
      status: 1,
    });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      if (editingUser) {
        await userApi.update(editingUser.id, values);
        message.success('更新成功');
      } else {
        await userApi.create(values);
        message.success('创建成功');
      }
      setModalOpen(false);
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || (editingUser ? '更新失败' : '创建失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await userApi.delete(id);
      message.success('删除成功');
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '删除失败');
    }
  };

  const handleResetPassword = async () => {
    if (!resetPwdUserId || !resetPwd) return;
    setSubmitting(true);
    try {
      await userApi.resetPassword(resetPwdUserId, resetPwd);
      message.success('密码重置成功');
      setPasswordModalOpen(false);
      setResetPwd('');
      setResetPwdUserId(null);
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '密码重置失败');
    } finally {
      setSubmitting(false);
    }
  };

  const columns = [
    {
      title: '用户名',
      dataIndex: 'username',
      key: 'username',
      width: 120,
    },
    {
      title: '昵称',
      dataIndex: 'nickname',
      key: 'nickname',
      width: 120,
    },
    {
      title: '角色',
      dataIndex: 'roles',
      key: 'roles',
      width: 200,
      render: (roles: string[]) => (
        <Space size={4}>
          {roles?.map((r) => <Tag key={r} color="blue">{r}</Tag>) || '-'}
        </Space>
      ),
    },
    {
      title: '租户编码',
      dataIndex: 'tenantCode',
      key: 'tenantCode',
      width: 100,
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
      width: 180,
      render: (_: unknown, record: User) => (
        <Space>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Button
            type="link"
            size="small"
            icon={<KeyOutlined />}
            onClick={() => {
              setResetPwdUserId(record.id);
              setResetPwd('');
              setPasswordModalOpen(true);
            }}
          >
            重置密码
          </Button>
          <Popconfirm title="确定删除此用户？" onConfirm={() => handleDelete(record.id)}>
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
        title={`用户管理 (${total})`}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建用户
          </Button>
        }
      >
        <Table
          dataSource={users}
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
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无用户数据" /> }}
        />
      </Card>

      <Modal
        title={editingUser ? '编辑用户' : '新建用户'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input disabled={!!editingUser} />
          </Form.Item>
          {!editingUser && (
            <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
              <Input.Password />
            </Form.Item>
          )}
          <Form.Item name="nickname" label="昵称" rules={[{ required: true, message: '请输入昵称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="roles" label="角色">
            <Select
              mode="multiple"
              placeholder="选择角色"
              options={roles.map((r) => ({ value: r.code, label: r.name }))}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="重置密码"
        open={passwordModalOpen}
        onOk={handleResetPassword}
        onCancel={() => {
          setPasswordModalOpen(false);
          setResetPwd('');
          setResetPwdUserId(null);
        }}
        confirmLoading={submitting}
      >
        <div style={{ marginBottom: 8, fontWeight: 500 }}>新密码：</div>
        <Input.Password
          value={resetPwd}
          onChange={(e) => setResetPwd(e.target.value)}
          placeholder="输入新密码"
        />
      </Modal>
    </div>
  );
};

export default UserPage;
