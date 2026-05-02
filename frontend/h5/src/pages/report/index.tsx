import React, { useState } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import {
  Form,
  Input,
  Button,
  Toast,
  Modal,
  DotLoading,
} from 'antd-mobile';
import { CheckCircleFill } from 'antd-mobile-icons';
import { taskApi } from '@/services/api';
import { useModeStore } from '@/stores/modeStore';

const ReportPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const mode = useModeStore((s) => s.mode);
  const defaultOrderId = searchParams.get('orderId');

  const [orderId, setOrderId] = useState(defaultOrderId || '');
  const [completedQty, setCompletedQty] = useState('');
  const [scrapQty, setScrapQty] = useState('');
  const [remark, setRemark] = useState('');
  const [loading, setLoading] = useState(false);
  const [showSuccess, setShowSuccess] = useState(false);

  const handleSubmit = async () => {
    if (!orderId) {
      Toast.show({ content: '请选择工单', position: 'center' });
      return;
    }
    if (!completedQty || Number(completedQty) <= 0) {
      Toast.show({ content: '请输入完成数量', position: 'center' });
      return;
    }

    setLoading(true);
    try {
      await taskApi.report({
        orderId: Number(orderId),
        completedQty: Number(completedQty),
        scrapQty: scrapQty ? Number(scrapQty) : undefined,
        remark: remark || undefined,
      });
      setShowSuccess(true);
      setTimeout(() => {
        setShowSuccess(false);
        navigate('/task');
      }, 1500);
    } catch {
      Toast.show({ content: '报工失败', position: 'center' });
    } finally {
      setLoading(false);
    }
  };

  if (mode === 'simple') {
    return (
      <div style={{ padding: '16px' }}>
        <div
          style={{
            backgroundColor: '#fff',
            borderRadius: '16px',
            padding: '24px 20px',
            boxShadow: '0 2px 12px rgba(0,0,0,0.06)',
          }}
        >
          <div style={{ textAlign: 'center', marginBottom: '32px' }}>
            <div style={{ fontSize: '14px', color: '#999', marginBottom: '8px' }}>工单编号</div>
            <input
              value={orderId}
              onChange={(e) => setOrderId(e.target.value)}
              placeholder="输入工单号"
              style={{
                width: '100%',
                height: '52px',
                fontSize: '20px',
                textAlign: 'center',
                border: '2px solid #e8e8e8',
                borderRadius: '12px',
                outline: 'none',
                padding: '0 16px',
                boxSizing: 'border-box',
              }}
              onFocus={(e) => (e.target.style.borderColor = '#1677ff')}
              onBlur={(e) => (e.target.style.borderColor = '#e8e8e8')}
            />
          </div>

          <div style={{ textAlign: 'center', marginBottom: '24px' }}>
            <div style={{ fontSize: '14px', color: '#999', marginBottom: '12px' }}>完成数量</div>
            <div
              style={{
                fontSize: '64px',
                fontWeight: 700,
                color: '#1677ff',
                textAlign: 'center',
                marginBottom: '16px',
              }}
            >
              {completedQty || '0'}
            </div>
            <div style={{ display: 'flex', gap: '8px', justifyContent: 'center', flexWrap: 'wrap' }}>
              {['10', '20', '50', '100'].map((n) => (
                <button
                  key={n}
                  onClick={() => setCompletedQty(String(Number(completedQty || 0) + Number(n)))}
                  style={{
                    padding: '8px 20px',
                    fontSize: '16px',
                    fontWeight: 600,
                    backgroundColor: '#f0f5ff',
                    color: '#1677ff',
                    border: '1px solid #d6e4ff',
                    borderRadius: '8px',
                    cursor: 'pointer',
                    minWidth: '60px',
                  }}
                >
                  +{n}
                </button>
              ))}
            </div>
          </div>

          <input
            value={scrapQty}
            onChange={(e) => setScrapQty(e.target.value.replace(/\D/g, ''))}
            placeholder="报废数量（可选）"
            type="number"
            inputMode="numeric"
            style={{
              width: '100%',
              height: '44px',
              fontSize: '16px',
              border: '1px solid #e8e8e8',
              borderRadius: '10px',
              outline: 'none',
              padding: '0 16px',
              boxSizing: 'border-box',
              marginBottom: '20px',
            }}
          />

          <Button
            block
            size="large"
            loading={loading}
            onClick={handleSubmit}
            style={{
              height: '52px',
              backgroundColor: '#1677ff',
              color: '#fff',
              fontSize: '20px',
              fontWeight: 700,
              borderRadius: '12px',
              border: 'none',
            }}
          >
            确认报工
          </Button>
        </div>

        <Modal
          visible={showSuccess}
          content={
            <div style={{ textAlign: 'center', padding: '20px' }}>
              <CheckCircleFill style={{ fontSize: '64px', color: '#00b578' }} />
              <div style={{ fontSize: '18px', fontWeight: 600, marginTop: '12px', color: '#333' }}>
                报工成功
              </div>
            </div>
          }
          showCloseButton={false}
        />
      </div>
    );
  }

  // Detail mode
  return (
    <div style={{ padding: '16px' }}>
      <div
        style={{
          backgroundColor: '#fff',
          borderRadius: '16px',
          padding: '20px',
          boxShadow: '0 2px 12px rgba(0,0,0,0.06)',
        }}
      >
        <Form layout="vertical">
          <Form.Item label="工单编号" required>
            <Input
              placeholder="请输入或选择工单编号"
              value={orderId}
              onChange={setOrderId}
              style={{ '--font-size': '15px', '--placeholder-color': '#bbb' } as React.CSSProperties}
            />
          </Form.Item>

          <Form.Item label="完成数量" required>
            <Input
              placeholder="请输入完成数量"
              value={completedQty}
              onChange={(v) => setCompletedQty(v.replace(/\D/g, ''))}
              type="number"
              inputMode="numeric"
              style={{ '--font-size': '15px', '--placeholder-color': '#bbb' } as React.CSSProperties}
            />
          </Form.Item>

          <Form.Item label="报废数量">
            <Input
              placeholder="可选"
              value={scrapQty}
              onChange={(v) => setScrapQty(v.replace(/\D/g, ''))}
              type="number"
              inputMode="numeric"
              style={{ '--font-size': '15px', '--placeholder-color': '#bbb' } as React.CSSProperties}
            />
          </Form.Item>

          <Form.Item label="备注">
            <Input
              placeholder="可选填写备注"
              value={remark}
              onChange={setRemark}
              style={{ '--font-size': '15px', '--placeholder-color': '#bbb' } as React.CSSProperties}
            />
          </Form.Item>
        </Form>

        <Button
          block
          size="large"
          loading={loading}
          onClick={handleSubmit}
          style={{
            marginTop: '12px',
            height: '48px',
            backgroundColor: '#1677ff',
            color: '#fff',
            fontSize: '17px',
            fontWeight: 700,
            borderRadius: '12px',
            border: 'none',
          }}
        >
          提交报工
        </Button>
      </div>

      <Modal
        visible={showSuccess}
        content={
          <div style={{ textAlign: 'center', padding: '20px' }}>
            <CheckCircleFill style={{ fontSize: '64px', color: '#00b578' }} />
            <div style={{ fontSize: '18px', fontWeight: 600, marginTop: '12px', color: '#333' }}>
              报工成功
            </div>
          </div>
        }
        showCloseButton={false}
      />
    </div>
  );
};

export default ReportPage;
