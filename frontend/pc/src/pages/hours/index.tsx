import React, { useEffect, useState } from 'react';
import {
  Card, Table, Button, Space, Modal, Input, InputNumber, DatePicker, message, Tag, Spin, Empty, Statistic, Row, Col,
} from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import type { WorkHour } from '@/types';
import { workHourApi } from '@/services/api';
import { formatDate } from '@/utils/helpers';
import dayjs from 'dayjs';

const HoursPage: React.FC = () => {
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<WorkHour[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [month, setMonth] = useState(dayjs().format('YYYY-MM'));
  const [addModalOpen, setAddModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [formData, setFormData] = useState({
    orderId: undefined as number | undefined,
    date: dayjs().format('YYYY-MM-DD'),
    hours: 8,
    remark: '',
  });

  useEffect(() => {
    fetchData();
  }, [page, month]);

  const fetchData = async () => {
    setLoading(true);
    try {
      const result = await workHourApi.list({
        page,
        pageSize,
        month,
      });
      setData(result.data?.data ?? []);
      setTotal(result.data?.total ?? 0);
    } catch {
      message.error('获取工时数据失败');
    } finally {
      setLoading(false);
    }
  };

  const handleAdd = async () => {
    if (!formData.orderId) {
      message.error('请选择工单');
      return;
    }
    setSubmitting(true);
    try {
      await workHourApi.create({
        orderId: formData.orderId,
        date: formData.date,
        hours: formData.hours,
        remark: formData.remark || undefined,
      } as Partial<WorkHour>);
      message.success('添加工时成功');
      setAddModalOpen(false);
      setFormData({
        orderId: undefined,
        date: dayjs().format('YYYY-MM-DD'),
        hours: 8,
        remark: '',
      });
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '添加工时失败');
    } finally {
      setSubmitting(false);
    }
  };

  const columns = [
    {
      title: '员工',
      dataIndex: 'userName',
      key: 'userName',
      width: 100,
    },
    {
      title: '工单编号',
      dataIndex: 'orderNo',
      key: 'orderNo',
      width: 150,
    },
    {
      title: '日期',
      dataIndex: 'date',
      key: 'date',
      width: 120,
      render: (d: string) => formatDate(d),
    },
    {
      title: '工时(h)',
      dataIndex: 'hours',
      key: 'hours',
      width: 80,
      render: (h: number) => <Tag color="blue">{h}h</Tag>,
    },
    {
      title: '备注',
      dataIndex: 'remark',
      key: 'remark',
      ellipsis: true,
      render: (r: string) => r || '-',
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 150,
      render: (d: string) => formatDate(d),
    },
  ];

  const totalHours = data.reduce((sum, item) => sum + item.hours, 0);

  return (
    <div>
      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col span={6}>
          <Card size="small">
            <Statistic title="本月总工时" value={totalHours} suffix="h" />
          </Card>
        </Col>
        <Col span={6}>
          <Card size="small">
            <Statistic title="本月记录数" value={total} suffix="条" />
          </Card>
        </Col>
      </Row>

      <Card
        title="工时管理"
        extra={
          <Space>
            <DatePicker
              value={dayjs(month)}
              picker="month"
              onChange={(d) => {
                if (d) {
                  setMonth(d.format('YYYY-MM'));
                  setPage(1);
                }
              }}
            />
            <Button type="primary" icon={<PlusOutlined />} onClick={() => setAddModalOpen(true)}>
              记录工时
            </Button>
          </Space>
        }
      >
        <Table
          dataSource={data}
          columns={columns}
          rowKey="id"
          loading={loading}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t) => `共 ${t} 条`,
            onChange: setPage,
          }}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无工时记录" /> }}
        />
      </Card>

      <Modal
        title="记录工时"
        open={addModalOpen}
        onOk={handleAdd}
        onCancel={() => setAddModalOpen(false)}
        confirmLoading={submitting}
      >
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>工时日期：</div>
          <DatePicker
            value={dayjs(formData.date)}
            style={{ width: '100%' }}
            onChange={(d) => setFormData((prev) => ({ ...prev, date: d ? d.format('YYYY-MM-DD') : dayjs().format('YYYY-MM-DD') }))}
          />
        </div>
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>工时(h)：</div>
          <InputNumber
            min={0.5}
            max={24}
            step={0.5}
            value={formData.hours}
            onChange={(v) => setFormData((prev) => ({ ...prev, hours: v || 0 }))}
            style={{ width: '100%' }}
            addonAfter="小时"
          />
        </div>
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>备注：</div>
          <Input.TextArea
            value={formData.remark}
            onChange={(e) => setFormData((prev) => ({ ...prev, remark: e.target.value }))}
            rows={2}
            placeholder="输入工时备注（可选）"
          />
        </div>
      </Modal>
    </div>
  );
};

export default HoursPage;
