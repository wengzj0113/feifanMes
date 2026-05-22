import React, { useState, useEffect, useCallback } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import { Layout, Menu, Avatar, Dropdown, Badge, Button, theme, Breadcrumb } from 'antd';
import {
  DashboardOutlined,
  FileTextOutlined,
  ThunderboltOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  TeamOutlined,
  ApartmentOutlined,
  ToolOutlined,
  BellOutlined,
  SettingOutlined,
  UserOutlined,
  LogoutOutlined,
  AuditOutlined,
  ProjectOutlined,
  BookOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '@/stores/authStore';
import { notificationApi } from '@/services/api';

const { Header, Sider, Content } = Layout;

interface MenuItem {
  key: string;
  icon: React.ReactNode;
  label: string;
  children?: MenuItem[];
  roles?: string[];
}

const menuItems: MenuItem[] = [
  { key: '/dashboard', icon: <DashboardOutlined />, label: '工作台' },
  {
    key: 'work-order-parent',
    icon: <FileTextOutlined />,
    label: '工单管理',
    children: [
      { key: '/work-orders', icon: <ProjectOutlined />, label: '工单列表' },
      { key: '/work-orders/create', icon: <FileTextOutlined />, label: '新建工单' },
      { key: '/work-orders/pool', icon: <ThunderboltOutlined />, label: '抢单池' },
    ],
  },
  { key: '/quality', icon: <CheckCircleOutlined />, label: '质检管理' },
  { key: '/report', icon: <AuditOutlined />, label: '报工管理' },
  { key: '/hours', icon: <ClockCircleOutlined />, label: '工时管理' },
  { key: '/notifications', icon: <BellOutlined />, label: '通知消息' },
  {
    key: '/system',
    icon: <SettingOutlined />,
    label: '系统管理',
    children: [
      { key: '/users', icon: <TeamOutlined />, label: '用户管理' },
      { key: '/users/roles', icon: <TeamOutlined />, label: '角色管理' },
      { key: '/departments', icon: <ApartmentOutlined />, label: '部门管理' },
      { key: '/materials', icon: <ToolOutlined />, label: '物料管理' },
      { key: '/dicts', icon: <BookOutlined />, label: '字典管理' },
    ],
  },
  { key: '/settings', icon: <SettingOutlined />, label: '系统设置' },
];

const findBreadcrumb = (path: string, items: MenuItem[]): { title: string }[] => {
  for (const item of items) {
    if (item.key === path) {
      return [{ title: item.label }];
    }
    if (item.children) {
      for (const child of item.children) {
        if (child.key === path) {
          return [{ title: item.label }, { title: child.label }];
        }
        if (path.startsWith(child.key) && child.key !== '/') {
          const basePath = path.split('/').slice(0, 3).join('/');
          if (basePath === child.key || path.startsWith(child.key + '/')) {
            return [{ title: item.label }, { title: child.label }];
          }
        }
      }
    }
  }
  // Fallback: derive from path segments
  const segments = path.split('/').filter(Boolean);
  return segments.map((s) => ({ title: s }));
};

const MainLayout: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const { user, logout } = useAuthStore();
  const { token: themeToken } = theme.useToken();
  const [collapsed, setCollapsed] = useState(false);
  const [unreadCount, setUnreadCount] = useState(0);

  const fetchUnread = useCallback(async () => {
    try {
      const count = await notificationApi.unreadCount();
      setUnreadCount(count);
    } catch {
      // ignore
    }
  }, []);

  useEffect(() => {
    fetchUnread();
    const timer = setInterval(fetchUnread, 60000);
    return () => clearInterval(timer);
  }, [fetchUnread]);

  const getSelectedKey = () => {
    const path = location.pathname;
    // Match exact paths first, then prefix for detail pages
    const flatItems = menuItems.reduce<(MenuItem & { fullKey: string })[]>(
      (acc, item) => {
        if (item.children) {
          item.children.forEach((child) => {
            if (path.startsWith(child.key)) {
              acc.push({ ...child, fullKey: child.key });
            } else if (child.key !== '/' && path.startsWith(child.key.split('/').slice(0, 3).join('/'))) {
              acc.push({ ...child, fullKey: child.key });
            }
          });
        } else if (path.startsWith(item.key)) {
          acc.push({ ...item, fullKey: item.key });
        }
        return acc;
      },
      [],
    );
    if (flatItems.length > 0) {
      // Sort by longest match
      flatItems.sort((a, b) => b.fullKey.length - a.fullKey.length);
      return flatItems[0].fullKey;
    }
    return '/dashboard';
  };

  const userMenuItems = [
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: '系统设置',
      onClick: () => navigate('/settings'),
    },
    { type: 'divider' as const },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: logout,
    },
  ];

  const breadcrumbItems = findBreadcrumb(location.pathname, menuItems);

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider
        trigger={null}
        collapsible
        collapsed={collapsed}
        theme="light"
        style={{
          borderRight: `1px solid ${themeToken.colorBorderSecondary}`,
          overflow: 'auto',
          height: '100vh',
          position: 'fixed',
          left: 0,
          top: 0,
          bottom: 0,
          zIndex: 100,
        }}
      >
        <div
          style={{
            height: 64,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            borderBottom: `1px solid ${themeToken.colorBorderSecondary}`,
          }}
        >
          <h2 style={{ margin: 0, fontSize: collapsed ? 16 : 20, whiteSpace: 'nowrap', color: themeToken.colorPrimary }}>
            {collapsed ? 'MES' : '非凡MES'}
          </h2>
        </div>
        <Menu
          mode="inline"
          selectedKeys={[getSelectedKey()]}
          defaultOpenKeys={['work-order-parent', '/system']}
          items={menuItems as any}
          onClick={({ key }) => navigate(key)}
          style={{ borderRight: 0 }}
        />
      </Sider>
      <Layout style={{ marginLeft: collapsed ? 80 : 200, transition: 'margin-left 0.2s' }}>
        <Header
          style={{
            padding: '0 24px',
            background: themeToken.colorBgContainer,
            borderBottom: `1px solid ${themeToken.colorBorderSecondary}`,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            height: 64,
            position: 'sticky',
            top: 0,
            zIndex: 99,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <Button
              type="text"
              icon={collapsed ? <DashboardOutlined /> : <ProjectOutlined />}
              onClick={() => setCollapsed(!collapsed)}
              style={{ fontSize: 16 }}
            />
            <Breadcrumb items={breadcrumbItems} />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <span data-testid="layout-notifications-wrap">
              <Badge count={unreadCount} size="small">
                <Button
                  type="text"
                  data-testid="layout-btn-notifications"
                  icon={<BellOutlined style={{ fontSize: 18 }} />}
                  onClick={() => navigate('/notifications')}
                />
              </Badge>
            </span>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'pointer' }}>
                <Avatar icon={<UserOutlined />} style={{ backgroundColor: themeToken.colorPrimary }} />
                <span>{user?.nickname || user?.username || '用户'}</span>
              </div>
            </Dropdown>
          </div>
        </Header>
        <Content style={{ margin: 24, minHeight: 280 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default MainLayout;
