import React from 'react';
import { Timeline } from 'antd';
import { CheckCircleOutlined, ClockCircleOutlined, CloseCircleOutlined, SyncOutlined } from '@ant-design/icons';
import type { StatusLog } from '@/types';
import { ORDER_STATUS } from '@/utils/constants';
import { formatDateTime } from '@/utils/helpers';

interface StatusTimelineProps {
  logs: StatusLog[];
  loading?: boolean;
}

const getIcon = (toStatus: number) => {
  if (toStatus === 7) return <CheckCircleOutlined />;
  if (toStatus === 6 || toStatus === 8) return <CloseCircleOutlined />;
  if (toStatus === 4) return <SyncOutlined />;
  return <ClockCircleOutlined />;
};

const getColor = (toStatus: number) => {
  if (toStatus === 7) return 'green';
  if (toStatus === 6 || toStatus === 8) return 'red';
  if (toStatus === 4) return 'blue';
  return 'gray';
};

const StatusTimeline: React.FC<StatusTimelineProps> = ({ logs, loading }) => {
  if (loading) {
    return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>加载中...</div>;
  }

  if (!logs || logs.length === 0) {
    return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>暂无状态变更记录</div>;
  }

  const items = logs.map((log) => ({
    key: log.id,
    color: getColor(log.toStatus),
    dot: getIcon(log.toStatus),
    children: (
      <div>
        <div style={{ fontWeight: 500 }}>
          {ORDER_STATUS[log.fromStatus]?.text || log.fromStatus} → {ORDER_STATUS[log.toStatus]?.text || log.toStatus}
        </div>
        <div style={{ fontSize: 12, color: '#999' }}>
          {log.operatorName} · {formatDateTime(log.createdAt)}
          {log.remark && <div style={{ marginTop: 2 }}>备注: {log.remark}</div>}
        </div>
      </div>
    ),
  }));

  return <Timeline items={items} />;
};

export default StatusTimeline;
