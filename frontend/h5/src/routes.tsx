import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import InspectionJudge from './pages/InspectionJudge';
import PoolPage from './pages/pool/index';

const AppRoutes: React.FC = () => {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/inspection/:id" element={<InspectionJudge />} />
        <Route path="/orders/pool" element={<PoolPage />} />
        <Route path="/orders" element={<PoolPage />} />
        <Route path="/" element={<Navigate to="/orders/pool" replace />} />
      </Routes>
    </BrowserRouter>
  );
};

export default AppRoutes;
