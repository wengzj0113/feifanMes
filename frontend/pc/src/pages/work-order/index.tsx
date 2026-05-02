import React, { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  Card, Table, Button, Space, Input, Select, DatePicker, Tag, Modal, message,
  Row, Col, Tooltip, Popconfirm, Empty, Spin,
} from 'antd';
import {
  PlusOutlined, SearchOutlined, DeleteOutlined, EyeOutlined, EditOutlined,
  SendOutlined, CloseCircleOutlined,
} from '@ant-design/icons';
import type { WorkOrder } from '@/types';
import { workOrderApi } from '@/services/api';
import StatusTag from '@/components/StatusTag';
import OrderTypeTag from '@/components/OrderTypeTag';
import {
  ORDER_STATUS, ORDER_TYPE_OPTIONS, PRIORITY_MAP, TRANSITION_ACTIONS,
} from '@/utils/constants';
import { formatDateTime, getPriorityColor } from '@/utils/helpers';
import dayjs from 'dayjs';

const { RangePicker } = DatePicker;

const WorkOrderListPage: React.FC = () => {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState<WorkOrder[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [selectedRowKeys, setSelectedRowKeys] = useState<React.Key[]>([]);
  const [transitionLoading, setTransitionLoading] = useState<number | null>(null);

  const [filters, setFilters] = useState({
    status: searchParams.get('status') || undefined,
    orderType: undefined as string | undefined,
    keyword: '',
    dateRange: [] as [string, string] | [],
  });

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = { page, pageSize };
      if (filters.status) params.status = filters.status;
      if (filters.orderType) params.orderType = filters.orderType;
      if (filters.keyword) params.keyword = filters.keyword;
      if (filters.dateRange.length === 2) {
        params.startDate = filters.dateRange[0];
        params.endDate = filters.dateRange[1];
      }
      const result = await workOrderApi.list(params);
      setData(result.data?.data ?? []);
      setTotal(result.data?.total ?? 0);
    } catch {
      message.error('获取工单列表失败');
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, filters]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const handleTransition = async (id: number, action: string) => {
    setTransitionLoading(id);
    try {
      await workOrderApi.transition(id, action);
      message.success('操作成功');
      fetchData();
    } catch {
      message.error('操作失败');
    } finally {
      setTransitionLoading(null);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await workOrderApi.delete(id);
      message.success('删除成功');
      fetchData();
    } catch {
      message.error('删除失败');
    }
  };

  const columns = [
    {
      title: '工单编号',
      dataIndex: 'orderNo',
      key: 'orderNo',
      width: 150,
      render: (no: string, record: WorkOrder) => (
        <a onClick={() => navigate(`/work-orders/${record.id}`)}>{no}</a>
      ),
    },
    {
      title: '标题',
      dataIndex: 'title',
      key: 'title',
      ellipsis: true,
      width: 200,
    },
    {
      title: '类型',
      dataIndex: 'orderType',
      key: 'orderType',
      width: 130,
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
      title: '优先级',
      dataIndex: 'priority',
      key: 'priority',
      width: 70,
      render: (p: number) => <Tag color={getPriorityColor(p)}>{PRIORITY_MAP[p]?.text || p}</Tag>,
    },
    {
      title: '部门',
      dataIndex: 'deptName',
      key: 'deptName',
      width: 100,
      render: (name: string) => name || '-',
    },
    {
      title: '负责人',
      dataIndex: 'assigneeName',
      key: 'assigneeName',
      width: 90,
      render: (name: string) => name || '-',
    },
    {
      title: '计划时间',
      key: 'planDates',
      width: 170,
      render: (_: unknown, record: WorkOrder) => (
        <span style={{ fontSize: 12, color: '#666' }}>
          {record.planStart ? formatDateTime(record.planStart) : '-'} ~<br />
          {record.planEnd ? formatDateTime(record.planEnd) : '-'}
        </span>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 150,
      render: (date: string) => formatDateTime(date),
    },
    {
      title: '操作',
      key: 'actions',
      width: 280,
      fixed: 'right' as const,
      render: (_: unknown, record: WorkOrder) => {
        const actions: React.ReactNode[] = [
          <Tooltip title="查看详情" key="view">
            <Button type="link" size="small" icon={<EyeOutlined />} onClick={() => navigate(`/work-orders/${record.id}`)} />
          </Tooltip>,
        ];

        if (record.status === 1) {
          actions.push(
            <Tooltip title="编辑" key="edit">
              <Button type="link" size="small" icon={<EditOutlined />} onClick={() => navigate(`/work-orders/${record.id}?edit=1`)} />
            </Tooltip>,
          );
          actions.push(
            <Popconfirm title="确定删除此工单？" onConfirm={() => handleDelete(record.id)} key="del">
              <Tooltip title="删除">
                <Button type="link" size="small" danger icon={<DeleteOutlined />} />
              </Tooltip>
            </Popconfirm>,
          );
          actions.push(
            <Button
              type="link"
              size="small"
              icon={<SendOutlined />}
              key="publish"
              loading={transitionLoading === record.id}
              onClick={() => handleTransition(record.id, 'publish')}
            >
              发布
            </Button>,
          );
        }

        if (record.status === 4) {
          actions.push(
            <Button
              type="link"
              size="small"
              key="report"
              onClick={() => navigate(`/report?orderId=${record.id}`)}
            >
              报工
            </Button>,
          );
        }

        if (record.status === 5) {
          actions.push(
            <Button
              type="link"
              size="small"
              key="qc"
              onClick={() => navigate(`/quality?orderId=${record.id}`)}
            >
              质检
            </Button>,
          );
        }

        if (record.status === 1) {
          actions.push(
            <Popconfirm title="确定取消此工单？" onConfirm={() => handleTransition(record.id, 'cancel')} key="cancel">
              <Button type="link" size="small" danger icon={<CloseCircleOutlined />}>
                取消
              </Button>
            </Popconfirm>,
          );
        }

        return <Space size={0}>{actions}</Space>;
      },
    },
  ];

  return (
    <div>
      <Card style={{ marginBottom: 16 }}>
        <Row gutter={[16, 12]}>
          <Col xs={24} sm={12} md={6}>
            <Select
              placeholder="工单状态"
              allowClear
              style={{ width: '100%' }}
              value={filters.status}
              onChange={(val) => setFilters((prev) => ({ ...prev, status: val }))}
              options={Object.entries(ORDER_STATUS).map(([value, config]) => ({
                value,
                label: config.text,
              }))}
            />
          </Col>
          <Col xs={24} sm={12} md={6}>
            <Select
              placeholder="工单类型"
              allowClear
              style={{ width: '100%' }}
              value={filters.orderType}
              onChange={(val) => setFilters((prev) => ({ ...prev, orderType: val }))}
              options={ORDER_TYPE_OPTIONS}
            />
          </Col>
          <Col xs={24} sm={12} md={6}>
            <Input
              placeholder="搜索工单编号/标题"
              prefix={<SearchOutlined />}
              value={filters.keyword}
              onChange={(e) => setFilters((prev) => ({ ...prev, keyword: e.target.value }))}
              onPressEnter={() => { setPage(1); fetchData(); }}
            />
          </Col>
          <Col xs={24} sm={12} md={6}>
            <Space>
              <RangePicker
                onChange={(dates) => {
                  setFilters((prev) => ({
                    ...prev,
                    dateRange: dates ? [dates[0]!.format('YYYY-MM-DD'), dates[1]!.format('YYYY-MM-DD')] : [],
                  }));
                }}
              />
              <Button type="primary" icon={<SearchOutlined />} onClick={() => { setPage(1); fetchData(); }}>
                查询
              </Button>
              <Button onClick={() => { setFilters({ status: undefined, orderType: undefined, keyword: '', dateRange: [] }); }}>
                重置
              </Button>
            </Space>
          </Col>
        </Row>
      </Card>

      <Card
        title={`工单列表 (${total})`}
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate('/work-orders/create')}>
            新建工单
          </Button>
        }
      >
        <Table
          dataSource={data}
          columns={columns}
          rowKey="id"
          loading={loading}
          scroll={{ x: 1400 }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (t) => `共 ${t} 条`,
            onChange: (p, ps) => { setPage(p); setPageSize(ps); },
          }}
          rowSelection={{
            selectedRowKeys,
            onChange: setSelectedRowKeys,
          }}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无工单数据" /> }}
        />
        {selectedRowKeys.length > 0 && (
          <div style={{ marginTop: 16 }}>
            <Space>
              <span>已选择 {selectedRowKeys.length} 项</span>
              <Button size="small" onClick={() => setSelectedRowKeys([])}>取消选择</Button>
            </Space>
          </div>
        )}
      </Card>
    </div>
  );
};

export default WorkOrderListPage;
