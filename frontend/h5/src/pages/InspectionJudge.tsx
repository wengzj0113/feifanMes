import React, { useState, useEffect } from 'react';
import {
  NavBar,
  Button,
  Space,
  Tag,
  ProgressBar,
  Toast,
  Result,
} from 'antd-mobile';
import { CheckCircleOutline, CloseCircleOutline, SoundOutline } from 'antd-mobile-icons';
import { useParams, useNavigate } from 'react-router-dom';
import axios from 'axios';

interface InspectionItem {
  id: number;
  name: string;
  standard: string;
  result: 'pass' | 'fail' | null;
  reason4M1E?: string;
}

const InspectionJudge: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  
  const [order, setOrder] = useState<any>(null);
  const [items, setItems] = useState<InspectionItem[]>([
    { id: 1, name: '外观检查', standard: '无划痕、变形', result: null },
    { id: 2, name: '尺寸测量', standard: '±0.05mm', result: null },
    { id: 3, name: '功能测试', standard: '运行正常', result: null },
  ]);
  const [currentResult, setCurrentResult] = useState<'pass' | 'fail' | null>(null);
  const [remark, setRemark] = useState('');
  const [progress, setProgress] = useState(0);
  const [isScanning, setIsScanning] = useState(false);
  const [audio] = useState(new Audio('/sounds/beep.mp3')); // Placeholder for scan sound

  // 4M1E 原因分类
  const fourM1EReasons = {
    man: ['操作失误', '技能不足', '疲劳'],
    machine: ['设备故障', '参数偏差', '维护不足'],
    material: ['材料缺陷', '批次问题', '供应商质量'],
    method: ['工艺不合理', '标准缺失', '操作规程错误'],
    environment: ['温度异常', '湿度影响', '清洁度不足'],
  };

  useEffect(() => {
    // Load order details
    const loadOrder = async () => {
      try {
        const res = await axios.get(`/api/v1/orders/${id}`);
        setOrder(res.data.data);
        setProgress(33); // Initial progress
      } catch (err) {
        Toast.show({ content: '加载工单失败', icon: 'fail' });
      }
    };
    if (id) loadOrder();
  }, [id]);

  const handleScan = () => {
    setIsScanning(true);
    // Play scan sound effect
    audio.play().catch(() => {});
    
    // Simulate scanning animation
    setTimeout(() => {
      setIsScanning(false);
      Toast.show({ 
        content: '扫码成功', 
        icon: <CheckCircleOutline />,
        duration: 1200 
      });
      setProgress(Math.min(100, progress + 33));
    }, 1200);
  };

  const handleItemResult = (itemId: number, result: 'pass' | 'fail') => {
    setItems(items.map(item => 
      item.id === itemId ? { ...item, result, reason4M1E: undefined } : item
    ));
    setCurrentResult(result);
    setProgress(Math.min(100, progress + 15));
  };

  const handleSubmit = async () => {
    const passCount = items.filter(i => i.result === 'pass').length;
    const isPass = passCount === items.length;

    if (items.some(item => !item.result)) {
      Toast.show({ content: '请完成所有检验项目', icon: 'fail' });
      return;
    }

    try {
      const payload = {
        inspector_id: 1, // TODO: get from auth context
        result: isPass ? 1 : 2,
        remark: remark || 'H5质检提交',
        items: items,
      };

      await axios.post(`/api/v1/inspections/${id}/inspect`, payload);
      
      Toast.show({ 
        content: isPass ? '质检通过！工时已计入' : '质检不合格，已进入返工流程', 
        icon: isPass ? <CheckCircleOutline /> : <CloseCircleOutline />,
        duration: 2000
      });
      
      // Success animation delay
      setTimeout(() => navigate('/orders'), 1800);
    } catch (err: any) {
      const msg = err.response?.data?.message || err.message || '提交失败';
      Toast.show({ 
        content: `提交失败: ${msg}`, 
        icon: 'fail',
        duration: 2500 
      });
    }
  };

  const selected4M1E = (category: keyof typeof fourM1EReasons, reason: string) => {
    // In real implementation, this would update the current item's reason
    Toast.show({ content: `选择原因: ${reason}` });
  };

  if (!order) {
    return (
      <div style={{ minHeight: '100vh', background: '#fff' }}>
        <NavBar>加载中...</NavBar>
        <Result status="waiting" title="加载工单信息" />
      </div>
    );
  }

  return (
    <div style={{ minHeight: '100vh', background: '#fff' }}>
      <NavBar 
        onBack={() => navigate(-1)}
        right={<Button color="primary" onClick={handleScan} loading={isScanning}>扫码</Button>}
      >
        质检判定 - {order.orderNo}
      </NavBar>

      <div style={{ padding: 16 }}>
        {/* Order Info */}
        <div style={{ background: '#f5f5f5', padding: 16, borderRadius: 8, marginBottom: 16 }}>
          <h3>{order.title}</h3>
          <Space>
            <Tag color="primary">优先级 {order.priority}</Tag>
            <Tag color={order.requireInspection ? 'warning' : 'success'}>
              {order.requireInspection ? '需质检' : '免检'}
            </Tag>
          </Space>
          <ProgressBar percent={progress} style={{ marginTop: 12 }} />
        </div>

        {/* Inspection Items */}
        <div style={{ marginBottom: 24 }}>
          <h4>检验项目 ({items.length})</h4>
          {items.map(item => (
            <div key={item.id} style={{ 
              padding: 16, 
              background: '#fff', 
              marginBottom: 12, 
              borderRadius: 8,
              border: '1px solid #eee'
            }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
                <div>
                  <div style={{ fontWeight: 600 }}>{item.name}</div>
                  <div style={{ color: '#666', fontSize: 13 }}>标准: {item.standard}</div>
                </div>
                {item.result && (
                  <Tag color={item.result === 'pass' ? 'success' : 'danger'}>
                    {item.result === 'pass' ? '合格' : '不合格'}
                  </Tag>
                )}
              </div>
              
              <Space>
                <Button 
                  color="success" 
                  size="small"
                  data-testid={`qc-pass-${item.id}`}
                  onClick={() => handleItemResult(item.id, 'pass')}
                >
                  <CheckCircleOutline /> 合格
                </Button>
                <Button 
                  color="danger" 
                  size="small"
                  data-testid={`qc-fail-${item.id}`}
                  onClick={() => handleItemResult(item.id, 'fail')}
                >
                  <CloseCircleOutline /> 不合格
                </Button>
              </Space>

              {item.result === 'fail' && (
                <div style={{ marginTop: 12 }}>
                  <div style={{ fontSize: 13, color: '#666', marginBottom: 8 }}>4M1E 原因分析</div>
                  <Space wrap>
                    {Object.entries(fourM1EReasons).map(([category, reasons]) => (
                      reasons.map(reason => (
                        <Tag 
                          key={reason} 
                          onClick={() => selected4M1E(category as keyof typeof fourM1EReasons, reason)}
                          style={{ cursor: 'pointer' }}
                        >
                          {reason}
                        </Tag>
                      ))
                    ))}
                  </Space>
                </div>
              )}
            </div>
          ))}
        </div>

        {/* Remark */}
        <div style={{ marginBottom: 24 }}>
          <h4>备注</h4>
          <textarea
            style={{ width: '100%', minHeight: 80, padding: 12, borderRadius: 8, border: '1px solid #ddd' }}
            placeholder="请输入质检备注或异常描述..."
            value={remark}
            onChange={(e) => setRemark(e.target.value)}
          />
        </div>

        {/* Submit */}
        <Button 
          block 
          color="primary" 
          size="large"
          onClick={handleSubmit}
          disabled={items.some(item => !item.result)}
        >
          提交质检结果
        </Button>

        {isScanning && (
          <div style={{ 
            position: 'fixed', 
            top: 0, left: 0, right: 0, bottom: 0, 
            background: 'rgba(0,0,0,0.8)', 
            display: 'flex', 
            alignItems: 'center', 
            justifyContent: 'center',
            zIndex: 1000
          }}>
            <div style={{ color: 'white', textAlign: 'center' }}>
              <div style={{ fontSize: 48, animation: 'scan 1.5s infinite' }}>📱</div>
              <div style={{ marginTop: 16 }}>正在扫码...</div>
            </div>
          </div>
        )}
      </div>

      <style>{`
        @keyframes scan {
          0% { transform: scale(1); }
          50% { transform: scale(1.15); }
          100% { transform: scale(1); }
        }
      `}</style>
    </div>
  );
};

export default InspectionJudge;
