import React from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import InspectionJudge from './pages/InspectionJudge';

const AppRoutes: React.FC = () => {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/inspection/:id" element={<InspectionJudge />} />
        <Route path="/orders" element={<div>工单列表 (H5)</div>} />
        <Route path="/" element={<div>H5 MES 首页</div>} />
      </Routes>
    </BrowserRouter>
  );
};

export default AppRoutes;
