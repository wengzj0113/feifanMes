import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Row, Col, Card, Statistic, Table, Button, Progress, Space, Spin, message, Empty } from 'antd';
import {
  FileTextOutlined,
  ThunderboltOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  PlusOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import type { WorkOrder } from '@/types';
import { dashboardApi } from '@/services/api';
import StatusTag from '@/components/StatusTag';
import OrderTypeTag from '@/components/OrderTypeTag';
import { formatDateTime } from '@/utils/helpers';
import { ORDER_STATUS } from '@/utils/constants';

const DashboardPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [stats, setStats] = useState<Record<string, number>>({});
  const [recentOrders, setRecentOrders] = useState<WorkOrder[]>([]);

  useEffect(() => {
    let cancelled = false;
    const fetchData = async () => {
      setLoading(true);
      try {
        const statsData = await dashboardApi.stats();
        if (!cancelled) setStats(statsData.data ?? {});
      } catch {
        // stats may not be available yet
      }
      try {
        const ordersData = await dashboardApi.recentOrders();
        if (!cancelled) setRecentOrders(ordersData);
      } catch {
        // recent orders not yet implemented
      }
      if (!cancelled) setLoading(false);
    };
    fetchData();
    return () => { cancelled = true; };
  }, []);

  const statusDistribution = Object.entries(ORDER_STATUS).map(([key, config]) => ({
    status: Number(key),
    label: config.text,
    color: config.color,
    value: stats[`status_${key}`] || 0,
  }));

  const columns = [
    {
      title: '工单编号',
      dataIndex: 'orderNo',
      key: 'orderNo',
      width: 160,
      render: (no: string, record: WorkOrder) => (
        <a onClick={() => navigate(`/work-orders/${record.id}`)}>{no}</a>
      ),
    },
    { title: '标题', dataIndex: 'title', key: 'title', ellipsis: true },
    {
      title: '类型',
      dataIndex: 'orderType',
      key: 'orderType',
      width: 120,
      render: (type: number) => <OrderTypeTag type={type} />,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: number) => <StatusTag status={status} />,
    },
    {
      title: '负责人',
      dataIndex: 'assigneeName',
      key: 'assigneeName',
      width: 100,
      render: (name: string) => name || '-',
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 160,
      render: (date: string) => formatDateTime(date),
    },
  ];

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: 80 }}>
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable onClick={() => navigate('/work-orders')}>
            <Statistic title="今日工单" value={stats.todayOrders || 0} prefix={<FileTextOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable onClick={() => navigate('/work-orders?status=4')}>
            <Statistic
              title="进行中"
              value={stats.inProgress || 0}
              prefix={<SyncOutlined />}
              valueStyle={{ color: '#1677ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable onClick={() => navigate('/quality')}>
            <Statistic
              title="待质检"
              value={stats.pendingQC || 0}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable>
            <Statistic
              title="超时工单"
              value={stats.overdue || 0}
              prefix={<WarningOutlined />}
              valueStyle={{ color: stats.overdue > 0 ? '#ff4d4f' : undefined }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable onClick={() => navigate('/work-orders/pool')}>
            <Statistic
              title="抢单池"
              value={stats.poolCount || 0}
              prefix={<ThunderboltOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={4}>
          <Card hoverable onClick={() => navigate('/report')}>
            <Statistic
              title="待报工"
              value={stats.pendingReport || 0}
              prefix={<ClockCircleOutlined />}
              valueStyle={{ color: '#13c2c2' }}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={16}>
          <Card
            title="最近工单"
            extra={
              <Space>
                <Button size="small" icon={<PlusOutlined />} onClick={() => navigate('/work-orders/create')}>
                  新建工单
                </Button>
                <Button size="small" onClick={() => navigate('/work-orders')}>
                  查看全部
                </Button>
              </Space>
            }
          >
            <Table
              dataSource={recentOrders}
              columns={columns}
              rowKey="id"
              pagination={false}
              size="small"
              locale={{ emptyText: <Empty description="暂无工单数据" /> }}
            />
          </Card>
        </Col>
        <Col xs={24} lg={8}>
          <Card title="工单状态分布">
            {statusDistribution.filter((s) => s.value > 0).length === 0 ? (
              <Empty description="暂无数据" />
            ) : (
              <div style={{ padding: '8px 0' }}>
                {statusDistribution
                  .filter((s) => s.value > 0)
                  .map((s) => (
                    <div key={s.status} style={{ marginBottom: 12 }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                        <span>{s.label}</span>
                        <span>{s.value}</span>
                      </div>
                      <Progress
                        percent={Math.round(
                          (s.value / Math.max(1, statusDistribution.reduce((a, b) => a + b.value, 0))) * 100,
                        )}
                        showInfo={false}
                        strokeColor={s.color}
                        size="small"
                      />
                    </div>
                  ))}
              </div>
            )}
          </Card>
          <div style={{ marginTop: 16 }}>
            <Card title="快捷操作">
              <Space direction="vertical" style={{ width: '100%' }}>
                <Button type="primary" block icon={<PlusOutlined />} onClick={() => navigate('/work-orders/create')}>
                  新建工单
                </Button>
                <Button block icon={<ThunderboltOutlined />} onClick={() => navigate('/work-orders/pool')}>
                  抢单池
                </Button>
                <Button block icon={<CheckCircleOutlined />} onClick={() => navigate('/quality')}>
                  质检管理
                </Button>
              </Space>
            </Card>
          </div>
        </Col>
      </Row>
    </div>
  );
};

const SyncOutlined = () => (
  <svg viewBox="64 64 896 896" width="1em" height="1em" fill="currentColor">
    <path d="M168 504.2c1-43.7 10-86.1 26.9-126 17.3-41 42.1-77.7 73.7-109.4S337 212.3 378 195c42.4-18.2 87.4-27 133.9-27s91.5 8.8 133.9 27c40.6 17.5 77.5 42.1 109.1 73.8 9.9 9.9 19.2 20.4 27.8 31.4l-60.2 47a8 8 0 003 13.9l175.7 43c5 1.2 9.9-2.6 9.9-7.7l.8-180.9c0-6.7-7.4-10.5-12.9-6.8l-56.4 44.1C765.8 155.1 646.2 92 511.8 92 282.7 92 96.3 275.6 92 503.8a8 8 0 008 8.2h60c4.1 0 7.5-3.1 8-7.8zm756 7.8h-60c-4.1 0-7.5 3.1-8 7.8-1 43.7-10 86.1-26.9 126-17.3 41-42.1 77.8-73.7 109.4S687 811.7 646 829c-42.4 18.2-87.4 27-133.9 27s-91.5-8.8-133.9-27c-40.6-17.5-77.5-42.1-109.1-73.8-9.9-9.9-19.2-20.4-27.8-31.4l60.2-47a8 8 0 00-3-13.9l-175.7-43c-5-1.2-9.9 2.6-9.9 7.7l-.8 180.9c0 6.7 7.4 10.5 12.9 6.8l56.4-44.1C258.2 868.9 377.8 932 512.2 932c229.1 0 415.5-183.6 419.8-411.8a8 8 0 00-8-8.2z" />
  </svg>
);

export default DashboardPage;
