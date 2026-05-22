import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Card, Table, Button, Space, Modal, Input, Form, Select, Tag, message, Popconfirm, Spin, Empty, Switch, Divider, Typography,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import type { NotificationTemplate } from '@/types';
import { notificationApi } from '@/services/api';
import { NOTIFICATION_EVENT_TYPES } from '@/utils/constants';
import { formatDateTime } from '@/utils/helpers';

const { TextArea } = Input;
const { Text, Paragraph } = Typography;

const channelOptions = [
  { value: 'websocket', label: 'WebSocket' },
  { value: 'sms', label: '短信' },
  { value: 'email', label: '邮件' },
  { value: 'dingtalk', label: '钉钉' },
  { value: 'wechat', label: '企业微信' },
];

const TemplatePage: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [templates, setTemplates] = useState<NotificationTemplate[]>([]);
  const [modalOpen, setModalOpen] = useState(false);
  const [previewOpen, setPreviewOpen] = useState(false);
  const [previewContent, setPreviewContent] = useState('');
  const [editingTemplate, setEditingTemplate] = useState<NotificationTemplate | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await notificationApi.templates();
      setTemplates(res.data ?? []);
    } catch {
      message.error('获取模板列表失败');
    } finally {
      setLoading(false);
    }
  };

  const openCreate = () => {
    setEditingTemplate(null);
    form.resetFields();
    form.setFieldsValue({ status: 1, channels: ['websocket'] });
    setModalOpen(true);
  };

  const openEdit = (tmpl: NotificationTemplate) => {
    setEditingTemplate(tmpl);
    form.setFieldsValue({
      name: tmpl.name,
      code: tmpl.code,
      eventType: tmpl.eventType,
      channels: tmpl.channels,
      titleTemplate: tmpl.titleTemplate,
      contentTemplate: tmpl.contentTemplate,
      status: tmpl.status,
    });
    setModalOpen(true);
  };

  const handleSubmit = async () => {
    const values = await form.validateFields();
    setSubmitting(true);
    try {
      if (editingTemplate) {
        await notificationApi.updateTemplate(editingTemplate.id, values);
        message.success('更新成功');
      } else {
        await notificationApi.createTemplate(values);
        message.success('创建成功');
      }
      setModalOpen(false);
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || (editingTemplate ? '更新失败' : '创建失败'));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await notificationApi.deleteTemplate(id);
      message.success('删除成功');
      fetchData();
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : (e as { response?: { data?: { message?: string } } })?.response?.data?.message;
      message.error(msg || '删除失败');
    }
  };

  const handlePreview = (tmpl: NotificationTemplate) => {
    // Simple preview: replace template vars with sample values
    const sampleData: Record<string, string> = {
      orderNo: 'WO-20240101-001',
      title: '测试工单',
      assigneeName: '张三',
      quantity: '100',
      unit: '个',
      result: '合格',
      remark: '测试',
    };
    let title = tmpl.titleTemplate || '';
    let content = tmpl.contentTemplate || '';
    Object.entries(sampleData).forEach(([key, val]) => {
      title = title.replaceAll(`{{${key}}}`, val);
      content = content.replaceAll(`{{${key}}}`, val);
    });
    const preview = `【标题】${title}\n\n【内容】${content}`;
    setPreviewContent(preview);
    setPreviewOpen(true);
  };

  const columns = [
    {
      title: '模板名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
    },
    {
      title: '模板编码',
      dataIndex: 'code',
      key: 'code',
      width: 120,
    },
    {
      title: '事件类型',
      dataIndex: 'eventType',
      key: 'eventType',
      width: 130,
      render: (type: string) => <Tag color="blue">{NOTIFICATION_EVENT_TYPES[type] || type}</Tag>,
    },
    {
      title: '渠道',
      dataIndex: 'channels',
      key: 'channels',
      width: 200,
      render: (channels: string[]) => (
        <Space size={4}>
          {channels?.map((ch) => {
            const colors: Record<string, string> = {
              websocket: 'cyan',
              sms: 'green',
              email: 'blue',
              dingtalk: 'orange',
              wechat: 'geekblue',
            };
            return <Tag key={ch} color={colors[ch] || 'default'}>{ch}</Tag>;
          }) || '-'}
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 70,
      render: (s: number) => (s === 1 ? <Tag color="success">启用</Tag> : <Tag>停用</Tag>),
    },
    {
      title: '更新时间',
      dataIndex: 'updatedAt',
      key: 'updatedAt',
      width: 150,
      render: (d: string) => formatDateTime(d),
    },
    {
      title: '操作',
      key: 'actions',
      width: 200,
      render: (_: unknown, record: NotificationTemplate) => (
        <Space>
          <Button type="link" size="small" onClick={() => handlePreview(record)}>
            预览
          </Button>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(record)}>
            编辑
          </Button>
          <Popconfirm title="确定删除此模板？" onConfirm={() => handleDelete(record.id)}>
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <Card style={{ marginBottom: 16 }}>
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/notifications')}>返回通知</Button>
        </Space>
      </Card>
      <Card
        title="通知模板管理"
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建模板
          </Button>
        }
      >
        <Table
          dataSource={templates}
          columns={columns}
          rowKey="id"
          loading={loading}
          pagination={false}
          locale={{ emptyText: loading ? <Spin /> : <Empty description="暂无模板数据" /> }}
        />
      </Card>

      <Modal
        title={editingTemplate ? '编辑模板' : '新建模板'}
        open={modalOpen}
        onOk={handleSubmit}
        onCancel={() => setModalOpen(false)}
        confirmLoading={submitting}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Space size={16}>
            <Form.Item name="name" label="模板名称" rules={[{ required: true }]}>
              <Input style={{ width: 240 }} placeholder="例如: 工单发布通知" />
            </Form.Item>
            <Form.Item name="code" label="模板编码" rules={[{ required: true }]}>
              <Input style={{ width: 240 }} placeholder="例如: ORDER_PUBLISHED" disabled={!!editingTemplate} />
            </Form.Item>
          </Space>
          <Space size={16}>
            <Form.Item name="eventType" label="事件类型" rules={[{ required: true }]}>
              <Select
                style={{ width: 240 }}
                options={Object.entries(NOTIFICATION_EVENT_TYPES).map(([value, label]) => ({
                  value,
                  label,
                }))}
              />
            </Form.Item>
            <Form.Item name="channels" label="通知渠道" rules={[{ required: true }]}>
              <Select mode="multiple" style={{ width: 240 }} options={channelOptions} />
            </Form.Item>
          </Space>
          <Form.Item name="titleTemplate" label="标题模板" rules={[{ required: true }]}>
            <Input placeholder="支持 {{orderNo}} {{title}} 等变量" />
          </Form.Item>
          <Form.Item name="contentTemplate" label="内容模板" rules={[{ required: true }]}>
            <TextArea rows={4} placeholder="支持 {{orderNo}} {{assigneeName}} {{quantity}} {{unit}} {{result}} {{remark}} 等变量" />
          </Form.Item>
          <Form.Item name="status" label="状态" valuePropName="checked" getValueFromEvent={(v: boolean) => (v ? 1 : 0)}>
            <Switch
              checkedChildren="启用"
              unCheckedChildren="停用"
            />
          </Form.Item>
          <Divider />
          <Text type="secondary">
            可用变量: {'{{'}orderNo{'}}'}, {'{{'}title{'}}'}, {'{{'}assigneeName{'}}'}, {'{{'}quantity{'}}'}, {'{{'}unit{'}}'}, {'{{'}result{'}}'}, {'{{'}remark{'}}'}
          </Text>
        </Form>
      </Modal>

      <Modal
        title="模板预览"
        open={previewOpen}
        onCancel={() => setPreviewOpen(false)}
        footer={<Button onClick={() => setPreviewOpen(false)}>关闭</Button>}
      >
        <pre style={{ whiteSpace: 'pre-wrap', background: '#f5f5f5', padding: 16, borderRadius: 4 }}>
          {previewContent || '暂无内容'}
        </pre>
      </Modal>
    </div>
  );
};

export default TemplatePage;
