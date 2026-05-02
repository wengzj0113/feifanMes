import React from 'react';
import { Tag } from 'antd-mobile';
import type { WorkOrderStatus } from '@/types';
import { WORK_ORDER_STATUS_MAP } from '@/types';

interface StatusBadgeProps {
  status: WorkOrderStatus;
  size?: 'small' | 'large';
}

const StatusBadge: React.FC<StatusBadgeProps> = ({ status, size = 'small' }) => {
  const config = WORK_ORDER_STATUS_MAP[status];
  if (!config) return null;

  return (
    <Tag
      color={config.color}
      style={{
        fontSize: size === 'large' ? '16px' : '13px',
        padding: size === 'large' ? '6px 16px' : '2px 8px',
        borderRadius: '4px',
        fontWeight: 600,
        lineHeight: size === 'large' ? '24px' : '20px',
      }}
    >
      {config.label}
    </Tag>
  );
};

export default StatusBadge;
