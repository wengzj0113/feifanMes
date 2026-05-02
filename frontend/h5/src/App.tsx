import React from 'react';
import { HashRouter, Routes, Route, Navigate } from 'react-router-dom';
import { useAuthStore } from '@/stores/authStore';
import TabLayout from '@/layouts/TabLayout';
import LoginPage from '@/pages/login/index';
import PoolPage from '@/pages/pool/index';
import TaskPage from '@/pages/task/index';
import TaskDetailPage from '@/pages/task/detail';
import ReportPage from '@/pages/report/index';
import ScanPage from '@/pages/scan/index';
import NotificationPage from '@/pages/notification/index';
import ProfilePage from '@/pages/profile/index';
import HoursPage from '@/pages/hours/index';

const AuthGuard: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const isLoggedIn = useAuthStore((s) => s.isLoggedIn);
  if (!isLoggedIn) {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
};

const App: React.FC = () => {
  return (
    <HashRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <AuthGuard>
              <TabLayout />
            </AuthGuard>
          }
        >
          <Route index element={<Navigate to="/pool" replace />} />
          <Route path="pool" element={<PoolPage />} />
          <Route path="task" element={<TaskPage />} />
          <Route path="task/:id" element={<TaskDetailPage />} />
          <Route path="report" element={<ReportPage />} />
          <Route path="scan" element={<ScanPage />} />
          <Route path="notification" element={<NotificationPage />} />
          <Route path="hours" element={<HoursPage />} />
          <Route path="profile" element={<ProfilePage />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </HashRouter>
  );
};

export default App;
