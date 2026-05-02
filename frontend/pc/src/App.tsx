import React, { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { ConfigProvider, App as AntApp, message, notification } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import MainLayout from '@/layouts/MainLayout';
import LoginPage from '@/pages/login';
import DashboardPage from '@/pages/dashboard';
import WorkOrderListPage from '@/pages/work-order';
import WorkOrderDetailPage from '@/pages/work-order/detail';
import WorkOrderCreatePage from '@/pages/work-order/create';
import PoolPage from '@/pages/work-order/pool';
import QualityPage from '@/pages/quality';
import ReportPage from '@/pages/report';
import HoursPage from '@/pages/hours';
import UserPage from '@/pages/user';
import RolePage from '@/pages/user/role';
import DepartmentPage from '@/pages/department';
import MaterialPage from '@/pages/material';
import DictPage from '@/pages/dict';
import NotificationPage from '@/pages/notification';
import TemplatePage from '@/pages/notification/template';
import SettingsPage from '@/pages/settings';
import { useAuthStore } from '@/stores/authStore';

const AuthGuard: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { isAuthenticated, token } = useAuthStore();
  if (!isAuthenticated && !token) {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
};

/** Patches antd static message/notification with App-context instances to eliminate deprecation warnings. */
const AppInit: React.FC<{ children?: React.ReactNode }> = ({ children }) => {
  const { message: msg, notification: notif } = AntApp.useApp();

  useEffect(() => {
    const methods = ['success', 'error', 'info', 'warning', 'loading'] as const;
    methods.forEach((m) => {
      if (typeof (msg as any)[m] === 'function') {
        (message as any)[m] = (msg as any)[m].bind(msg);
      }
    });
    methods.forEach((m) => {
      if (typeof (notif as any)[m] === 'function') {
        (notification as any)[m] = (notif as any)[m].bind(notif);
      }
    });
  }, [msg, notif]);

  return <>{children}</>;
};

const App: React.FC = () => {
  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#1677ff',
          borderRadius: 6,
        },
      }}
    >
      <AntApp>
        <AppInit>
          <BrowserRouter future={{ v7_startTransition: true, v7_relativeSplatPath: true }}>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route
                path="/"
                element={
                  <AuthGuard>
                    <MainLayout />
                  </AuthGuard>
                }
              >
                <Route index element={<Navigate to="/dashboard" replace />} />
                <Route path="dashboard" element={<DashboardPage />} />
                <Route path="work-orders" element={<WorkOrderListPage />} />
                <Route path="work-orders/create" element={<WorkOrderCreatePage />} />
                <Route path="work-orders/pool" element={<PoolPage />} />
                <Route path="work-orders/:id" element={<WorkOrderDetailPage />} />
                <Route path="quality" element={<QualityPage />} />
                <Route path="report" element={<ReportPage />} />
                <Route path="hours" element={<HoursPage />} />
                <Route path="users" element={<UserPage />} />
                <Route path="users/roles" element={<RolePage />} />
                <Route path="departments" element={<DepartmentPage />} />
                <Route path="materials" element={<MaterialPage />} />
                <Route path="dicts" element={<DictPage />} />
                <Route path="notifications" element={<NotificationPage />} />
                <Route path="notifications/templates" element={<TemplatePage />} />
                <Route path="settings" element={<SettingsPage />} />
                <Route path="*" element={<Navigate to="/dashboard" replace />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </AppInit>
      </AntApp>
    </ConfigProvider>
  );
};

export default App;
