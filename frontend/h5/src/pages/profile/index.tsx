import React, { useState, useEffect } from 'react';
import { Card, List, Button, Dialog, Toast, DotLoading } from 'antd-mobile';
import { UserOutline, SetOutline, ClockCircleOutline } from 'antd-mobile-icons';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/stores/authStore';
import { useModeStore } from '@/stores/modeStore';
import ModeToggle from '@/components/ModeToggle';

const ProfilePage: React.FC = () => {
  const navigate = useNavigate();
  const { user, logout } = useAuthStore();
  const { mode } = useModeStore();

  // Mock stats - would fetch from API
  const stats = {
    monthlyHours: 186.5,
    completedOrders: 42,
    qcPassRate: '98.3%',
  };

  const handleLogout = () => {
    Dialog.confirm({
      content: '确定退出登录？',
      onConfirm: () => {
        logout();
        navigate('/login', { replace: true });
        Toast.show({ content: '已退出', position: 'center' });
      },
    });
  };

  return (
    <div style={{ backgroundColor: '#f5f5f5', minHeight: '100%' }}>
      {/* User Info Card */}
      <Card style={{ margin: '12px', borderRadius: '12px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div
            style={{
              width: '60px',
              height: '60px',
              borderRadius: '50%',
              backgroundColor: '#1677ff',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: '#fff',
              fontSize: '24px',
              fontWeight: 700,
              flexShrink: 0,
            }}
          >
            {user?.displayName?.charAt(0) || 'U'}
          </div>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ fontSize: '18px', fontWeight: 700, color: '#333', marginBottom: '4px' }}>
              {user?.displayName || user?.username || '用户'}
            </div>
            <div style={{ fontSize: '13px', color: '#999' }}>
              {user?.dept || '生产部'} | {user?.role || '操作员'}
            </div>
            {user?.phone && (
              <div style={{ fontSize: '13px', color: '#999' }}>{user.phone}</div>
            )}
          </div>
        </div>
      </Card>

      {/* Stats Summary */}
      <Card style={{ margin: '12px', borderRadius: '12px' }}>
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-around',
            textAlign: 'center',
          }}
        >
          <div
            style={{ flex: 1, cursor: 'pointer' }}
            onClick={() => navigate('/hours')}
          >
            <div style={{ fontSize: '20px', fontWeight: 700, color: '#1677ff' }}>
              {stats.monthlyHours}
            </div>
            <div style={{ fontSize: '12px', color: '#999', marginTop: '4px' }}>
              本月工时
            </div>
          </div>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: '20px', fontWeight: 700, color: '#00b578' }}>
              {stats.completedOrders}
            </div>
            <div style={{ fontSize: '12px', color: '#999', marginTop: '4px' }}>
              完成工单
            </div>
          </div>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: '20px', fontWeight: 700, color: '#ff8f1f' }}>
              {stats.qcPassRate}
            </div>
            <div style={{ fontSize: '12px', color: '#999', marginTop: '4px' }}>
              质检合格率
            </div>
          </div>
        </div>
      </Card>

      {/* Settings List */}
      <Card style={{ margin: '12px', borderRadius: '12px' }}>
        <List style={{ '--border-inner': 'none', '--border-top': 'none', '--border-bottom': 'none' } as React.CSSProperties}>
          <List.Item
            prefix={<ClockCircleOutline style={{ fontSize: '20px', color: '#1677ff' }} />}
            onClick={() => navigate('/hours')}
            style={{ '--padding-left': '0' } as React.CSSProperties}
          >
            <span style={{ fontSize: '15px' }}>我的工时</span>
          </List.Item>

          <List.Item
            prefix={<SetOutline style={{ fontSize: '20px', color: '#666' }} />}
            style={{ '--padding-left': '0' } as React.CSSProperties}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', width: '100%' }}>
              <span style={{ fontSize: '15px' }}>显示模式</span>
              <ModeToggle />
            </div>
          </List.Item>
        </List>
      </Card>

      {/* Logout Button */}
      <div style={{ padding: '16px', marginTop: '24px' }}>
        <Button
          block
          size="large"
          onClick={handleLogout}
          style={{
            height: '48px',
            backgroundColor: '#fff',
            color: '#ff3141',
            borderRadius: '12px',
            border: '1px solid #ff3141',
            fontSize: '16px',
            fontWeight: 600,
          }}
        >
          退出登录
        </Button>
      </div>

      <div style={{ textAlign: 'center', padding: '16px', fontSize: '12px', color: '#ccc' }}>
        非凡MES v1.0.0
      </div>
    </div>
  );
};

export default ProfilePage;
