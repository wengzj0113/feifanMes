import React, { useCallback, useEffect, useState } from 'react';
import axios from 'axios';
import { NavBar, Card, Button, Tag, Toast, Space, DotLoading } from 'antd-mobile';
import { useNavigate } from 'react-router-dom';
import EmptyState from '@/components/EmptyState';
import { poolApi } from '@/services/api';
import type { WorkOrder } from '@/types';

interface PriorityStyle {
  text: string;
  color: string;
}

/** PRD 优先级 1–10 级文案/配色映射 */
function priorityStyle(p?: number): PriorityStyle {
  const n = p ?? 5;
  if (n >= 9) return { text: '最高', color: '#EA4335' };
  if (n >= 7) return { text: '紧急', color: '#FF9800' };
  if (n >= 4) return { text: '中等', color: '#1A73E8' };
  return { text: '普通', color: '#999999' };
}

const OrderList: React.FC = () => {
  const navigate = useNavigate();
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchOrders = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await poolApi.list({ page: 1, limit: 50 });
      setOrders(res.items || []);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : '加载失败';
      setError(msg);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchOrders();
  }, [fetchOrders]);

  const handleClaim = async (order: WorkOrder) => {
    try {
      await poolApi.grab(order.id);
      Toast.show({ content: `抢单成功：${order.orderNo}`, duration: 1500 });
      navigate('/task');
      fetchOrders();
    } catch (err: unknown) {
      let msg = '抢单失败，可能已被他人领取';
      if (axios.isAxiosError(err)) {
        const body = err.response?.data as { error?: string } | undefined;
        if (body?.error) msg = body.error;
      } else if (err instanceof Error) msg = err.message;
      Toast.show({ content: msg, duration: 1800 });
    }
  };

  return (
    <div style={{ minHeight: '100vh', background: '#f5f5f5' }}>
      <NavBar onBack={() => navigate(-1)}>工单池</NavBar>
      <div style={{ padding: 16 }}>
        <h2 style={{ margin: '0 0 8px', fontSize: 18 }}>工单列表</h2>
        <p style={{ margin: '0 0 16px', color: '#666', fontSize: 14 }}>
          待抢工单 · 优先级按 UI 规范 1–10 级展示
        </p>

        {loading && (
          <div style={{ textAlign: 'center', padding: '60px 0' }}>
            <DotLoading color="#1677ff" />
            <span style={{ fontSize: 14, color: '#999', marginLeft: 8 }}>加载中...</span>
          </div>
        )}

        {!loading && error && (
          <div style={{ textAlign: 'center', padding: '40px 0' }}>
            <EmptyState description={`加载失败：${error}`} />
            <Button color="primary" size="small" onClick={fetchOrders} style={{ marginTop: 16 }}>
              重试
            </Button>
          </div>
        )}

        {!loading && !error && orders.length === 0 && (
          <EmptyState description="暂无待抢工单" />
        )}

        {!loading && !error && orders.length > 0 && (
          <Space direction="vertical" block style={{ width: '100%' }}>
            {orders.map((order) => {
              const style = priorityStyle(order.priorityNum);
              return (
                <Card key={order.id} title={order.orderNo}>
                  <div style={{ marginBottom: 12 }}>
                    <div style={{ fontWeight: 600, marginBottom: 8 }}>{order.title}</div>
                    <Tag color="primary" style={{ borderColor: style.color, color: style.color }}>
                      {style.text} · P{order.priorityNum ?? 5}
                    </Tag>
                  </div>
                  <Button
                    color="primary"
                    block
                    size="small"
                    onClick={() => handleClaim(order)}
                  >
                    抢单
                  </Button>
                </Card>
              );
            })}
          </Space>
        )}
      </div>
    </div>
  );
};

export default OrderList;
