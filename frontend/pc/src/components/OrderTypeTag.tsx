import React from 'react';
import { Tag } from 'antd';
import { ORDER_TYPES } from '@/utils/constants';

interface OrderTypeTagProps {
  type: number;
}

const typeColors: Record<number, string> = {
  1: 'blue',
  2: 'cyan',
  3: 'geekblue',
  4: 'purple',
  5: 'orange',
};

const OrderTypeTag: React.FC<OrderTypeTagProps> = ({ type }) => {
  const text = ORDER_TYPES[type];
  return <Tag color={typeColors[type] || 'default'}>{text || type}</Tag>;
};

export default OrderTypeTag;
