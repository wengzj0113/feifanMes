import React from 'react';
import { ErrorBlock } from 'antd-mobile';

interface EmptyStateProps {
  description?: string;
}

const EmptyState: React.FC<EmptyStateProps> = ({
  description = '暂无数据',
}) => {
  return (
    <div style={{ padding: '60px 0' }}>
      <ErrorBlock
        description={
          <span style={{ fontSize: '14px', color: '#999' }}>{description}</span>
        }
      />
    </div>
  );
};

export default EmptyState;
