import React, { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Card, Table, Button, Space, Modal, Input, InputNumber, message, Spin, Empty, Tag, DatePicker,
} from 'antd';
import { CheckOutlined } from '@ant-design/icons';
import type { WorkOrder } from '@/types';
import { reportApi } from '@/services/api';
import StatusTag from '@/components/StatusTag';
import OrderTypeTag from '@/components/OrderTypeTag';
import dayjs from 'dayjs';

const ReportPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const [loading, setLoading] = useState(true);
  const [orders, setOrders] = useState<WorkOrder[]>([]);
  const [reportModalOpen, setReportModalOpen] = useState(false);
  const [currentOrder, setCurrentOrder] = useState<WorkOrder | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [completedQuantity, setCompletedQuantity] = useState(0);
  const [scrapQuantity, setScrapQuantity] = useState(0);
  const [remark, setRemark] = useState('');

  useEffect(() => {
    let cancelled = false;
    const fetchOrders = async () => {
      setLoading(true);
      try {
        const res = await reportApi.myOrders();
        if (cancelled) return;
        setOrders(res.data ?? []);
        // If orderId param exists, auto-open report modal
        const orderId = searchParams.get('orderId');
        if (orderId && res.data) {
          const order = res.data.find((o) => o.id === Number(orderId));
          if (order) {
            setCurrentOrder(order);
            setCompletedQuantity(order.quantity);
            setScrapQuantity(0);
            setRemark('');
            setReportModalOpen(true);
          }
        }
      } catch {
        message.error('获取待报工列表失败');
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    fetchOrders();
    return () => { cancelled = true; };
  }, [searchParams]);

  const handleReport = async () => {
    if (!currentOrder) return;
    setSubmitting(true);
    try {
      await reportApi.report({
        orderId: currentOrder.id,
        completedQuantity,
        scrapQuantity,
        remark: remark || undefined,
      });
      message.success('报工成功');
      setReportModalOpen(false);
      setCurrentOrder(null);
      // Refresh
      const res = await reportApi.myOrders();
      setOrders(res.data ?? []);
    } catch {
      message.error('报工失败');
    } finally {
      setSubmitting(false);
    }
  };

  const columns = [
    {
      title: '工单编号',
      dataIndex: 'orderNo',
      key: 'orderNo',
      width: 150,
    },
    {
      title: '工单标题',
      dataIndex: 'title',
      key: 'title',
      ellipsis: true,
    },
    {
      title: '类型',
      dataIndex: 'orderType',
      key: 'orderType',
      width: 120,
      render: (type: number) => <OrderTypeTag type={type} />,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 90,
      render: (status: number) => <StatusTag status={status} />,
    },
    {
      title: '数量',
      dataIndex: 'quantity',
      key: 'quantity',
      width: 80,
      render: (qty: number, record: WorkOrder) => `${qty} ${record.unit}`,
    },
    {
      title: '负责人',
      dataIndex: 'assigneeName',
      key: 'assigneeName',
      width: 100,
      render: (name: string) => name || '-',
    },
    {
      title: '操作',
      key: 'actions',
      width: 100,
      render: (_: unknown, record: WorkOrder) => (
        <Button
          type="primary"
          size="small"
          icon={<CheckOutlined />}
          disabled={record.status !== 4 && record.status !== 6}
          onClick={() => {
            setCurrentOrder(record);
            setCompletedQuantity(record.quantity);
            setScrapQuantity(0);
            setRemark('');
            setReportModalOpen(true);
          }}
        >
          报工
        </Button>
      ),
    },
  ];

  return (
    <div>
      <Card
        title="报工管理"
        extra={
          <DatePicker defaultValue={dayjs()} picker="month" />
        }
      >
        <Table
          dataSource={orders}
          columns={columns}
          rowKey="id"
          loading={loading}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无待报工工单" /> }}
          pagination={false}
        />
      </Card>

      <Modal
        title={`报工 - ${currentOrder?.orderNo || ''}`}
        open={reportModalOpen}
        onOk={handleReport}
        onCancel={() => setReportModalOpen(false)}
        confirmLoading={submitting}
        okText="提交报工"
      >
        <div style={{ marginBottom: 16 }}>
          <div style={{ color: '#666', marginBottom: 8 }}>工单: {currentOrder?.title}</div>
          <div style={{ color: '#666', marginBottom: 16 }}>
            计划数量: {currentOrder?.quantity} {currentOrder?.unit}
          </div>
        </div>
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>完成数量：</div>
          <InputNumber
            min={0}
            max={currentOrder?.quantity || 9999}
            value={completedQuantity}
            onChange={(v) => setCompletedQuantity(v || 0)}
            style={{ width: '100%' }}
            addonAfter={currentOrder?.unit || '个'}
          />
        </div>
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>报废数量：</div>
          <InputNumber
            min={0}
            max={currentOrder?.quantity || 9999}
            value={scrapQuantity}
            onChange={(v) => setScrapQuantity(v || 0)}
            style={{ width: '100%' }}
            addonAfter={currentOrder?.unit || '个'}
          />
        </div>
        <div>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>备注：</div>
          <Input.TextArea
            value={remark}
            onChange={(e) => setRemark(e.target.value)}
            rows={3}
            placeholder="输入报工备注"
          />
        </div>
      </Modal>
    </div>
  );
};

export default ReportPage;
