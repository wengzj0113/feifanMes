import React, { useState, useEffect } from 'react';
import { List, DotLoading, Toast, Button, Modal } from 'antd-mobile';
import { CheckCircleOutline, SoundOutline } from 'antd-mobile-icons';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';
import EmptyState from '@/components/EmptyState';
import { notificationApi } from '@/services/api';
import type { Notification } from '@/types';

dayjs.extend(relativeTime);
dayjs.locale('zh-cn');

const NotificationPage: React.FC = () => {
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [loading, setLoading] = useState(true);
  const [detailVisible, setDetailVisible] = useState(false);
  const [selectedNotif, setSelectedNotif] = useState<Notification | null>(null);

  const fetchNotifications = async () => {
    try {
      const res = await notificationApi.list({ page: 1, limit: 50 });
      setNotifications(res.items || []);
    } catch {
      console.warn('[notification] list fetch failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchNotifications();
  }, []);

  const handleRead = async (notif: Notification) => {
    if (!notif.isRead) {
      try {
        await notificationApi.read(notif.id);
        setNotifications((prev) =>
          prev.map((n) => (n.id === notif.id ? { ...n, isRead: true } : n))
        );
      } catch {
        console.warn('[notification] mark read failed');
      }
    }
  };

  const handleReadAll = async () => {
    try {
      await notificationApi.readAll();
      setNotifications((prev) => prev.map((n) => ({ ...n, isRead: true })));
      Toast.show({ content: '全部已读', position: 'center' });
    } catch {
      console.warn('[notification] read-all failed');
    }
  };

  const openDetail = (notif: Notification) => {
    setSelectedNotif(notif);
    setDetailVisible(true);
    handleRead(notif);
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '80px 0' }}>
        <DotLoading color="#1677ff" />
      </div>
    );
  }

  const unreadCount = notifications.filter((n) => !n.isRead).length;

  return (
    <div style={{ backgroundColor: '#f5f5f5', minHeight: '100%' }}>
      {unreadCount > 0 && (
        <div style={{ padding: '8px 16px', display: 'flex', justifyContent: 'flex-end' }}>
          <Button
            size="small"
            fill="none"
            onClick={handleReadAll}
            style={{ fontSize: '13px', color: '#1677ff' }}
          >
            全部已读
          </Button>
        </div>
      )}

      {notifications.length === 0 ? (
        <EmptyState description="暂无消息通知" />
      ) : (
        <List style={{ '--border-inner': 'none', '--border-top': 'none', '--border-bottom': 'none' } as React.CSSProperties}>
          {notifications.map((notif) => (
            <List.Item
              key={notif.id}
              onClick={() => openDetail(notif)}
              prefix={
                <div
                  style={{
                    width: '10px',
                    height: '10px',
                    borderRadius: '50%',
                    backgroundColor: notif.isRead ? '#ddd' : '#ff3141',
                    flexShrink: 0,
                    marginRight: '4px',
                  }}
                />
              }
              description={
                <span style={{ fontSize: '12px', color: '#999' }}>
                  {dayjs(notif.createdAt).fromNow()}
                </span>
              }
              extra={
                <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
                  {notif.type === 'order' && <SoundOutline style={{ fontSize: '16px', color: '#ff8f1f' }} />}
                  {notif.type === 'qc' && <CheckCircleOutline style={{ fontSize: '16px', color: '#00b578' }} />}
                </div>
              }
              style={{
                backgroundColor: notif.isRead ? '#fff' : '#f7f9ff',
                '--padding-left': '16px',
                '--padding-right': '16px',
              } as React.CSSProperties}
            >
              <div
                style={{
                  fontSize: '14px',
                  fontWeight: notif.isRead ? 400 : 600,
                  color: '#333',
                  lineHeight: '22px',
                }}
              >
                {notif.title}
              </div>
            </List.Item>
          ))}
        </List>
      )}

      <Modal
        visible={detailVisible}
        onClose={() => setDetailVisible(false)}
        showCloseButton
        content={
          selectedNotif && (
            <div style={{ padding: '8px 0' }}>
              <div style={{ fontSize: '17px', fontWeight: 600, marginBottom: '12px', color: '#333' }}>
                {selectedNotif.title}
              </div>
              <div style={{ fontSize: '13px', color: '#999', marginBottom: '16px' }}>
                {dayjs(selectedNotif.createdAt).format('YYYY-MM-DD HH:mm:ss')}
              </div>
              <div style={{ fontSize: '14px', color: '#555', lineHeight: '24px', whiteSpace: 'pre-wrap' }}>
                {selectedNotif.content}
              </div>
            </div>
          )
        }
      />
    </div>
  );
};

export default NotificationPage;
