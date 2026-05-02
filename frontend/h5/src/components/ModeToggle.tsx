import React from 'react';
import { Switch } from 'antd-mobile';
import { useModeStore } from '@/stores/modeStore';

const ModeToggle: React.FC = () => {
  const { mode, toggle } = useModeStore();

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: '6px',
        fontSize: '12px',
        color: '#666',
      }}
    >
      <span style={{ fontWeight: mode === 'simple' ? 700 : 400, color: mode === 'simple' ? '#1677ff' : '#999' }}>
        精简
      </span>
      <Switch
        checked={mode === 'detail'}
        onChange={toggle}
        style={{
          '--checked-color': '#1677ff',
          '--height': '22px',
          '--width': '40px',
        } as React.CSSProperties}
      />
      <span style={{ fontWeight: mode === 'detail' ? 700 : 400, color: mode === 'detail' ? '#1677ff' : '#999' }}>
        详情
      </span>
    </div>
  );
};

export default ModeToggle;
