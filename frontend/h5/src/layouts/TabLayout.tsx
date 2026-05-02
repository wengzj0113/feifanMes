import React from 'react';
import { NavBar, TabBar, Badge, DotLoading } from 'antd-mobile';
import {
  ShopbagOutline,
  UnorderedListOutline,
  CheckCircleOutline,
  MessageOutline,
  UserOutline,
} from 'antd-mobile-icons';
import { useNavigate, useLocation, Outlet } from 'react-router-dom';
import { useModeStore } from '@/stores/modeStore';
import ModeToggle from '@/components/ModeToggle';

const PAGE_TITLES: Record<string, string> = {
  '/pool': '抢单池',
  '/task': '我的任务',
  '/report': '报工',
  '/notification': '消息通知',
  '/hours': '我的工时',
  '/profile': '个人中心',
};

const TabLayout: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const mode = useModeStore((s) => s.mode);

  const currentPath = '/' + location.pathname.split('/').filter(Boolean)[0];
  const pageTitle = PAGE_TITLES[currentPath] || '非凡MES';

  const tabs = [
    { key: '/pool', title: '抢单', icon: <ShopbagOutline /> },
    { key: '/task', title: '任务', icon: <UnorderedListOutline /> },
    { key: '/report', title: '报工', icon: <CheckCircleOutline /> },
    {
      key: '/notification',
      title: '消息',
      icon: (
        <Badge content={Badge.dot} style={{ '--right': '0', '--top': '0' }}>
          <MessageOutline />
        </Badge>
      ),
    },
    { key: '/profile', title: '我的', icon: <UserOutline /> },
  ];

  // Pages that don't show the tab bar
  const hideTabBar = location.pathname.includes('/task/') || location.pathname === '/scan';

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100vh',
        backgroundColor: '#f5f5f5',
      }}
    >
      <NavBar
        style={{
          '--border-bottom': '1px solid #eee',
          backgroundColor: '#fff',
        } as React.CSSProperties}
        right={
          currentPath !== '/profile' ? <ModeToggle /> : undefined
        }
        onBack={
          location.pathname !== '/' &&
          !['/pool', '/task', '/report', '/notification', '/profile'].includes(location.pathname)
            ? () => navigate(-1)
            : undefined
        }
      >
        <span style={{ fontSize: '17px', fontWeight: 600 }}>{pageTitle}</span>
      </NavBar>

      <div style={{ flex: 1, overflow: 'auto', position: 'relative' }}>
        <Outlet />
      </div>

      {!hideTabBar && (
        <TabBar
          activeKey={currentPath}
          onChange={(key) => navigate(key)}
          style={{
            '--border-top': '1px solid #eee',
            backgroundColor: '#fff',
            paddingBottom: 'env(safe-area-inset-bottom, 0px)',
          } as React.CSSProperties}
        >
          {tabs.map((tab) => (
            <TabBar.Item
              key={tab.key}
              icon={tab.icon}
              title={
                <span style={{ fontSize: '11px' }}>{tab.title}</span>
              }
            />
          ))}
        </TabBar>
      )}
    </div>
  );
};

export default TabLayout;
