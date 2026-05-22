import React, { useState } from 'react';
import { Form, Input, Button, Toast } from 'antd-mobile';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/stores/authStore';
import { authApi } from '@/services/api';
import type { LoginRequest } from '@/types';

const LoginPage: React.FC = () => {
  const navigate = useNavigate();
  const login = useAuthStore((s) => s.login);
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (values: LoginRequest) => {
    if (!values.tenantCode || !values.username || !values.password) {
      Toast.show({ content: '请填写完整信息', position: 'center' });
      return;
    }
    setLoading(true);
    try {
      const res = await authApi.login(values);
      useAuthStore.getState().login(res.token, null);
      // Fetch user profile after login
      try {
        const profile = await authApi.getProfile();
        useAuthStore.getState().login(res.token, {
          ...profile,
          tenantCode: values.tenantCode,
          displayName: profile.nickname,
          role: profile.roles?.[0],
        });
      } catch {
        // getProfile failed after login
      }
      Toast.show({ content: '登录成功', position: 'center' });
      navigate('/pool', { replace: true });
    } catch {
      Toast.show({ content: '登录失败，请检查账号密码', position: 'center' });
    } finally {
      setLoading(false);
    }
  };

  const handleDemoLogin = () => {
    handleSubmit({
      tenantCode: 'default',
      username: 'admin',
      password: 'admin123',
    });
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        padding: '40px 32px',
        backgroundColor: '#fff',
      }}
    >
      <div style={{ textAlign: 'center', marginBottom: '48px' }}>
        <div
          style={{
            width: '80px',
            height: '80px',
            borderRadius: '20px',
            backgroundColor: '#1677ff',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            margin: '0 auto 16px',
            boxShadow: '0 8px 24px rgba(22,119,255,0.3)',
          }}
        >
          <span style={{ fontSize: '36px', color: '#fff', fontWeight: 700 }}>M</span>
        </div>
        <h1 style={{ fontSize: '28px', fontWeight: 700, margin: '0 0 8px', color: '#333' }}>
          非凡MES
        </h1>
        <p style={{ fontSize: '14px', color: '#999', margin: 0 }}>制造执行系统 - 移动端</p>
      </div>

      <Form
        onFinish={handleSubmit}
        layout="vertical"
        style={{ '--border-inner': 'none', '--border-top': 'none', '--border-bottom': 'none' } as React.CSSProperties}
      >
        <Form.Item
          name="tenantCode"
          rules={[{ required: true, message: '请输入租户编码' }]}
        >
          <Input
            placeholder="租户编码"
            style={{
              height: '48px',
              fontSize: '16px',
              backgroundColor: '#f5f7fa',
              borderRadius: '12px',
              padding: '0 16px',
              '--placeholder-color': '#bbb',
            } as React.CSSProperties}
          />
        </Form.Item>

        <Form.Item
          name="username"
          rules={[{ required: true, message: '请输入用户名' }]}
        >
          <Input
            placeholder="用户名"
            style={{
              height: '48px',
              fontSize: '16px',
              backgroundColor: '#f5f7fa',
              borderRadius: '12px',
              padding: '0 16px',
              '--placeholder-color': '#bbb',
            } as React.CSSProperties}
          />
        </Form.Item>

        <Form.Item
          name="password"
          rules={[{ required: true, message: '请输入密码' }]}
        >
          <Input
            type="password"
            placeholder="密码"
            style={{
              height: '48px',
              fontSize: '16px',
              backgroundColor: '#f5f7fa',
              borderRadius: '12px',
              padding: '0 16px',
              '--placeholder-color': '#bbb',
            } as React.CSSProperties}
          />
        </Form.Item>

        <Form.Item style={{ marginTop: '24px' }}>
          <Button
            block
            type="submit"
            size="large"
            loading={loading}
            data-testid="h5-login-submit"
            style={{
              height: '52px',
              fontSize: '18px',
              fontWeight: 700,
              backgroundColor: '#1677ff',
              color: '#fff',
              borderRadius: '12px',
              border: 'none',
            }}
          >
            登 录
          </Button>
        </Form.Item>
      </Form>

      <div style={{ textAlign: 'center', marginTop: '16px' }}>
        <Button
          fill="none"
          size="small"
          onClick={handleDemoLogin}
          data-testid="h5-login-demo"
          style={{ fontSize: '13px', color: '#1677ff' }}
        >
          体验登录
        </Button>
      </div>

      <div style={{ textAlign: 'center', marginTop: '32px', fontSize: '12px', color: '#ccc' }}>
        非凡科技 MES v1.0
      </div>
    </div>
  );
};

export default LoginPage;
