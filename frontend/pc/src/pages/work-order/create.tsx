import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { AxiosError } from 'axios';
import {
  Card, Form, Input, Select, InputNumber, DatePicker, Button, Space, message, Spin, TreeSelect,
} from 'antd';
import { ArrowLeftOutlined } from '@ant-design/icons';
import { workOrderApi, departmentApi, materialApi } from '@/services/api';
import { ORDER_TYPE_OPTIONS } from '@/utils/constants';
import type { Department, Material } from '@/types';

const { TextArea } = Input;

const WorkOrderCreatePage: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [deptTree, setDeptTree] = useState<Department[]>([]);
  const [materials, setMaterials] = useState<Material[]>([]);
  const [materialSearch, setMaterialSearch] = useState('');

  useEffect(() => {
    let cancelled = false;
    const fetchFormData = async () => {
      setLoading(true);
      try {
        const [depts, mats] = await Promise.all([
          departmentApi.tree(),
          materialApi.list({ pageSize: 200 }),
        ]);
        if (!cancelled) {
          setDeptTree(depts ?? []);
          setMaterials(mats.data ?? []);
        }
      } catch (err: unknown) {
        if (cancelled) return;
        const status = err instanceof AxiosError ? err.response?.status : undefined;
        const is502 = status === 502;
        message.error({
          key: 'wo-create-form-load',
          content: is502
            ? '加载表单数据失败：网关无法连接用户中心或数据中心。请确认 user-center 已监听 :8001、data-center 已监听 :8004，且 :8001 未被其他软件占用。'
            : '加载表单数据失败，请检查网络或稍后重试。',
          duration: is502 ? 10 : 4,
        });
      } finally {
        if (!cancelled) setLoading(false);
      }
    };
    fetchFormData();
    return () => {
      cancelled = true;
    };
  }, []);

  const handleSubmit = async (values: Record<string, unknown>) => {
    setSubmitting(true);
    try {
      await workOrderApi.create(values as Partial<import('@/types').WorkOrder>);
      message.success('创建成功');
      navigate('/work-orders');
    } catch {
      message.error('创建失败');
    } finally {
      setSubmitting(false);
    }
  };

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
const buildTreeData = (depts: Department[]): any[] => {
    return depts.map((d) => ({
      title: d.name,
      value: d.id,
      key: d.id,
      children: d.children ? buildTreeData(d.children) : undefined,
    }));
  };

  const filteredMaterials = materials.filter(
    (m) => !materialSearch || m.name.includes(materialSearch) || m.code.includes(materialSearch),
  );

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: 80 }}>
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div>
      <Card style={{ marginBottom: 16 }}>
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/work-orders')}>返回</Button>
        </Space>
      </Card>
      <Card title="新建工单">
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          initialValues={{
            orderType: 1,
            priority: 3,
            quantity: 1,
            unit: '个',
          }}
          style={{ maxWidth: 800 }}
        >
          <Form.Item name="title" label="工单标题" rules={[{ required: true, message: '请输入工单标题' }]}>
            <Input placeholder="输入工单标题" data-testid="wo-create-input-title" />
          </Form.Item>
          <Form.Item name="description" label="工单描述">
            <TextArea rows={4} placeholder="输入工单描述" />
          </Form.Item>
          <Form.Item name="orderType" label="工单类型" rules={[{ required: true }]}>
            <Select options={ORDER_TYPE_OPTIONS} />
          </Form.Item>
          <Form.Item name="priority" label="优先级" rules={[{ required: true }]}>
            <Select
              options={[
                { value: 3, label: '普通' },
                { value: 8, label: '紧急' },
                { value: 9, label: '特急' },
              ]}
            />
          </Form.Item>
          <Form.Item name="deptId" label="所属部门">
            <TreeSelect
              treeData={buildTreeData(deptTree)}
              placeholder="选择所属部门"
              allowClear
              treeDefaultExpandAll
            />
          </Form.Item>
          <Form.Item name="materialId" label="关联物料">
            <Select
              showSearch
              placeholder="搜索并选择物料"
              allowClear
              filterOption={false}
              onSearch={setMaterialSearch}
              notFoundContent={null}
              options={filteredMaterials.map((m) => ({
                value: m.id,
                label: `${m.code} - ${m.name} (${m.spec})`,
              }))}
            />
          </Form.Item>
          <Space size={16}>
            <Form.Item name="quantity" label="数量" rules={[{ required: true }]}>
              <InputNumber min={1} style={{ width: 120 }} />
            </Form.Item>
            <Form.Item name="unit" label="单位" rules={[{ required: true }]}>
              <Select
                style={{ width: 100 }}
                options={[
                  { value: '个', label: '个' },
                  { value: '件', label: '件' },
                  { value: '套', label: '套' },
                  { value: 'kg', label: '千克' },
                  { value: 'm', label: '米' },
                  { value: '批', label: '批' },
                ]}
              />
            </Form.Item>
          </Space>
          <Space size={16}>
            <Form.Item name="planStart" label="计划开始时间" rules={[{ required: true, message: '请选择计划开始时间' }]}>
              <DatePicker showTime />
            </Form.Item>
            <Form.Item name="planEnd" label="计划结束时间" rules={[{ required: true, message: '请选择计划结束时间' }]}>
              <DatePicker showTime />
            </Form.Item>
          </Space>
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={submitting} data-testid="wo-create-submit">
                创建工单
              </Button>
              <Button onClick={() => navigate('/work-orders')}>取消</Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  );
};

export default WorkOrderCreatePage;
