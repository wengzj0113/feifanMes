import React, { useEffect, useState, useCallback } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Card, Table, Tabs, Button, Space, Tag, Modal, Input, Radio, message, Spin, Empty, Select,
} from 'antd';
import { CheckOutlined, CloseOutlined } from '@ant-design/icons';
import type { Inspection } from '@/types';
import { inspectionApi } from '@/services/api';
import { formatDateTime } from '@/utils/helpers';

const QualityPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<Inspection[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [tabKey, setTabKey] = useState('pending');
  const [actionLoading, setActionLoading] = useState(false);
  const [actionModalOpen, setActionModalOpen] = useState(false);
  const [currentInsp, setCurrentInsp] = useState<Inspection | null>(null);
  const [qcResult, setQcResult] = useState<number>(1);
  const [qcRemark, setQcRemark] = useState('');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = { page, pageSize };
      if (tabKey === 'pending') params.status = 1;
      else if (tabKey === 'done') params.status = '2,3';
      const result = await inspectionApi.list(params);
      setData(result.data?.data ?? []);
      setTotal(result.data?.total ?? 0);
    } catch {
      message.error('获取质检列表失败');
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, tabKey]);

  useEffect(() => {
    const orderId = searchParams.get('orderId');
    if (orderId) {
      setTabKey('pending');
    }
    fetchData();
  }, [fetchData, searchParams]);

  const handleInspect = async () => {
    if (!currentInsp) return;
    setActionLoading(true);
    try {
      await inspectionApi.inspect(currentInsp.id, { result: qcResult, remark: qcRemark });
      message.success('质检完成');
      setActionModalOpen(false);
      setCurrentInsp(null);
      setQcRemark('');
      fetchData();
    } catch {
      message.error('质检操作失败');
    } finally {
      setActionLoading(false);
    }
  };

  const openQcModal = (insp: Inspection) => {
    setCurrentInsp(insp);
    setQcResult(1);
    setQcRemark('');
    setActionModalOpen(true);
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
      dataIndex: 'orderTitle',
      key: 'orderTitle',
      ellipsis: true,
    },
    {
      title: '检验类型',
      dataIndex: 'inspectionType',
      key: 'inspectionType',
      width: 100,
      render: (t: number) =>
        t === 1 ? '来料检验' : t === 2 ? '过程检验' : t === 3 ? '完工检验' : `类型${t}`,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (s: number) =>
        s === 1 ? <Tag color="orange">待检</Tag> : s === 2 ? <Tag color="processing">已检待审</Tag> : <Tag color="green">已完成</Tag>,
    },
    {
      title: '检验结果',
      dataIndex: 'result',
      key: 'result',
      width: 90,
      render: (r: number) =>
        r === 1 ? <Tag color="success">合格</Tag> : r === 2 ? <Tag color="error">不合格</Tag> : r === 3 ? <Tag color="warning">让步接收</Tag> : '-',
    },
    {
      title: '检验人',
      dataIndex: 'inspectorName',
      key: 'inspectorName',
      width: 100,
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 150,
      render: (d: string) => formatDateTime(d),
    },
    {
      title: '备注',
      dataIndex: 'remark',
      key: 'remark',
      width: 150,
      ellipsis: true,
      render: (r: string) => r || '-',
    },
    {
      title: '操作',
      key: 'actions',
      width: 120,
      fixed: 'right' as const,
      render: (_: unknown, record: Inspection) => {
        if (record.status === 1) {
          return (
            <Button type="primary" size="small" icon={<CheckOutlined />} onClick={() => openQcModal(record)}>
              检验
            </Button>
          );
        }
        if (record.status === 2) {
          return (
            <Button type="primary" size="small" ghost onClick={() => openQcModal(record)}>
              审核
            </Button>
          );
        }
        return null;
      },
    },
  ];

  const tabItems = [
    { key: 'pending', label: '待质检' },
    { key: 'done', label: '已质检' },
    { key: 'all', label: '全部' },
  ];

  return (
    <div>
      <Card
        title="质检管理"
        extra={
          <Select
            placeholder="检验类型"
            allowClear
            style={{ width: 140 }}
            options={[
              { value: 1, label: '来料检验' },
              { value: 2, label: '过程检验' },
              { value: 3, label: '完工检验' },
            ]}
          />
        }
      >
        <Tabs activeKey={tabKey} onChange={(key) => { setTabKey(key); setPage(1); }} items={tabItems} />
        <Table
          dataSource={data}
          columns={columns}
          rowKey="id"
          loading={loading}
          scroll={{ x: 1100 }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t) => `共 ${t} 条`,
            onChange: setPage,
          }}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无质检记录" /> }}
        />
      </Card>

      <Modal
        title="质检操作"
        open={actionModalOpen}
        onOk={handleInspect}
        onCancel={() => setActionModalOpen(false)}
        confirmLoading={actionLoading}
      >
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>检验结果：</div>
          <Radio.Group value={qcResult} onChange={(e) => setQcResult(e.target.value)}>
            <Radio value={1}>合格</Radio>
            <Radio value={2}>不合格</Radio>
            <Radio value={3}>让步接收</Radio>
          </Radio.Group>
        </div>
        <div>
          <div style={{ marginBottom: 8, fontWeight: 500 }}>备注：</div>
          <Input.TextArea
            value={qcRemark}
            onChange={(e) => setQcRemark(e.target.value)}
            rows={3}
            placeholder="输入质检备注（可选）"
          />
        </div>
      </Modal>
    </div>
  );
};

export default QualityPage;
