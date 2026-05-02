import React, { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Card, Row, Col, Button, Tag, Space, Select, message, Spin, Empty, Tooltip, Statistic, Badge } from 'antd';
import { ThunderboltOutlined, FieldTimeOutlined, TeamOutlined, FireOutlined } from '@ant-design/icons';
import type { WorkOrder } from '@/types';
import { workOrderApi } from '@/services/api';
import OrderTypeTag from '@/components/OrderTypeTag';
import { ORDER_TYPE_OPTIONS, PRIORITY_MAP } from '@/utils/constants';
import { formatDateTime, getPriorityColor, getTimeRemaining } from '@/utils/helpers';

const PoolPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [grabbing, setGrabbing] = useState<number | null>(null);
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [filter, setFilter] = useState<string | undefined>(undefined);

  const fetchPool = useCallback(async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = {};
      if (filter) params.orderType = filter;
      const result = await workOrderApi.pool(params);
      setOrders(result.data?.data ?? []);
    } catch {
      message.error('获取抢单池失败');
    } finally {
      setLoading(false);
    }
  }, [filter]);

  useEffect(() => {
    fetchPool();
    const timer = setInterval(fetchPool, 30000);
    return () => clearInterval(timer);
  }, [fetchPool]);

  const handleGrab = async (id: number) => {
    setGrabbing(id);
    try {
      await workOrderApi.grab(id);
      message.success('抢单成功');
      fetchPool();
    } catch {
      message.error('抢单失败，可能已被他人抢走');
    } finally {
      setGrabbing(null);
    }
  };

  const getPriorityBadge = (priority: number) => {
    // Updated to full 10-level per UI规范V1.0 (1-3 gray, 4-6 blue, 7-8 orange, 9-10 red)
    if (priority >= 9) return { count: 10, color: '#EA4335', text: '最高', className: 'priority-flash' };
    if (priority >= 7) return { count: 8, color: '#FF9800', text: '紧急' };
    if (priority >= 4) return { count: 5, color: '#1A73E8', text: '中等' };
    return { count: 1, color: '#9E9E9E', text: '普通' };
  };

  return (
    <div>
      <Card style={{ marginBottom: 16 }}>
        <Space>
          <span style={{ fontWeight: 500 }}>按类型筛选：</span>
          <Select
            placeholder="全部类型"
            allowClear
            style={{ width: 200 }}
            value={filter}
            onChange={(val) => setFilter(val)}
            options={[{ value: undefined, label: '全部类型' }, ...ORDER_TYPE_OPTIONS]}
          />
          <Button onClick={fetchPool} loading={loading}>刷新</Button>
        </Space>
      </Card>

      {loading ? (
        <div style={{ textAlign: 'center', padding: 80 }}>
          <Spin size="large" />
        </div>
      ) : orders.length === 0 ? (
        <Card>
          <Empty description="抢单池暂无工单，请稍后再来" />
        </Card>
      ) : (
        <Row gutter={[16, 16]}>
          {orders.map((order) => {
            const badge = getPriorityBadge(order.priority);
            return (
              <Col xs={24} sm={12} lg={8} xl={6} key={order.id}>
                <Badge.Ribbon text={badge.text} color={badge.color}>
                  <Card
                    hoverable
                    actions={[
                      <Tooltip title="查看详情" key="view">
                        <Button type="link" size="small" onClick={() => navigate(`/work-orders/${order.id}`)}>
                          详情
                        </Button>
                      </Tooltip>,
                      <Button
                        type="primary"
                        size="small"
                        key="grab"
                        icon={<ThunderboltOutlined />}
                        loading={grabbing === order.id}
                        onClick={() => handleGrab(order.id)}
                      >
                        抢单
                      </Button>,
                    ]}
                  >
                    <Card.Meta
                      title={
                        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                          <span style={{ fontSize: 14, fontWeight: 500, flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                            {order.title}
                          </span>
                        </div>
                      }
                      description={
                        <div>
                          <div style={{ marginBottom: 8 }}>
                            <OrderTypeTag type={order.orderType} />
                            <Tag color={getPriorityColor(order.priority)}>
                              {PRIORITY_MAP[order.priority]?.text || order.priority}
                            </Tag>
                          </div>
                          <div style={{ fontSize: 12, color: '#666', marginBottom: 4 }}>
                            <TeamOutlined style={{ marginRight: 4 }} />
                            {order.deptName || '未分配部门'}
                          </div>
                          <div style={{ fontSize: 12, color: '#666', marginBottom: 4 }}>
                            <FieldTimeOutlined style={{ marginRight: 4 }} />
                            发布时间: {formatDateTime(order.createdAt)}
                          </div>
                          <div style={{ fontSize: 12, color: '#666' }}>
                            <FireOutlined style={{ marginRight: 4 }} />
                            数量: {order.quantity} {order.unit}
                          </div>
                          <div style={{ marginTop: 8, fontSize: 12, color: order.planEnd && new Date(order.planEnd) < new Date() ? '#ff4d4f' : '#999' }}>
                            计划结束: {formatDateTime(order.planEnd)}
                          </div>
                        </div>
                      }
                    />
                  </Card>
                </Badge.Ribbon>
              </Col>
            );
          })}
        </Row>
      )}
    </div>
  );
};

export default PoolPage;
