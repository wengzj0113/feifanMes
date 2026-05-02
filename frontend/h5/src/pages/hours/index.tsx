import React, { useState, useEffect } from 'react';
import { Card, List, Button, DotLoading, Toast, Picker } from 'antd-mobile';
import type { PickerValue } from 'antd-mobile/es/components/picker';
import dayjs from 'dayjs';
import EmptyState from '@/components/EmptyState';
import { hoursApi } from '@/services/api';
import type { MonthlyHours } from '@/types';

const generateMonthColumns = () => {
  const now = dayjs();
  const columns = [];
  for (let i = -6; i <= 0; i++) {
    const m = now.add(i, 'month');
    columns.push({
      label: m.format('YYYY年MM月'),
      value: m.format('YYYY-MM'),
    });
  }
  return [columns];
};

const HoursPage: React.FC = () => {
  const [data, setData] = useState<MonthlyHours | null>(null);
  const [loading, setLoading] = useState(true);
  const [currentMonth, setCurrentMonth] = useState(dayjs().format('YYYY-MM'));
  const [pickerVisible, setPickerVisible] = useState(false);

  const monthColumns = generateMonthColumns();

  const fetchHours = async (yearMonth: string) => {
    setLoading(true);
    try {
      const res = await hoursApi.getMonthly(yearMonth);
      setData(res);
    } catch {
      console.warn('[hours] fetch failed');
      setData(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchHours(currentMonth);
  }, [currentMonth]);

  const handleMonthChange = (value: PickerValue[]) => {
    setCurrentMonth(value[0] as string);
    setPickerVisible(false);
  };

  return (
    <div style={{ backgroundColor: '#f5f5f5', minHeight: '100%' }}>
      {/* Month Selector */}
      <div
        style={{
          padding: '12px 16px',
          display: 'flex',
          justifyContent: 'center',
        }}
      >
        <Button
          fill="none"
          onClick={() => setPickerVisible(true)}
          style={{ fontSize: '16px', fontWeight: 600, color: '#333' }}
        >
          {dayjs(currentMonth).format('YYYY年MM月')} ▾
        </Button>
      </div>

      <Picker
        columns={monthColumns}
        visible={pickerVisible}
        onClose={() => setPickerVisible(false)}
        value={[currentMonth]}
        onConfirm={handleMonthChange}
      />

      {/* Total Hours */}
      <Card style={{ margin: '0 12px 12px', borderRadius: '12px' }}>
        <div style={{ textAlign: 'center', padding: '16px 0' }}>
          <div style={{ fontSize: '13px', color: '#999', marginBottom: '8px' }}>
            本月累计工时
          </div>
          <div style={{ fontSize: '48px', fontWeight: 700, color: '#1677ff', lineHeight: 1 }}>
            {data?.totalHours ?? '--'}
          </div>
          <div style={{ fontSize: '14px', color: '#666', marginTop: '4px' }}>小时</div>
        </div>
      </Card>

      {/* Daily Breakdown */}
      <div style={{ padding: '0 12px' }}>
        {loading ? (
          <div style={{ textAlign: 'center', padding: '40px 0' }}>
            <DotLoading color="#1677ff" />
          </div>
        ) : !data || data.dailyRecords.length === 0 ? (
          <EmptyState description="暂无工时记录" />
        ) : (
          <List style={{ '--border-inner': 'none', '--border-top': 'none', '--border-bottom': 'none', borderRadius: '12px', overflow: 'hidden' } as React.CSSProperties}>
            {data.dailyRecords.map((record) => (
              <List.Item
                key={record.date}
                description={
                  <span style={{ fontSize: '12px', color: '#999' }}>
                    {record.orderCount} 个工单
                  </span>
                }
                extra={
                  <span style={{ fontSize: '16px', fontWeight: 600, color: '#333' }}>
                    {record.hours}h
                  </span>
                }
                style={{
                  backgroundColor: '#fff',
                  '--padding-left': '16px',
                  '--padding-right': '16px',
                } as React.CSSProperties}
              >
                <span style={{ fontSize: '14px', color: '#333' }}>
                  {record.date}
                </span>
              </List.Item>
            ))}
          </List>
        )}
      </div>
    </div>
  );
};

export default HoursPage;
