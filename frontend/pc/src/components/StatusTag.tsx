import React, { useMemo } from 'react';
import { Tag } from 'antd';
import { ORDER_STATUS } from '@/utils/constants';
import { useDict } from '@/hooks/useDict';

interface StatusTagProps {
  status: number;
}

// Mapping from numeric status to dict item_code
const STATUS_TO_CODE: Record<number, string> = {
  1: 'DRAFT',
  2: 'PUBLISHED',
  3: 'CLAIMED',
  4: 'IN_PROGRESS',
  5: 'COMPLETED',
  6: 'REWORK',
  7: 'CLOSED',
  8: 'CANCELLED',
  9: 'ADMIN_REVIEW',
};

/** Color mapping for status tags (kept local as it's UI-only concern). */
const STATUS_COLORS: Record<string, string> = {
  DRAFT: 'default',
  PUBLISHED: 'blue',
  CLAIMED: 'cyan',
  IN_PROGRESS: 'processing',
  COMPLETED: 'success',
  REWORK: 'red',
  CLOSED: 'success',
  CANCELLED: 'default',
  ADMIN_REVIEW: 'warning',
};

const StatusTag: React.FC<StatusTagProps> = ({ status }) => {
  const dictCode = STATUS_TO_CODE[status];
  const { getItemName } = useDict('ORDER_STATUS');

  const displayText = useMemo(() => {
    // Try dict-driven lookup first
    if (dictCode) {
      const name = getItemName(dictCode);
      if (name !== dictCode) return name;
    }
    // Fallback to hardcoded constants
    const config = ORDER_STATUS[status];
    return config?.text ?? String(status);
  }, [status, dictCode, getItemName]);

  const color = dictCode ? STATUS_COLORS[dictCode] ?? 'default' : 'default';

  return <Tag color={color}>{displayText}</Tag>;
};

export default StatusTag;
