import React, { useState } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import { Button, Input, Toast, Card, Tag, DotLoading } from 'antd-mobile';
import { ScanCodeOutline } from 'antd-mobile-icons';
import StatusBadge from '@/components/StatusBadge';
import { scanApi, taskApi } from '@/services/api';
import { useModeStore } from '@/stores/modeStore';
import type { ScanResult } from '@/types';

const ScanPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const mode = useModeStore((s) => s.mode);
  const defaultCode = searchParams.get('orderNo') || '';

  const [code, setCode] = useState(defaultCode);
  const [scanResult, setScanResult] = useState<ScanResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [starting, setStarting] = useState(false);

  const handleScan = async () => {
    if (!code.trim()) {
      Toast.show({ content: '请输入或扫描工单码', position: 'center' });
      return;
    }

    setLoading(true);
    try {
      const result = await scanApi.validate(code.trim());
      setScanResult(result);
      if (!result.valid) {
        Toast.show({ content: result.message || '无效的工单码', position: 'center' });
      }
    } catch {
      Toast.show({ content: '查询失败，请重试', position: 'center' });
    } finally {
      setLoading(false);
    }
  };

  const handleStart = async () => {
    if (!scanResult || !scanResult.valid) return;
    setStarting(true);
    try {
      if (scanResult.orderId) {
        await taskApi.start(scanResult.orderId);
      } else {
        await scanApi.startByScan(code.trim());
      }
      Toast.show({ content: '开工成功！', position: 'center', duration: 1500 });
      setTimeout(() => {
        if (scanResult.orderId) {
          navigate(`/task/${scanResult.orderId}`);
        } else {
          navigate('/task');
        }
      }, 500);
    } catch {
      Toast.show({ content: '开工失败', position: 'center' });
    } finally {
      setStarting(false);
    }
  };

  const handleClear = () => {
    setCode('');
    setScanResult(null);
  };

  // Simple mode: full screen scanner look
  if (mode === 'simple') {
    return (
      <div
        style={{
          minHeight: '100%',
          display: 'flex',
          flexDirection: 'column',
          backgroundColor: '#000',
          color: '#fff',
        }}
      >
        {/* Camera viewfinder area */}
        <div
          style={{
            flex: 1,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            position: 'relative',
            padding: '0 24px',
          }}
        >
          <div
            style={{
              width: '240px',
              height: '240px',
              border: '3px solid rgba(255,255,255,0.6)',
              borderRadius: '16px',
              position: 'relative',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: 'rgba(255,255,255,0.05)',
            }}
          >
            <ScanCodeOutline style={{ fontSize: '80px', color: 'rgba(255,255,255,0.3)' }} />
            {/* Corner decorations */}
            <div style={{ position: 'absolute', top: -2, left: -2, width: '30px', height: '30px', borderTop: '4px solid #1677ff', borderLeft: '4px solid #1677ff', borderRadius: '4px' }} />
            <div style={{ position: 'absolute', top: -2, right: -2, width: '30px', height: '30px', borderTop: '4px solid #1677ff', borderRight: '4px solid #1677ff', borderRadius: '4px' }} />
            <div style={{ position: 'absolute', bottom: -2, left: -2, width: '30px', height: '30px', borderBottom: '4px solid #1677ff', borderLeft: '4px solid #1677ff', borderRadius: '4px' }} />
            <div style={{ position: 'absolute', bottom: -2, right: -2, width: '30px', height: '30px', borderBottom: '4px solid #1677ff', borderRight: '4px solid #1677ff', borderRadius: '4px' }} />
          </div>
          <p style={{ fontSize: '14px', color: 'rgba(255,255,255,0.6)', marginTop: '20px' }}>
            请将二维码对准取景框
          </p>
        </div>

        {/* Manual input area */}
        <div
          style={{
            padding: '20px 16px',
            paddingBottom: 'calc(20px + env(safe-area-inset-bottom, 0px))',
            backgroundColor: '#1a1a1a',
            borderTopLeftRadius: '20px',
            borderTopRightRadius: '20px',
          }}
        >
          <div
            style={{
              display: 'flex',
              gap: '10px',
              alignItems: 'center',
              marginBottom: '16px',
            }}
          >
            <input
              value={code}
              onChange={(e) => setCode(e.target.value.toUpperCase())}
              placeholder="手动输入工单号"
              style={{
                flex: 1,
                height: '50px',
                fontSize: '18px',
                backgroundColor: '#333',
                color: '#fff',
                border: '2px solid #444',
                borderRadius: '12px',
                padding: '0 16px',
                outline: 'none',
                letterSpacing: '1px',
              }}
              onFocus={(e) => (e.target.style.borderColor = '#1677ff')}
              onBlur={(e) => (e.target.style.borderColor = '#444')}
            />
            {code && (
              <button
                onClick={handleClear}
                style={{
                  padding: '8px 12px',
                  backgroundColor: '#444',
                  color: '#fff',
                  border: 'none',
                  borderRadius: '8px',
                  fontSize: '14px',
                  cursor: 'pointer',
                }}
              >
                清除
              </button>
            )}
          </div>

          <Button
            block
            size="large"
            loading={loading}
            onClick={handleScan}
            style={{
              height: '50px',
              backgroundColor: '#1677ff',
              color: '#fff',
              fontSize: '18px',
              fontWeight: 700,
              borderRadius: '12px',
              border: 'none',
              marginBottom: '12px',
            }}
          >
            查询工单
          </Button>
        </div>

        {/* Scan Result */}
        {scanResult && (
          <div
            style={{
              position: 'fixed',
              top: 0,
              left: 0,
              right: 0,
              bottom: 0,
              backgroundColor: 'rgba(0,0,0,0.7)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              zIndex: 1000,
              padding: '24px',
            }}
            onClick={() => setScanResult(null)}
          >
            <Card
              style={{
                width: '100%',
                maxWidth: '340px',
                borderRadius: '16px',
                overflow: 'hidden',
              }}
              onClick={(e) => e.stopPropagation()}
            >
              <div style={{ padding: '20px' }}>
                <div style={{ textAlign: 'center', marginBottom: '16px' }}>
                  <div
                    style={{
                      width: '48px',
                      height: '48px',
                      borderRadius: '50%',
                      backgroundColor: scanResult.valid ? '#00b578' : '#ff3141',
                      color: '#fff',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      margin: '0 auto 12px',
                      fontSize: '24px',
                    }}
                  >
                    {scanResult.valid ? '✓' : '✗'}
                  </div>
                  <div style={{ fontSize: '16px', fontWeight: 600, color: '#333' }}>
                    {scanResult.valid ? '工单验证通过' : '工单无效'}
                  </div>
                  {scanResult.message && (
                    <div style={{ fontSize: '13px', color: '#999', marginTop: '4px' }}>
                      {scanResult.message}
                    </div>
                  )}
                </div>

                <div style={{ fontSize: '14px', color: '#333', marginBottom: '4px' }}>
                  {scanResult.title || scanResult.orderNo}
                </div>
                <div style={{ display: 'flex', justifyContent: 'center', marginTop: '8px' }}>
                  {scanResult.status && <StatusBadge status={scanResult.status} size="small" />}
                </div>

                <div style={{ display: 'flex', gap: '10px', marginTop: '20px' }}>
                  <Button
                    style={{ flex: 1, borderRadius: '10px' }}
                    fill="none"
                    onClick={() => setScanResult(null)}
                  >
                    关闭
                  </Button>
                  {scanResult.valid && (
                    <Button
                      style={{
                        flex: 1,
                        backgroundColor: '#00b578',
                        color: '#fff',
                        borderRadius: '10px',
                        border: 'none',
                        fontWeight: 600,
                      }}
                      loading={starting}
                      onClick={handleStart}
                    >
                      开工
                    </Button>
                  )}
                </div>
              </div>
            </Card>
          </div>
        )}
      </div>
    );
  }

  // Detail mode
  return (
    <div style={{ padding: '16px', backgroundColor: '#f5f5f5', minHeight: '100%' }}>
      <Card style={{ borderRadius: '12px', marginBottom: '16px' }}>
        <div style={{ textAlign: 'center', padding: '20px 0' }}>
          <ScanCodeOutline style={{ fontSize: '56px', color: '#1677ff' }} />
          <p style={{ fontSize: '14px', color: '#666', marginTop: '8px' }}>
            请扫描工单上的二维码
          </p>
        </div>
      </Card>

      <Card style={{ borderRadius: '12px' }}>
        <div style={{ fontSize: '14px', fontWeight: 600, marginBottom: '12px', color: '#333' }}>
          手动输入工单编号
        </div>
        <div style={{ display: 'flex', gap: '10px', marginBottom: '12px' }}>
          <Input
            placeholder="输入工单编号"
            value={code}
            onChange={setCode}
            style={{
              flex: 1,
              '--font-size': '16px',
              '--placeholder-color': '#bbb',
            } as React.CSSProperties}
          />
        </div>

        <div style={{ display: 'flex', gap: '10px' }}>
          <Button
            style={{ flex: 1, borderRadius: '10px' }}
            fill="none"
            onClick={handleClear}
          >
            清空
          </Button>
          <Button
            style={{
              flex: 1,
              backgroundColor: '#1677ff',
              color: '#fff',
              borderRadius: '10px',
              border: 'none',
            }}
            loading={loading}
            onClick={handleScan}
          >
            查询
          </Button>
        </div>
      </Card>

      {scanResult && (
        <Card style={{ borderRadius: '12px', marginTop: '16px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '12px' }}>
            <Tag color={scanResult.valid ? 'success' : 'danger'}>
              {scanResult.valid ? '验证通过' : '无效'}
            </Tag>
            {scanResult.status && <StatusBadge status={scanResult.status} />}
          </div>
          <div style={{ fontSize: '15px', fontWeight: 600, marginBottom: '8px' }}>
            {scanResult.title || scanResult.orderNo}
          </div>
          {scanResult.message && (
            <div style={{ fontSize: '13px', color: '#999', marginBottom: '12px' }}>
              {scanResult.message}
            </div>
          )}
          {scanResult.valid && (
            <Button
              block
              loading={starting}
              onClick={handleStart}
              style={{
                backgroundColor: '#00b578',
                color: '#fff',
                borderRadius: '10px',
                border: 'none',
                height: '44px',
                fontWeight: 600,
              }}
            >
              确认开工
            </Button>
          )}
        </Card>
      )}
    </div>
  );
};

export default ScanPage;
