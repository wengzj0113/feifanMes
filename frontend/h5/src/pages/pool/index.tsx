import React, { useState, useEffect, useCallback, useRef } from 'react';
import { DotLoading, Toast, PullToRefresh } from 'antd-mobile';
import OrderCard from '@/components/OrderCard';
import EmptyState from '@/components/EmptyState';
import { poolApi } from '@/services/api';
import type { WorkOrder } from '@/types';

const PoolPage: React.FC = () => {
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  const fetchOrders = useCallback(async () => {
    try {
      const res = await poolApi.list({ page: 1, limit: 50 });
      setOrders(res.items || []);
    } catch {
      console.warn('[pool] auto-refresh failed');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchOrders();
    timerRef.current = setInterval(fetchOrders, 30000);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [fetchOrders]);

  const handleGrab = async (order: WorkOrder) => {
    try {
      await poolApi.grab(order.id);
      Toast.show({ content: '抢单成功！', position: 'center', duration: 1500 });
      fetchOrders();
    } catch {
      Toast.show({ content: '抢单失败，可能已被他人领取', position: 'center' });
    }
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '80px 0' }}>
        <DotLoading color="#1677ff" />
        <span style={{ fontSize: '14px', color: '#999', marginLeft: '8px' }}>加载中...</span>
      </div>
    );
  }

  return (
    <PullToRefresh onRefresh={fetchOrders}>
      <div style={{ padding: '8px 0 4px' }}>
        {orders.length === 0 ? (
          <EmptyState description="暂无待领取工单，请稍后再试" />
        ) : (
          orders.map((order) => (
            <OrderCard
              key={order.id}
              order={order}
              onAction={handleGrab}
              actionLabel="抢 单"
              actionColor="#ff3141"
            />
          ))
        )}
      </div>
    </PullToRefresh>
  );
};

export default PoolPage;
