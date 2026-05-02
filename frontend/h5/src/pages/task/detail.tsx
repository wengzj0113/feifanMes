import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card,
  Button,
  DotLoading,
  Toast,
  Steps,
  Grid,
} from 'antd-mobile';
import dayjs from 'dayjs';
import StatusBadge from '@/components/StatusBadge';
import { taskApi } from '@/services/api';
import { useModeStore } from '@/stores/modeStore';
import type { WorkOrder } from '@/types';

const STATUS_STEPS: Record<string, number> = {
  pending: 0,
  claimed: 1,
  in_progress: 2,
  pending_qc: 3,
  completed: 4,
};

const TaskDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const mode = useModeStore((s) => s.mode);
  const [order, setOrder] = useState<WorkOrder | null>(null);
  const [loading, setLoading] = useState(true);
  const [actionLoading, setActionLoading] = useState(false);

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    setLoading(true);
    taskApi
      .detail(Number(id))
      .then((data) => { if (!cancelled) setOrder(data); })
      .catch(() => { if (!cancelled) Toast.show({ content: '加载失败', position: 'center' }); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [id]);

  const handleStart = async () => {
    if (!order) return;
    setActionLoading(true);
    try {
      await taskApi.start(order.id);
      Toast.show({ content: '开工成功', position: 'center' });
      navigate(`/report?orderId=${order.id}`);
    } catch {
      Toast.show({ content: '操作失败', position: 'center' });
    } finally {
      setActionLoading(false);
    }
  };

  const handleReport = () => {
    if (!order) return;
    navigate(`/report?orderId=${order.id}`);
  };

  const handleRework = async () => {
    if (!order) return;
    setActionLoading(true);
    try {
      await taskApi.rework(order.id);
      Toast.show({ content: '已重新开工', position: 'center' });
      setOrder({ ...order, status: 'in_progress' });
    } catch {
      Toast.show({ content: '操作失败', position: 'center' });
    } finally {
      setActionLoading(false);
    }
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '80px 0' }}>
        <DotLoading color="#1677ff" />
      </div>
    );
  }

  if (!order) {
    return (
      <div style={{ textAlign: 'center', padding: '80px 0', color: '#999', fontSize: '14px' }}>
        工单不存在
      </div>
    );
  }

  const currentStep = STATUS_STEPS[order.status] ?? 0;

  return (
    <div style={{ paddingBottom: '80px', backgroundColor: '#f5f5f5', minHeight: '100%' }}>
      {/* Status Timeline */}
      <Card style={{ margin: '12px', borderRadius: '12px' }}>
        <Steps current={currentStep} direction="horizontal">
          <Steps.Step title="待领取" />
          <Steps.Step title="已领取" />
          <Steps.Step title="执行中" />
          <Steps.Step title="待质检" />
          <Steps.Step title="已完成" />
        </Steps>
      </Card>

      {/* Task Info */}
      <Card style={{ margin: '12px', borderRadius: '12px' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
          <span style={{ fontSize: '18px', fontWeight: 700 }}>{order.title}</span>
          <StatusBadge status={order.status} size="large" />
        </div>

        <Grid columns={2} gap={8}>
          <Grid.Item>
            <div style={labelStyle}>工单编号</div>
            <div style={valueStyle}>{order.orderNo}</div>
          </Grid.Item>
          <Grid.Item>
            <div style={labelStyle}>工单类型</div>
            <div style={valueStyle}>
              {order.orderType === 'urgent' ? '紧急' : order.orderType === 'rework' ? '返工' : '普通'}
            </div>
          </Grid.Item>
          <Grid.Item>
            <div style={labelStyle}>计划数量</div>
            <div style={valueStyle}>{order.quantity}</div>
          </Grid.Item>
          <Grid.Item>
            <div style={labelStyle}>已完成</div>
            <div style={valueStyle}>{order.completedQty}</div>
          </Grid.Item>
          {order.materialName && (
            <Grid.Item>
              <div style={labelStyle}>物料</div>
              <div style={valueStyle}>{order.materialName}</div>
            </Grid.Item>
          )}
          {order.department && (
            <Grid.Item>
              <div style={labelStyle}>部门</div>
              <div style={valueStyle}>{order.department}</div>
            </Grid.Item>
          )}
        </Grid>

        {(order.planStartDate || order.planEndDate) && (
          <div style={{ marginTop: '12px', paddingTop: '12px', borderTop: '1px solid #f0f0f0' }}>
            <div style={{ fontSize: '13px', color: '#999', marginBottom: '4px' }}>计划时间</div>
            <div style={{ fontSize: '14px', color: '#333' }}>
              {order.planStartDate ? dayjs(order.planStartDate).format('MM-DD HH:mm') : '--'}
              {' ~ '}
              {order.planEndDate ? dayjs(order.planEndDate).format('MM-DD HH:mm') : '--'}
            </div>
          </div>
        )}

        {order.description && (
          <div style={{ marginTop: '12px', paddingTop: '12px', borderTop: '1px solid #f0f0f0' }}>
            <div style={{ fontSize: '13px', color: '#999', marginBottom: '4px' }}>备注</div>
            <div style={{ fontSize: '14px', color: '#333', lineHeight: '22px' }}>{order.description}</div>
          </div>
        )}
      </Card>

      {/* Bottom Action Bar */}
      <div
        style={{
          position: 'fixed',
          bottom: 0,
          left: 0,
          right: 0,
          padding: '12px 16px',
          paddingBottom: 'calc(12px + env(safe-area-inset-bottom, 0px))',
          backgroundColor: '#fff',
          borderTop: '1px solid #eee',
          boxShadow: '0 -2px 8px rgba(0,0,0,0.06)',
        }}
      >
        {order.status === 'claimed' && (
          <Button
            block
            size="large"
            loading={actionLoading}
            onClick={handleStart}
            style={{
              height: '48px',
              backgroundColor: '#00b578',
              color: '#fff',
              fontSize: '17px',
              fontWeight: 700,
              borderRadius: '10px',
              border: 'none',
            }}
          >
            扫码开工
          </Button>
        )}
        {order.status === 'in_progress' && (
          <Button
            block
            size="large"
            onClick={handleReport}
            style={{
              height: '48px',
              backgroundColor: '#1677ff',
              color: '#fff',
              fontSize: '17px',
              fontWeight: 700,
              borderRadius: '10px',
              border: 'none',
            }}
          >
            报工
          </Button>
        )}
        {order.status === 'rework' && (
          <Button
            block
            size="large"
            loading={actionLoading}
            onClick={handleRework}
            style={{
              height: '48px',
              backgroundColor: '#ff8f1f',
              color: '#fff',
              fontSize: '17px',
              fontWeight: 700,
              borderRadius: '10px',
              border: 'none',
            }}
          >
            重新开工
          </Button>
        )}
      </div>
    </div>
  );
};

const labelStyle: React.CSSProperties = {
  fontSize: '12px',
  color: '#999',
  marginBottom: '2px',
};

const valueStyle: React.CSSProperties = {
  fontSize: '14px',
  color: '#333',
  fontWeight: 500,
};

export default TaskDetailPage;
