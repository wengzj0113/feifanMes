import React, { useEffect, useState } from 'react';
import {
  Card, Form, Input, Button, message, Spin, Tabs, Descriptions, Divider,
} from 'antd';
import { useAuthStore } from '@/stores/authStore';
import { settingsApi } from '@/services/api';

const SettingsPage: React.FC = () => {
  const { user, refreshUser } = useAuthStore();
  const [loading, setLoading] = useState(true);
  const [tenantInfo, setTenantInfo] = useState<Record<string, unknown>>({});
  const [profileSubmitting, setProfileSubmitting] = useState(false);
  const [passwordSubmitting, setPasswordSubmitting] = useState(false);
  const [tenantSubmitting, setTenantSubmitting] = useState(false);
  const [profileForm] = Form.useForm();
  const [passwordForm] = Form.useForm();
  const [tenantForm] = Form.useForm();

  useEffect(() => {
    const fetchSettings = async () => {
      setLoading(true);
      try {
        const res = await settingsApi.tenant();
        setTenantInfo(res.data ?? {});
        tenantForm.setFieldsValue(res.data ?? {});
      } catch {
        console.warn('[settings] fetch tenant info failed');
      } finally {
        setLoading(false);
      }
    };
    fetchSettings();
  }, [tenantForm]);

  const handleProfileSubmit = async (values: { nickname: string }) => {
    setProfileSubmitting(true);
    try {
      await settingsApi.updateProfile(values);
      message.success('个人信息更新成功');
      refreshUser();
    } catch {
      message.error('更新失败');
    } finally {
      setProfileSubmitting(false);
    }
  };

  const handlePasswordSubmit = async (values: { oldPassword: string; newPassword: string; confirmPassword: string }) => {
    if (values.newPassword !== values.confirmPassword) {
      message.error('两次输入的密码不一致');
      return;
    }
    setPasswordSubmitting(true);
    try {
      await settingsApi.changePassword({
        oldPassword: values.oldPassword,
        newPassword: values.newPassword,
      });
      message.success('密码修改成功');
      passwordForm.resetFields();
    } catch {
      message.error('密码修改失败');
    } finally {
      setPasswordSubmitting(false);
    }
  };

  const handleTenantSubmit = async (values: Record<string, unknown>) => {
    setTenantSubmitting(true);
    try {
      await settingsApi.updateTenant(values);
      message.success('租户信息更新成功');
    } catch {
      message.error('更新失败');
    } finally {
      setTenantSubmitting(false);
    }
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: 80 }}>
        <Spin size="large" />
      </div>
    );
  }

  const tabItems = [
    {
      key: 'profile',
      label: '个人信息',
      children: (
        <div style={{ maxWidth: 500 }}>
          <Descriptions column={1} bordered size="small" style={{ marginBottom: 24 }}>
            <Descriptions.Item label="用户名">{user?.username || '-'}</Descriptions.Item>
            <Descriptions.Item label="租户编码">{user?.tenantCode || '-'}</Descriptions.Item>
            <Descriptions.Item label="角色">{(user?.roles || []).join(', ') || '-'}</Descriptions.Item>
          </Descriptions>
          <Divider>编辑个人信息</Divider>
          <Form
            form={profileForm}
            layout="vertical"
            onFinish={handleProfileSubmit}
            initialValues={{ nickname: user?.nickname || '' }}
          >
            <Form.Item name="nickname" label="昵称" rules={[{ required: true, message: '请输入昵称' }]}>
              <Input />
            </Form.Item>
            <Form.Item>
              <Button type="primary" htmlType="submit" loading={profileSubmitting}>
                保存
              </Button>
            </Form.Item>
          </Form>
        </div>
      ),
    },
    {
      key: 'password',
      label: '修改密码',
      children: (
        <div style={{ maxWidth: 400 }}>
          <Form
            form={passwordForm}
            layout="vertical"
            onFinish={handlePasswordSubmit}
          >
            <Form.Item name="oldPassword" label="当前密码" rules={[{ required: true, message: '请输入当前密码' }]}>
              <Input.Password />
            </Form.Item>
            <Form.Item name="newPassword" label="新密码" rules={[
              { required: true, message: '请输入新密码' },
              { min: 6, message: '密码至少6位' },
            ]}>
              <Input.Password />
            </Form.Item>
            <Form.Item name="confirmPassword" label="确认新密码" rules={[
              { required: true, message: '请确认新密码' },
            ]}>
              <Input.Password />
            </Form.Item>
            <Form.Item>
              <Button type="primary" htmlType="submit" loading={passwordSubmitting}>
                修改密码
              </Button>
            </Form.Item>
          </Form>
        </div>
      ),
    },
    {
      key: 'tenant',
      label: '租户信息',
      children: (
        <div style={{ maxWidth: 500 }}>
          <Form
            form={tenantForm}
            layout="vertical"
            onFinish={handleTenantSubmit}
          >
            <Form.Item name="name" label="租户名称">
              <Input />
            </Form.Item>
            <Form.Item name="code" label="租户编码">
              <Input disabled />
            </Form.Item>
            <Form.Item name="contactPerson" label="联系人">
              <Input />
            </Form.Item>
            <Form.Item name="contactPhone" label="联系电话">
              <Input />
            </Form.Item>
            <Form.Item name="address" label="地址">
              <Input />
            </Form.Item>
            <Form.Item>
              <Button type="primary" htmlType="submit" loading={tenantSubmitting}>
                保存
              </Button>
            </Form.Item>
          </Form>
        </div>
      ),
    },
  ];

  return (
    <Card title="系统设置">
      <Tabs items={tabItems} />
    </Card>
  );
};

export default SettingsPage;
