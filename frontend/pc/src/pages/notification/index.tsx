import React, { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Card, Table, Button, Space, Tag, message, Modal, Spin, Empty, Badge, Typography,
} from 'antd';
import {
  BellOutlined, CheckOutlined, SettingOutlined,
} from '@ant-design/icons';
import type { Notification } from '@/types';
import { notificationApi } from '@/services/api';
import { formatDateTime } from '@/utils/helpers';
import { NOTIFICATION_EVENT_TYPES } from '@/utils/constants';

const NotificationPage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [data, setData] = useState<Notification[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [filter, setFilter] = useState<string>('all');
  const [detailModalOpen, setDetailModalOpen] = useState(false);
  const [currentNotif, setCurrentNotif] = useState<Notification | null>(null);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = { page, pageSize };
      if (filter === 'unread') params.isRead = 0;
      else if (filter === 'read') params.isRead = 1;
      const result = await notificationApi.list(params);
      setData(result.data?.data ?? []);
      setTotal(result.data?.total ?? 0);
    } catch {
      message.error('获取通知列表失败');
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, filter]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const handleRead = async (id: number) => {
    try {
      await notificationApi.read(id);
      fetchData();
    } catch {
      message.error('操作失败');
    }
  };

  const handleReadAll = async () => {
    try {
      await notificationApi.readAll();
      message.success('已全部标记为已读');
      fetchData();
    } catch {
      message.error('操作失败');
    }
  };

  const openDetail = (notif: Notification) => {
    setCurrentNotif(notif);
    setDetailModalOpen(true);
    if (!notif.isRead) {
      handleRead(notif.id);
    }
  };

  const columns = [
    {
      title: '',
      key: 'readStatus',
      width: 40,
      render: (_: unknown, record: Notification) => (
        record.isRead === 0 ? <Badge status="processing" /> : null
      ),
    },
    {
      title: '标题',
      dataIndex: 'title',
      key: 'title',
      ellipsis: true,
      render: (title: string, record: Notification) => (
        <a
          style={{ fontWeight: record.isRead === 0 ? 600 : 400 }}
          onClick={() => openDetail(record)}
        >
          {title}
        </a>
      ),
    },
    {
      title: '类型',
      dataIndex: 'eventType',
      key: 'eventType',
      width: 120,
      render: (type: string) => (
        <Tag color="blue">{NOTIFICATION_EVENT_TYPES[type] || type}</Tag>
      ),
    },
    {
      title: '状态',
      key: 'isRead',
      width: 80,
      render: (_: unknown, record: Notification) =>
        record.isRead ? <Tag>已读</Tag> : <Tag color="orange">未读</Tag>,
    },
    {
      title: '时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 160,
      render: (d: string) => formatDateTime(d),
    },
    {
      title: '操作',
      key: 'actions',
      width: 100,
      render: (_: unknown, record: Notification) => (
        !record.isRead ? (
          <Button type="link" size="small" icon={<CheckOutlined />} onClick={() => handleRead(record.id)}>
            标记已读
          </Button>
        ) : null
      ),
    },
  ];

  const filterButtons = [
    { key: 'all', label: '全部' },
    { key: 'unread', label: '未读' },
    { key: 'read', label: '已读' },
  ];

  return (
    <div>
      <Card
        title={
          <Space>
            <BellOutlined />
            <span>通知消息</span>
          </Space>
        }
        extra={
          <Space>
            <Button onClick={handleReadAll} icon={<CheckOutlined />}>
              全部标记已读
            </Button>
            <Button icon={<SettingOutlined />} onClick={() => navigate('/notifications/templates')}>
              模板管理
            </Button>
          </Space>
        }
      >
        <div style={{ marginBottom: 16 }}>
          <Space>
            {filterButtons.map((btn) => (
              <Button
                key={btn.key}
                type={filter === btn.key ? 'primary' : 'default'}
                size="small"
                onClick={() => { setFilter(btn.key); setPage(1); }}
              >
                {btn.label}
              </Button>
            ))}
          </Space>
        </div>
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
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无通知消息" /> }}
        />
      </Card>

      <Modal
        title="通知详情"
        open={detailModalOpen}
        onCancel={() => setDetailModalOpen(false)}
        footer={<Button onClick={() => setDetailModalOpen(false)}>关闭</Button>}
      >
        {currentNotif && (
          <div>
            <div style={{ fontSize: 16, fontWeight: 600, marginBottom: 8 }}>{currentNotif.title}</div>
            <div style={{ color: '#999', marginBottom: 16 }}>{formatDateTime(currentNotif.createdAt)}</div>
            <div style={{ whiteSpace: 'pre-wrap', lineHeight: 1.8 }}>{currentNotif.content}</div>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default NotificationPage;
