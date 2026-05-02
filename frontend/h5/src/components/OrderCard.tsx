import React from 'react';
import { Card, Button, Tag } from 'antd-mobile';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';
import StatusBadge from './StatusBadge';
import { useModeStore } from '@/stores/modeStore';
import type { WorkOrder } from '@/types';
import { PRIORITY_MAP } from '@/types';

dayjs.extend(relativeTime);
dayjs.locale('zh-cn');

interface OrderCardProps {
  order: WorkOrder;
  onAction?: (order: WorkOrder) => void;
  actionLabel?: string;
  actionColor?: string;
  onClick?: (order: WorkOrder) => void;
}

const OrderCard: React.FC<OrderCardProps> = ({
  order,
  onAction,
  actionLabel = '抢单',
  actionColor = '#ff3141',
  onClick,
}) => {
  const mode = useModeStore((s) => s.mode);
  const priority = PRIORITY_MAP[order.priority];

  const handleAction = (e: React.MouseEvent) => {
    e.stopPropagation();
    onAction?.(order);
  };

  if (mode === 'simple') {
    return (
      <Card
        style={{
          margin: '8px 12px',
          borderRadius: '12px',
          overflow: 'hidden',
          borderLeft: `4px solid ${priority.color}`,
        }}
        onClick={() => onClick?.(order)}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '8px' }}>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '4px' }}>
              <Tag
                color={order.orderType === 'urgent' ? '#ff3141' : order.orderType === 'rework' ? '#ff8f1f' : '#1677ff'}
                style={{ fontSize: '11px', padding: '1px 6px', borderRadius: '3px' }}
              >
                {order.orderType === 'urgent' ? '紧急' : order.orderType === 'rework' ? '返工' : '普通'}
              </Tag>
              <span style={{ fontSize: '11px', color: '#999' }}>{order.orderNo}</span>
            </div>
            <div style={{ fontSize: '16px', fontWeight: 700, marginBottom: '4px', lineHeight: '24px' }}>
              {order.title}
            </div>
            <div style={{ fontSize: '12px', color: '#666' }}>
              数量: {order.quantity} | {dayjs(order.createdAt).fromNow()}
            </div>
          </div>
          <StatusBadge status={order.status} size="large" />
        </div>
        {order.canGrab && onAction && (
          <Button
            block
            size="large"
            style={{
              marginTop: '10px',
              backgroundColor: actionColor,
              color: '#fff',
              borderRadius: '8px',
              fontSize: '18px',
              fontWeight: 700,
              height: '48px',
              border: 'none',
            }}
            onClick={handleAction}
          >
            {actionLabel}
          </Button>
        )}
        {(order.canReport || order.canStart) && onAction && (
          <Button
            block
            size="large"
            style={{
              marginTop: '10px',
              backgroundColor: order.canStart ? '#00b578' : '#1677ff',
              color: '#fff',
              borderRadius: '8px',
              fontSize: '16px',
              fontWeight: 700,
              height: '48px',
              border: 'none',
            }}
            onClick={handleAction}
          >
            {order.canStart ? '扫码开工' : '报工'}
          </Button>
        )}
      </Card>
    );
  }

  // Detail mode
  return (
    <Card
      style={{ margin: '8px 12px', borderRadius: '12px', overflow: 'hidden' }}
      onClick={() => onClick?.(order)}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
          <Tag
            color={priority.color}
            style={{ fontSize: '11px', padding: '1px 6px', borderRadius: '3px' }}
          >
            {priority.label}
          </Tag>
          <StatusBadge status={order.status} />
        </div>
        <span style={{ fontSize: '12px', color: '#999' }}>{order.orderNo}</span>
      </div>

      <div style={{ fontSize: '15px', fontWeight: 600, marginBottom: '8px', lineHeight: '22px' }}>
        {order.title}
      </div>

      {order.description && (
        <div style={{ fontSize: '13px', color: '#666', marginBottom: '8px', lineHeight: '20px' }}>
          {order.description}
        </div>
      )}

      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr',
          gap: '4px 12px',
          fontSize: '13px',
          color: '#666',
          marginBottom: '8px',
        }}
      >
        {order.department && <div>部门: {order.department}</div>}
        {order.materialName && <div>物料: {order.materialName}</div>}
        <div>数量: {order.quantity}</div>
        {order.assigneeName && <div>负责人: {order.assigneeName}</div>}
        {order.planStartDate && <div>计划开始: {order.planStartDate}</div>}
        {order.planEndDate && <div>计划结束: {order.planEndDate}</div>}
      </div>

      {order.quantity > 0 && (
        <div style={{ marginTop: '4px' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: '12px', color: '#666', marginBottom: '4px' }}>
            <span>进度: {order.completedQty}/{order.quantity}</span>
            <span>{Math.round((order.completedQty / order.quantity) * 100)}%</span>
          </div>
          <div
            style={{
              height: '8px',
              backgroundColor: '#f0f0f0',
              borderRadius: '4px',
              overflow: 'hidden',
            }}
          >
            <div
              style={{
                height: '100%',
                width: `${(order.completedQty / order.quantity) * 100}%`,
                backgroundColor: order.status === 'completed' ? '#00b578' : '#1677ff',
                borderRadius: '4px',
                transition: 'width 0.3s ease',
              }}
            />
          </div>
        </div>
      )}

      {onAction && (order.canGrab || order.canReport || order.canStart) && (
        <Button
          block
          size="large"
          style={{
            marginTop: '12px',
            backgroundColor: order.canGrab ? actionColor : order.canStart ? '#00b578' : '#1677ff',
            color: '#fff',
            borderRadius: '8px',
            fontSize: '16px',
            fontWeight: 700,
            height: '44px',
            border: 'none',
          }}
          onClick={handleAction}
        >
          {order.canGrab ? actionLabel : order.canStart ? '扫码开工' : '报工'}
        </Button>
      )}
    </Card>
  );
};

export default OrderCard;
