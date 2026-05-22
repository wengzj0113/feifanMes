import React, { useState, useEffect, useCallback, useRef } from 'react';
import { DotLoading, Toast, PullToRefresh, ErrorBlock } from 'antd-mobile';
import { isAxiosError } from 'axios';
import OrderCard from '@/components/OrderCard';
import { poolApi } from '@/services/api';
import type { WorkOrder } from '@/types';

const PoolPage: React.FC = () => {
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

  const fetchOrders = useCallback(async (opts?: { silent?: boolean; pull?: boolean }) => {
    const silent = opts?.silent ?? false;
    const pull = opts?.pull ?? false;
    try {
      const res = await poolApi.list({ page: 1, limit: 50 });
      setOrders(res.items || []);
      setLoadError(null);
    } catch (e: unknown) {
      if (pull) {
        Toast.show({ content: '刷新失败', position: 'center' });
      } else if (!silent) {
        let msg = '加载工单池失败';
        if (isAxiosError(e)) {
          if (e.code === 'ERR_NETWORK' || !e.response) {
            msg = '无法连接 API（请确认 api-gateway 已启动 :8000，并已重启 H5 开发服务以加载 /api 代理）';
          } else {
            msg = `请求失败（${e.response.status}）`;
          }
        }
        setLoadError(msg);
      } else {
        // auto-refresh failed
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void fetchOrders();
    timerRef.current = setInterval(() => void fetchOrders({ silent: true }), 30000);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [fetchOrders]);

  const handleGrab = async (order: WorkOrder) => {
    try {
      await poolApi.grab(order.id);
      Toast.show({ content: '抢单成功！', position: 'center', duration: 1500 });
      void fetchOrders({ silent: true });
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
    <PullToRefresh onRefresh={() => fetchOrders({ silent: true, pull: true })}>
      <div style={{ padding: '8px 0 4px' }}>
        {loadError ? (
          <div style={{ padding: '40px 16px' }}>
            <ErrorBlock status="disconnected" title="页面遇到一些小问题" description={loadError} />
          </div>
        ) : orders.length === 0 ? (
          <div style={{ padding: '40px 16px' }}>
            <ErrorBlock status="empty" description="暂无待领取工单" />
          </div>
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
