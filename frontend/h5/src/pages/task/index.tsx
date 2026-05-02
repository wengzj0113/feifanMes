import React, { useState, useEffect, useCallback } from 'react';
import { Tabs, DotLoading, PullToRefresh } from 'antd-mobile';
import { useNavigate } from 'react-router-dom';
import OrderCard from '@/components/OrderCard';
import EmptyState from '@/components/EmptyState';
import { taskApi } from '@/services/api';
import type { WorkOrder } from '@/types';

const FILTERS = [
  { key: '', label: '全部' },
  { key: 'in_progress', label: '执行中' },
  { key: 'pending_qc', label: '待质检' },
  { key: 'rework', label: '返工' },
];

const TaskPage: React.FC = () => {
  const navigate = useNavigate();
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeFilter, setActiveFilter] = useState('');

  const fetchTasks = useCallback(async (status?: string) => {
    setLoading(true);
    try {
      const params: { status?: string; page?: number; limit?: number } = { page: 1, limit: 50 };
      if (status) params.status = status;
      const res = await taskApi.list(params);
      setOrders(res.items || []);
    } catch {
      console.warn('[task] fetch failed');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchTasks(activeFilter);
  }, [activeFilter, fetchTasks]);

  const handleAction = (order: WorkOrder) => {
    if (order.canStart) {
      navigate(`/scan?orderId=${order.id}`);
    } else if (order.canReport) {
      navigate(`/report?orderId=${order.id}`);
    } else {
      navigate(`/task/${order.id}`);
    }
  };

  return (
    <PullToRefresh onRefresh={() => fetchTasks(activeFilter)}>
      <Tabs
        activeKey={activeFilter}
        onChange={(key) => setActiveFilter(key)}
        style={{ '--title-font-size': '14px' } as React.CSSProperties}
      >
        {FILTERS.map((f) => (
          <Tabs.Tab title={f.label} key={f.key}>
            {loading ? (
              <div style={{ textAlign: 'center', padding: '60px 0' }}>
                <DotLoading color="#1677ff" />
              </div>
            ) : orders.length === 0 ? (
              <EmptyState description="暂无任务" />
            ) : (
              <div style={{ padding: '8px 0 4px' }}>
                {orders.map((order) => (
                  <OrderCard
                    key={order.id}
                    order={order}
                    onAction={handleAction}
                    actionLabel={order.canStart ? '扫码开工' : '报工'}
                    actionColor={order.canStart ? '#00b578' : '#1677ff'}
                    onClick={() => navigate(`/task/${order.id}`)}
                  />
                ))}
              </div>
            )}
          </Tabs.Tab>
        ))}
      </Tabs>
    </PullToRefresh>
  );
};

export default TaskPage;
