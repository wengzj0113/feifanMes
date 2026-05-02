import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Card, Descriptions, Button, Space, Spin, message, Tag, Table, Divider, Modal, Input, Radio, Empty,
} from 'antd';
import {
  ArrowLeftOutlined, CheckOutlined, CloseOutlined, RollbackOutlined,
} from '@ant-design/icons';
import type { WorkOrder, StatusLog, Inspection } from '@/types';
import { workOrderApi, inspectionApi } from '@/services/api';
import StatusTag from '@/components/StatusTag';
import OrderTypeTag from '@/components/OrderTypeTag';
import StatusTimeline from '@/components/StatusTimeline';
import { ORDER_TYPES, PRIORITY_MAP } from '@/utils/constants';
import { formatDateTime, getPriorityColor } from '@/utils/helpers';

const WorkOrderDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [order, setOrder] = useState<WorkOrder | null>(null);
  const [statusLogs, setStatusLogs] = useState<StatusLog[]>([]);
  const [inspections, setInspections] = useState<Inspection[]>([]);
  const [actionLoading, setActionLoading] = useState(false);
  const [qcModalOpen, setQcModalOpen] = useState(false);
  const [qcResult, setQcResult] = useState<number>(1);
  const [qcRemark, setQcRemark] = useState('');
  const [reviewModalOpen, setReviewModalOpen] = useState(false);
  const [reviewAction, setReviewAction] = useState('');
  const [reviewRemark, setReviewRemark] = useState('');

  useEffect(() => {
    if (!id) return;
    let cancelled = false;
    const fetchDetail = async () => {
      setLoading(true);
      try {
        const [orderData, logsData, inspectionsData] = await Promise.all([
          workOrderApi.detail(Number(id)),
          workOrderApi.statusLogs(Number(id)),
          inspectionApi.orderInspections(Number(id)),
        ]);
        if (!cancelled) {
          setOrder(orderData.data ?? null);
          setStatusLogs(logsData.data ?? []);
          setInspections(inspectionsData.data ?? []);
        }
      } catch {
        if (!cancelled) message.error('获取工单详情失败');
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    fetchDetail();
    return () => { cancelled = true; };
  }, [id]);

  const handleTransition = async (action: string, remark?: string) => {
    if (!id) return;
    setActionLoading(true);
    try {
      await workOrderApi.transition(Number(id), action, remark);
      message.success('操作成功');
      // Refresh
      const [orderData, logsData] = await Promise.all([
        workOrderApi.detail(Number(id)),
        workOrderApi.statusLogs(Number(id)),
      ]);
      setOrder(orderData.data ?? null);
      setStatusLogs(logsData.data ?? []);
    } catch {
      message.error('操作失败');
    } finally {
      setActionLoading(false);
    }
  };

  const handleQC = async () => {
    if (!id) return;
    // Find pending inspection
    const pendingInsp = inspections.find((i) => i.status === 1);
    if (!pendingInsp) {
      message.error('没有待质检的记录');
      return;
    }
    setActionLoading(true);
    try {
      await inspectionApi.inspect(pendingInsp.id, { result: qcResult, remark: qcRemark });
      message.success('质检完成');
      setQcModalOpen(false);
      setQcRemark('');
      // Refresh
      const [orderData, logsData, inspectionsData] = await Promise.all([
        workOrderApi.detail(Number(id)),
        workOrderApi.statusLogs(Number(id)),
        inspectionApi.orderInspections(Number(id)),
      ]);
      setOrder(orderData.data ?? null);
      setStatusLogs(logsData.data ?? []);
      setInspections(inspectionsData.data ?? []);
    } catch {
      message.error('质检操作失败');
    } finally {
      setActionLoading(false);
    }
  };

  const handleReview = async () => {
    if (!id) return;
    const pendingInsp = inspections.find((i) => i.status === 2);
    if (!pendingInsp) {
      message.error('没有待审核的记录');
      return;
    }
    setActionLoading(true);
    try {
      await inspectionApi.review(pendingInsp.id, { action: reviewAction, remark: reviewRemark });
      message.success('审核完成');
      setReviewModalOpen(false);
      setReviewRemark('');
      // Refresh
      const [orderData, logsData, inspectionsData] = await Promise.all([
        workOrderApi.detail(Number(id)),
        workOrderApi.statusLogs(Number(id)),
        inspectionApi.orderInspections(Number(id)),
      ]);
      setOrder(orderData.data ?? null);
      setStatusLogs(logsData.data ?? []);
      setInspections(inspectionsData.data ?? []);
    } catch {
      message.error('审核操作失败');
    } finally {
      setActionLoading(false);
    }
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: 80 }}>
        <Spin size="large" />
      </div>
    );
  }

  if (!order) {
    return (
      <Card>
        <Empty description="工单不存在" />
        <div style={{ textAlign: 'center', marginTop: 16 }}>
          <Button onClick={() => navigate('/work-orders')}>返回列表</Button>
        </div>
      </Card>
    );
  }

  const actionButtons: React.ReactNode[] = [];

  if (order.status === 1) {
    actionButtons.push(
      <Button key="publish" type="primary" icon={<CheckOutlined />} loading={actionLoading} onClick={() => handleTransition('publish')}>
        发布
      </Button>,
      <Button key="edit" onClick={() => navigate(`/work-orders/${order.id}?edit=1`)} icon={<ArrowLeftOutlined />}>
        编辑
      </Button>,
      <Button key="cancel" danger onClick={() => handleTransition('cancel')}>
        取消
      </Button>,
    );
  }

  if (order.status === 4) {
    actionButtons.push(
      <Button key="report" type="primary" onClick={() => navigate(`/report?orderId=${order.id}`)}>
        报工
      </Button>,
    );
  }

  if (order.status === 5) {
    actionButtons.push(
      <Button key="qc" type="primary" icon={<CheckOutlined />} onClick={() => setQcModalOpen(true)}>
        质检操作
      </Button>,
    );
  }

  if (order.status === 6) {
    actionButtons.push(
      <Button key="rework" type="primary" icon={<RollbackOutlined />} loading={actionLoading} onClick={() => handleTransition('reworkReport')}>
        返工报工
      </Button>,
    );
  }

  if (order.status === 9) {
    actionButtons.push(
      <Button key="review" type="primary" onClick={() => setReviewModalOpen(true)}>
        审核操作
      </Button>,
    );
  }

  const inspectionColumns = [
    { title: '检验类型', dataIndex: 'inspectionType', key: 'inspectionType', width: 100 },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 80,
      render: (s: number) => (s === 1 ? <Tag color="orange">待检</Tag> : s === 2 ? <Tag color="processing">已检</Tag> : <Tag color="green">已审</Tag>),
    },
    {
      title: '结果',
      dataIndex: 'result',
      key: 'result',
      width: 80,
      render: (r: number) =>
        r === 1 ? <Tag color="success">合格</Tag> : r === 2 ? <Tag color="error">不合格</Tag> : r === 3 ? <Tag color="warning">让步接收</Tag> : '-',
    },
    { title: '检验人', dataIndex: 'inspectorName', key: 'inspectorName', width: 100 },
    { title: '备注', dataIndex: 'remark', key: 'remark', ellipsis: true },
    { title: '检验时间', dataIndex: 'createdAt', key: 'createdAt', width: 150, render: (d: string) => formatDateTime(d) },
  ];

  return (
    <div>
      <Card style={{ marginBottom: 16 }}>
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/work-orders')}>返回</Button>
          {actionButtons}
        </Space>
      </Card>

      <Card title="工单信息" style={{ marginBottom: 16 }}>
        <Descriptions column={{ xs: 1, sm: 2, md: 3 }} bordered size="small">
          <Descriptions.Item label="工单编号">{order.orderNo}</Descriptions.Item>
          <Descriptions.Item label="标题">{order.title}</Descriptions.Item>
          <Descriptions.Item label="状态"><StatusTag status={order.status} /></Descriptions.Item>
          <Descriptions.Item label="工单类型"><OrderTypeTag type={order.orderType} /></Descriptions.Item>
          <Descriptions.Item label="优先级"><Tag color={getPriorityColor(order.priority)}>{PRIORITY_MAP[order.priority]?.text || order.priority}</Tag></Descriptions.Item>
          <Descriptions.Item label="所属部门">{order.deptName || '-'}</Descriptions.Item>
          <Descriptions.Item label="物料名称">{order.materialName || '-'}</Descriptions.Item>
          <Descriptions.Item label="数量">{order.quantity} {order.unit}</Descriptions.Item>
          <Descriptions.Item label="负责人">{order.assigneeName || '-'}</Descriptions.Item>
          <Descriptions.Item label="计划开始">{formatDateTime(order.planStart)}</Descriptions.Item>
          <Descriptions.Item label="计划结束">{formatDateTime(order.planEnd)}</Descriptions.Item>
          <Descriptions.Item label="实际开始">{formatDateTime(order.actualStart)}</Descriptions.Item>
          <Descriptions.Item label="实际结束">{formatDateTime(order.actualEnd)}</Descriptions.Item>
          <Descriptions.Item label="返工次数">{order.reworkCount}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{formatDateTime(order.createdAt)}</Descriptions.Item>
          <Descriptions.Item label="更新时间">{formatDateTime(order.updatedAt)}</Descriptions.Item>
          <Descriptions.Item label="描述" span={3}>{order.description || '-'}</Descriptions.Item>
        </Descriptions>
      </Card>

      <Card title="质检记录" style={{ marginBottom: 16 }}>
        <Table
          dataSource={inspections}
          columns={inspectionColumns}
          rowKey="id"
          pagination={false}
          size="small"
          locale={{ emptyText: <Empty description="暂无质检记录" /> }}
        />
      </Card>

      <Card title="状态变更历史">
        <StatusTimeline logs={statusLogs} />
      </Card>

      {/* QC Modal */}
      <Modal
        title="质检操作"
        open={qcModalOpen}
        onOk={handleQC}
        onCancel={() => setQcModalOpen(false)}
        confirmLoading={actionLoading}
      >
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8 }}>检验结果：</div>
          <Radio.Group value={qcResult} onChange={(e) => setQcResult(e.target.value)}>
            <Radio value={1}>合格</Radio>
            <Radio value={2}>不合格</Radio>
          </Radio.Group>
        </div>
        <div>
          <div style={{ marginBottom: 8 }}>备注：</div>
          <Input.TextArea
            value={qcRemark}
            onChange={(e) => setQcRemark(e.target.value)}
            rows={3}
            placeholder="输入质检备注"
          />
        </div>
      </Modal>

      {/* Review Modal */}
      <Modal
        title="审核操作"
        open={reviewModalOpen}
        onOk={handleReview}
        onCancel={() => setReviewModalOpen(false)}
        confirmLoading={actionLoading}
      >
        <div style={{ marginBottom: 16 }}>
          <div style={{ marginBottom: 8 }}>审核决定：</div>
          <Radio.Group value={reviewAction} onChange={(e) => setReviewAction(e.target.value)}>
            <Radio value="reviewPass">通过</Radio>
            <Radio value="reviewScrap">报废</Radio>
            <Radio value="reviewConcession">让步接收</Radio>
          </Radio.Group>
        </div>
        <div>
          <div style={{ marginBottom: 8 }}>备注：</div>
          <Input.TextArea
            value={reviewRemark}
            onChange={(e) => setReviewRemark(e.target.value)}
            rows={3}
            placeholder="输入审核备注"
          />
        </div>
      </Modal>
    </div>
  );
};

export default WorkOrderDetailPage;
