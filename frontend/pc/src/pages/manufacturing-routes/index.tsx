import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Button,
  Card,
  Checkbox,
  DatePicker,
  Dropdown,
  Form,
  Input,
  InputNumber,
  message,
  Modal,
  Select,
  Space,
  Spin,
  Switch,
  Table,
  Tag,
  TreeSelect,
  Alert,
} from 'antd';
import type { MenuProps } from 'antd';
import {
  PartitionOutlined,
  PlusOutlined,
  MoreOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import type { ColumnsType } from 'antd/es/table';
import type { Department, Material, ProductRoute, ProductRouteStep } from '@/types';
import {
  manufacturingApi,
  departmentApi,
  materialApi,
} from '@/services/api';
import { useAuthStore } from '@/stores/authStore';
import { useDict } from '@/hooks/useDict';
import { ORDER_TYPE_OPTIONS } from '@/utils/constants';
import { formatRequestError } from '@/utils/helpers';
const { TextArea } = Input;

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function buildTreeData(depts: Department[]): any[] {
  return depts.map((d) => ({
    title: `${d.code ? `${d.code} ` : ''}${d.name}`,
    value: d.id,
    key: d.id,
    children: d.children ? buildTreeData(d.children) : undefined,
  }));
}

export const ManufacturingRoutesPage: React.FC = () => {
  const navigate = useNavigate();
  const user = useAuthStore((s) => s.user);
  const { options: equipTypeSelectOptions, getItemName } = useDict('EQUIPMENT_TYPE');
  const [loading, setLoading] = useState(true);
  const [routesLoadError, setRoutesLoadError] = useState<string | null>(null);
  const [routes, setRoutes] = useState<ProductRoute[]>([]);
  const [materials, setMaterials] = useState<Material[]>([]);
  const [deptTree, setDeptTree] = useState<Department[]>([]);
  const [filterEquipmentTypeCode, setFilterEquipmentTypeCode] = useState<string | undefined>();
  const [activeOnly, setActiveOnly] = useState(true);

  const [createOpen, setCreateOpen] = useState(false);
  const [createSubmitting, setCreateSubmitting] = useState(false);
  const [createForm] = Form.useForm();

  const [metaOpen, setMetaOpen] = useState(false);
  const [metaRoute, setMetaRoute] = useState<ProductRoute | null>(null);
  const [metaSubmitting, setMetaSubmitting] = useState(false);
  const [metaForm] = Form.useForm();

  const [stepsOpen, setStepsOpen] = useState(false);
  const [stepsRoute, setStepsRoute] = useState<ProductRoute | null>(null);
  const [stepsSubmitting, setStepsSubmitting] = useState(false);
  const [stepsLoading, setStepsLoading] = useState(false);
  const [stepsForm] = Form.useForm();

  const [genOpen, setGenOpen] = useState(false);
  const [genRoute, setGenRoute] = useState<ProductRoute | null>(null);
  const [genSubmitting, setGenSubmitting] = useState(false);
  const [genForm] = Form.useForm();

  const [presetOpen, setPresetOpen] = useState(false);
  const [presetTarget, setPresetTarget] = useState<ProductRoute | null>(null);
  const [presetExistingStepCount, setPresetExistingStepCount] = useState(0);
  const [presetSubmitting, setPresetSubmitting] = useState(false);
  const [presetForm] = Form.useForm();

  const matLabel = useCallback(
    (id: number) => {
      const m = materials.find((x) => x.id === id);
      return m ? `${m.code} ${m.name}` : `#${id}`;
    },
    [materials],
  );

  const fetchAll = useCallback(async () => {
    setLoading(true);
    let routesOk = false;
    try {
      const rList = await manufacturingApi.list({
        ...(filterEquipmentTypeCode ? { equipmentTypeCode: filterEquipmentTypeCode } : {}),
        activeOnly,
      });
      setRoutes(rList);
      routesOk = true;
      setRoutesLoadError(null);
    } catch (err) {
      setRoutes([]);
      const hint = formatRequestError(err);
      setRoutesLoadError(hint);
      message.error(`加载工序模板失败：${hint}`);
    }

    const [matRes, deptRes] = await Promise.allSettled([
      materialApi.list({ pageSize: 300 }),
      departmentApi.tree(),
    ]);

    if (matRes.status === 'fulfilled') {
      setMaterials(matRes.value.data ?? []);
    } else {
      setMaterials([]);
      if (routesOk) {
        message.warning(`物料列表加载失败：${formatRequestError(matRes.reason)}`);
      }
    }

    if (deptRes.status === 'fulfilled') {
      setDeptTree(deptRes.value);
    } else {
      setDeptTree([]);
      if (routesOk) {
        message.warning(`部门树加载失败：${formatRequestError(deptRes.reason)}`);
      }
    }

    setLoading(false);
  }, [filterEquipmentTypeCode, activeOnly]);

  useEffect(() => {
    void fetchAll();
  }, [fetchAll]);

  const materialOptions = useMemo(
    () =>
      materials.map((m) => ({
        label: `${m.code} · ${m.name}`,
        value: m.id,
      })),
    [materials],
  );

  const openCreate = () => {
    createForm.resetFields();
    createForm.setFieldsValue({
      isActive: true,
      applyStandardSteps: false,
    });
    setCreateOpen(true);
  };

  const submitCreate = async () => {
    const v = await createForm.validateFields();
    setCreateSubmitting(true);
    try {
      const created = await manufacturingApi.create({
        equipmentTypeCode: v.equipmentTypeCode,
        materialId: v.materialId,
        name: v.name,
        remark: v.remark ?? '',
        isActive: Boolean(v.isActive),
      });

      if (v.applyStandardSteps) {
        const eq = String(v.equipmentTypeCode ?? '').trim();
        if (!eq) {
          message.warning('模板已创建。未写入标准工序：请先选择具体设备类型（非「全设备类型」）。');
        } else {
          try {
            await manufacturingApi.applyEquipmentPreset(created.id, {
              defaultDeptId: Number(v.presetDeptId),
            });
            message.success('已新建工序模板并写入标准工序');
          } catch {
            message.error('模板已创建，但标准工序写入失败，可在「更多 → 填入标准工序」重试');
          }
        }
      } else {
        message.success('已新建工序模板');
      }

      setCreateOpen(false);
      await fetchAll();
    } catch {
      message.error('创建失败');
    } finally {
      setCreateSubmitting(false);
    }
  };

  const openMeta = (r: ProductRoute) => {
    setMetaRoute(r);
    metaForm.setFieldsValue({
      name: r.name,
      remark: r.remark,
      isActive: r.isActive,
      equipmentTypeCode: r.equipmentTypeCode || undefined,
    });
    setMetaOpen(true);
  };

  const submitMeta = async () => {
    if (!metaRoute) return;
    const v = await metaForm.validateFields();
    setMetaSubmitting(true);
    try {
      await manufacturingApi.updateMeta(metaRoute.id, {
        name: v.name,
        remark: v.remark,
        isActive: v.isActive,
        equipmentTypeCode: String(v.equipmentTypeCode ?? '').trim(),
      });
      message.success('已保存');
      setMetaOpen(false);
      await fetchAll();
    } catch {
      message.error('保存失败');
    } finally {
      setMetaSubmitting(false);
    }
  };

  const openSteps = async (r: ProductRoute) => {
    setStepsRoute(r);
    setStepsOpen(true);
    setStepsLoading(true);
    stepsForm.resetFields();
    try {
      const loaded = await manufacturingApi.steps(r.id);
      if (loaded.length === 0) {
        stepsForm.setFieldsValue({
          steps: [
            {
              seqOrder: 10,
              stepName: '',
              deptId: undefined,
              orderType: 1,
              planQty: 1,
              perUnit: true,
              requireInspection: true,
              approvedHours: 0,
              remark: '',
            },
          ],
        });
      } else {
        stepsForm.setFieldsValue({
          steps: loaded.map((s) => ({
            seqOrder: s.seqOrder,
            stepName: s.stepName,
            deptId: s.deptId,
            orderType: s.orderType,
            planQty: s.planQty,
            perUnit: s.perUnit,
            requireInspection: s.requireInspection,
            approvedHours: s.approvedHours,
            remark: s.remark,
          })),
        });
      }
    } catch {
      message.error('加载工序步骤失败');
    } finally {
      setStepsLoading(false);
    }
  };

  const submitSteps = async () => {
    if (!stepsRoute) return;
    const v = await stepsForm.validateFields();
    type Row = Record<string, unknown>;
    const rows = (v.steps as Row[]) ?? [];
    const mapped: Partial<ProductRouteStep>[] = rows.map((row) => ({
      seqOrder: Number(row.seqOrder),
      stepName: String(row.stepName ?? ''),
      deptId: Number(row.deptId),
      orderType: Number(row.orderType),
      planQty: Number(row.planQty) > 0 ? Number(row.planQty) : 1,
      perUnit: Boolean(row.perUnit),
      requireInspection: Boolean(row.requireInspection),
      approvedHours: Number(row.approvedHours) || 0,
      remark: String(row.remark ?? ''),
    }));

    const seen = new Set<number>();
    for (const step of mapped) {
      const seq = step.seqOrder ?? 0;
      if (seq <= 0) {
        message.error('步骤序号必须为正数');
        return;
      }
      if (seen.has(seq)) {
        message.error(`重复序号 ${seq}`);
        return;
      }
      seen.add(seq);
    }

    setStepsSubmitting(true);
    try {
      await manufacturingApi.replaceSteps(stepsRoute.id, mapped);
      message.success('工序编排已保存');
      setStepsOpen(false);
      await fetchAll();
    } catch {
      message.error('保存失败');
    } finally {
      setStepsSubmitting(false);
    }
  };

  const openGenerate = (r: ProductRoute) => {
    if (!user?.id) {
      message.error('未获取登录用户 ID，无法拆单');
      return;
    }
    setGenRoute(r);
    genForm.resetFields();
    genForm.setFieldsValue({
      materialId: r.materialId,
      totalUnits: 1,
      startUnit: 1,
      priority: 5,
      planStart: dayjs(),
      planEnd: dayjs().add(7, 'day'),
    });
    setGenOpen(true);
  };

  const submitGenerate = async () => {
    if (!genRoute || !user?.id) return;
    const v = await genForm.validateFields();
    const ps = v.planStart as dayjs.Dayjs;
    const pe = v.planEnd as dayjs.Dayjs;
    setGenSubmitting(true);
    try {
      const res = await manufacturingApi.generateWorkOrders(genRoute.id, {
        materialId: genRoute.materialId,
        contractLabel: v.contractLabel,
        totalUnits: Number(v.totalUnits),
        startUnit: v.startUnit != null ? Number(v.startUnit) : 1,
        endUnit: v.endUnit != null ? Number(v.endUnit) : undefined,
        planStart: ps.format('YYYY-MM-DD'),
        planEnd: pe.format('YYYY-MM-DD'),
        priority: Number(v.priority) || 5,
        createdBy: user.id,
        clientBatchId: v.clientBatchId ? String(v.clientBatchId).trim() : undefined,
        extraDescription: v.extraDescription,
      });
      Modal.success({
        title: res.message || '拆单完成',
        width: 480,
        content: (
          <Space direction="vertical" style={{ width: '100%' }}>
            <span>批次标识：{res.batchId || '—'}</span>
            <span>工单数：{res.workOrders?.length ?? 0}</span>
            {res.batchId ? (
              <Button
                type="primary"
                block
                onClick={() => {
                  Modal.destroyAll();
                  navigate(`/work-orders/pool?route_batch_id=${encodeURIComponent(res.batchId)}`);
                }}
              >
                前往抢单池（按此批次筛选）
              </Button>
            ) : null}
          </Space>
        ),
      });
      setGenOpen(false);
    } catch {
      message.error('拆单失败（请检查模板工序、时间与合同号是否正确）');
    } finally {
      setGenSubmitting(false);
    }
  };

  const openApplyPresetModal = async (r: ProductRoute) => {
    if (!String(r.equipmentTypeCode ?? '').trim()) {
      message.warning('请先为此模板选择具体设备类型（非「全设备类型」），标准工序按设备类型生成。');
      return;
    }
    try {
      const steps = await manufacturingApi.steps(r.id);
      setPresetExistingStepCount(steps.length);
    } catch {
      message.error('无法读取当前工序步骤');
      return;
    }
    setPresetTarget(r);
    presetForm.resetFields();
    setPresetOpen(true);
  };

  const submitPresetApply = async () => {
    if (!presetTarget) return;
    const v = await presetForm.validateFields();
    setPresetSubmitting(true);
    try {
      await manufacturingApi.applyEquipmentPreset(presetTarget.id, {
        defaultDeptId: Number(v.defaultDeptId),
      });
      message.success('已写入标准工序');
      setPresetOpen(false);
      setPresetTarget(null);
      await fetchAll();
    } catch {
      message.error('写入失败（请确认设备类型已入库且责任部门有效）');
    } finally {
      setPresetSubmitting(false);
    }
  };

  const rowMenu = useCallback(
    (r: ProductRoute): MenuProps['items'] => [
      {
        key: 'steps',
        label: '工序编排',
        onClick: () => void openSteps(r),
      },
      {
        key: 'preset',
        label: '填入标准工序',
        onClick: () => void openApplyPresetModal(r),
      },
      {
        key: 'wizard',
        label: '批量拆单向导',
        onClick: () => openGenerate(r),
      },
      {
        key: 'meta',
        label: '编辑基本信息',
        onClick: () => openMeta(r),
      },
    ],
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [user?.id],
  );

  const columns: ColumnsType<ProductRoute> = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      render: (_, row) => (
        <Space>
          <PartitionOutlined />
          <span>{row.name}</span>
          <Tag color="purple">v{row.version}</Tag>
        </Space>
      ),
    },
    {
      title: '设备类型',
      dataIndex: 'equipmentTypeCode',
      key: 'equipmentTypeCode',
      ellipsis: true,
      render: (_: unknown, row) =>
        row.equipmentTypeCode?.trim() ? getItemName(row.equipmentTypeCode) : <Tag color="blue">全设备类型</Tag>,
    },
    {
      title: '绑定物料',
      dataIndex: 'materialId',
      key: 'materialId',
      ellipsis: true,
      render: (id: number) => matLabel(id),
    },
    {
      title: '状态',
      dataIndex: 'isActive',
      key: 'isActive',
      render: (v: boolean) => (v ? <Tag color="success">启用</Tag> : <Tag>停用</Tag>),
    },
    {
      title: '备注',
      dataIndex: 'remark',
      key: 'remark',
      ellipsis: true,
    },
    {
      title: '操作',
      key: 'actions',
      width: 140,
      render: (_, row) => (
        <Dropdown menu={{ items: rowMenu(row) }} trigger={['click']}>
          <Button icon={<MoreOutlined />} size="small">
            更多
          </Button>
        </Dropdown>
      ),
    },
  ];

  return (
    <div>
      <Card
        title="工序模板"
        extra={
          <Space wrap>
            <Select<string>
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="设备类型（全部）"
              style={{ width: 240 }}
              options={equipTypeSelectOptions}
              value={filterEquipmentTypeCode}
              onChange={(v) =>
                setFilterEquipmentTypeCode(typeof v === 'string' && v.length > 0 ? v : undefined)
              }
            />
            <Checkbox checked={activeOnly} onChange={(e) => setActiveOnly(e.target.checked)}>
              仅启用
            </Checkbox>
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
              新建模板
            </Button>
          </Space>
        }
      >
        {routesLoadError ? (
          <Alert
            type="error"
            showIcon
            closable
            style={{ marginBottom: 16 }}
            message="无法加载工序模板列表"
            description={routesLoadError}
            onClose={() => setRoutesLoadError(null)}
          />
        ) : null}
        <Spin spinning={loading}>
          <Table columns={columns} dataSource={routes} rowKey="id" pagination={false} />
        </Spin>
      </Card>

      <Modal
        title="新建工序模板"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        confirmLoading={createSubmitting}
        onOk={() => void submitCreate()}
      >
        <Form form={createForm} layout="vertical">
          <Form.Item
            name="equipmentTypeCode" label="设备类型"
          >
            <Select allowClear showSearch optionFilterProp="label" placeholder="不选则适配所有设备类型" options={equipTypeSelectOptions} />
          </Form.Item>
          <Form.Item name="materialId" label="绑定物料" rules={[{ required: true, message: '请选择物料' }]}>
            <Select showSearch optionFilterProp="label" placeholder="物料（拆单校验用）" options={materialOptions} />
          </Form.Item>
          <Form.Item name="name" label="模板名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="例如：化成-默认路线" />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input placeholder="可选" />
          </Form.Item>
          <Form.Item name="isActive" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item name="applyStandardSteps" valuePropName="checked" style={{ marginBottom: 8 }}>
            <Checkbox>创建后自动填入该设备类型的标准工序</Checkbox>
          </Form.Item>
          <Form.Item noStyle shouldUpdate={(prev, cur) => prev.applyStandardSteps !== cur.applyStandardSteps}>
            {({ getFieldValue }) =>
              getFieldValue('applyStandardSteps') ? (
                <Form.Item
                  name="presetDeptId"
                  label="标准工序责任部门"
                  rules={[{ required: true, message: '请选择部门' }]}
                >
                  <TreeSelect
                    placeholder="写入每条步骤的 dept_id"
                    treeData={buildTreeData(deptTree)}
                    showSearch
                    treeNodeFilterProp="title"
                    allowClear
                    style={{ width: '100%' }}
                  />
                </Form.Item>
              ) : null
            }
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="基本信息"
        open={metaOpen && !!metaRoute}
        onCancel={() => setMetaOpen(false)}
        confirmLoading={metaSubmitting}
        onOk={() => void submitMeta()}
      >
        <Form form={metaForm} layout="vertical">
          <Form.Item
            name="equipmentTypeCode" label="设备类型"
          >
            <Select allowClear showSearch optionFilterProp="label" placeholder="不选则适配所有设备类型" options={equipTypeSelectOptions} />
          </Form.Item>
          <Form.Item name="name" label="模板名称" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input />
          </Form.Item>
          <Form.Item name="isActive" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={stepsRoute ? `工序编排 — ${stepsRoute.name}` : '工序编排'}
        width={1100}
        open={stepsOpen}
        onCancel={() => setStepsOpen(false)}
        confirmLoading={stepsSubmitting}
        okText="保存"
        onOk={() => void submitSteps()}
        destroyOnHidden
      >
        <Spin spinning={stepsLoading}>
          <Form form={stepsForm} layout="vertical">
            <Form.List name="steps">
              {(fields, { add, remove }) => (
                <div style={{ overflowX: 'auto' }}>
                  <Space direction="vertical" style={{ width: '100%' }}>
                    <Button type="dashed" onClick={() => add()} block icon={<PlusOutlined />}>
                      追加步骤
                    </Button>
                    {fields.map((field) => (
                      <Card key={field.key} size="small" style={{ marginBottom: 8 }}>
                        <Space wrap align="start">
                          <Form.Item
                            {...field}
                            name={[field.name, 'seqOrder']}
                            rules={[{ required: true }]}
                            style={{ marginBottom: 0, width: 100 }}
                          >
                            <InputNumber min={1} placeholder="序号" style={{ width: '100%' }} />
                          </Form.Item>
                          <Form.Item
                            {...field}
                            name={[field.name, 'stepName']}
                            rules={[{ required: true, message: '工序名' }]}
                            style={{ marginBottom: 0, flex: '1 1 180px', minWidth: 160 }}
                          >
                            <Input placeholder="工序名称" />
                          </Form.Item>
                          <Form.Item
                            {...field}
                            name={[field.name, 'deptId']}
                            rules={[{ required: true, message: '部门' }]}
                            style={{ marginBottom: 0, width: 220 }}
                          >
                            <TreeSelect
                              placeholder="车间/部门"
                              treeData={buildTreeData(deptTree)}
                              showSearch
                              treeNodeFilterProp="title"
                              allowClear
                            />
                          </Form.Item>
                          <Form.Item
                            {...field}
                            name={[field.name, 'orderType']}
                            rules={[{ required: true }]}
                            style={{ marginBottom: 0, width: 160 }}
                          >
                            <Select options={ORDER_TYPE_OPTIONS} placeholder="工单类型" />
                          </Form.Item>
                          <Form.Item
                            {...field}
                            name={[field.name, 'planQty']}
                            style={{ marginBottom: 0, width: 100 }}
                          >
                            <InputNumber min={1} placeholder="数量" style={{ width: '100%' }} />
                          </Form.Item>
                          <Form.Item {...field} name={[field.name, 'approvedHours']} style={{ marginBottom: 0, width: 100 }}>
                            <InputNumber min={0} step={0.5} placeholder="定额工时" style={{ width: '100%' }} />
                          </Form.Item>
                          <Form.Item {...field} name={[field.name, 'perUnit']} valuePropName="checked" style={{ marginBottom: 0 }}>
                            <Switch checkedChildren="每件" unCheckedChildren="合同级一次" />
                          </Form.Item>
                          <Form.Item {...field} name={[field.name, 'requireInspection']} valuePropName="checked" style={{ marginBottom: 0 }}>
                            <Switch checkedChildren="需检" unCheckedChildren="免检" />
                          </Form.Item>
                          <Button danger type="link" onClick={() => remove(field.name)}>
                            删除
                          </Button>
                        </Space>
                        <Form.Item {...field} name={[field.name, 'remark']} style={{ marginBottom: 0, marginTop: 8 }}>
                          <Input placeholder="步骤备注" />
                        </Form.Item>
                      </Card>
                    ))}
                  </Space>
                </div>
              )}
            </Form.List>
          </Form>
        </Spin>
      </Modal>

      <Modal
        title={genRoute ? `批量拆单 — ${genRoute.name}` : '批量拆单'}
        open={genOpen}
        onCancel={() => setGenOpen(false)}
        confirmLoading={genSubmitting}
        okText="生成草稿工单"
        onOk={() => void submitGenerate()}
        width={640}
      >
        <Form form={genForm} layout="vertical">
          <Form.Item name="materialId" label="物料 ID（只读）">
            <Input disabled />
          </Form.Item>
          <Form.Item
            name="contractLabel"
            label="合同/批次简称"
            rules={[{ required: true, message: '用于工单标题前缀' }]}
          >
            <Input placeholder="例如：客户-A 合同101" />
          </Form.Item>
          <Space wrap style={{ width: '100%' }}>
            <Form.Item name="totalUnits" label="总套数" rules={[{ required: true }]}>
              <InputNumber min={1} style={{ width: 120 }} />
            </Form.Item>
            <Form.Item name="startUnit" label="起始套序号">
              <InputNumber min={1} style={{ width: 120 }} />
            </Form.Item>
            <Form.Item name="endUnit" label="结束套序号（默认同总套数）">
              <InputNumber min={1} style={{ width: 160 }} />
            </Form.Item>
          </Space>
          <Space wrap style={{ width: '100%' }}>
            <Form.Item name="planStart" label="计划开始日期" rules={[{ required: true }]}>
              <DatePicker picker="date" />
            </Form.Item>
            <Form.Item name="planEnd" label="计划结束日期" rules={[{ required: true }]}>
              <DatePicker picker="date" />
            </Form.Item>
          </Space>
          <Form.Item name="priority" label="优先级（1–127）">
            <InputNumber min={1} max={127} style={{ width: 160 }} />
          </Form.Item>
          <Form.Item name="clientBatchId" label="幂等批次 ID（可选，再次提交同 ID 返回已生成工单）">
            <Input placeholder="手动指定或留空由系统生成 UUID" />
          </Form.Item>
          <Form.Item name="extraDescription" label="附加说明">
            <TextArea rows={3} placeholder="写入工单描述的补充段落" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={presetTarget ? `填入标准工序 — ${presetTarget.name}` : '填入标准工序'}
        open={presetOpen}
        onCancel={() => {
          setPresetOpen(false);
          setPresetTarget(null);
        }}
        confirmLoading={presetSubmitting}
        okText="覆盖写入"
        onOk={() => void submitPresetApply()}
        destroyOnHidden
      >
        {presetExistingStepCount > 0 ? (
          <Alert
            type="warning"
            showIcon
            style={{ marginBottom: 16 }}
            message={`将覆盖现有 ${presetExistingStepCount} 条工序步骤（整表替换），操作不可撤销。`}
          />
        ) : (
          <Alert
            type="info"
            showIcon
            style={{ marginBottom: 16 }}
            message="将根据模板上的设备类型写入内置标准工序序列。"
          />
        )}
        <Form form={presetForm} layout="vertical">
          <Form.Item
            name="defaultDeptId"
            label="责任部门"
            rules={[{ required: true, message: '请选择部门' }]}
          >
            <TreeSelect
              placeholder="车间/部门"
              treeData={buildTreeData(deptTree)}
              showSearch
              treeNodeFilterProp="title"
              allowClear
              style={{ width: '100%' }}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default ManufacturingRoutesPage;
