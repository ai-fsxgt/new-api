import React, { useEffect, useState } from 'react';
import { Input, Modal, Typography } from '@douyinfe/semi-ui';
import { showError } from '../../helpers';

const ModelPriceModal = ({ visible, models, prices, isMobile, onSave, onCancel }) => {
  const [editing, setEditing] = useState({});

  useEffect(() => {
    if (!visible) {
      return;
    }
    const next = {};
    models.forEach((modelName) => {
      next[modelName] = {
        input_price: prices[modelName]?.input_price ?? '',
        output_price: prices[modelName]?.output_price ?? '',
      };
    });
    setEditing(next);
  }, [visible]);

  const update = (modelName, field, value) => {
    setEditing((prev) => ({ ...prev, [modelName]: { ...prev[modelName], [field]: value } }));
  };

  const save = () => {
    const nextPrices = { ...prices };
    for (const modelName of Object.keys(editing)) {
      const { input_price: rawInput, output_price: rawOutput } = editing[modelName];
      if (rawInput === '' && rawOutput === '') {
        delete nextPrices[modelName];
        continue;
      }
      const inputPrice = Number(rawInput);
      const outputPrice = Number(rawOutput);
      if (!Number.isFinite(inputPrice) || inputPrice < 0 || !Number.isFinite(outputPrice) || outputPrice < 0) {
        showError(`${modelName} 的价格必须是大于等于 0 的数字`);
        return;
      }
      nextPrices[modelName] = { input_price: inputPrice, output_price: outputPrice };
    }
    onSave(nextPrices);
  };

  const modelNames = Object.keys(editing).sort();
  return (
    <Modal
      title='模型价格设置'
      visible={visible}
      onOk={save}
      onCancel={onCancel}
      okText='保存并应用'
      cancelText='取消'
      width={isMobile ? '96%' : 900}
    >
      <Typography.Text type='secondary'>单位：USD / 1M tokens。未配置的模型按 0 计算，缓存 tokens 不计费。</Typography.Text>
      <div style={{ marginTop: 12, maxHeight: 460, overflowY: 'auto' }}>
        {modelNames.length === 0 ? (
          <Typography.Text>当前查询结果中没有模型，请先查询到数据后再设置。</Typography.Text>
        ) : (
          modelNames.map((modelName) => (
            <div key={modelName} style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 10 }}>
              <Typography.Text
                ellipsis={{ showTooltip: true }}
                style={{ width: isMobile ? 120 : 220, flexShrink: 0 }}
              >
                {modelName}
              </Typography.Text>
              <Input
                type='number'
                min={0}
                step='0.0001'
                value={editing[modelName].input_price}
                placeholder='输入价格'
                suffix='输入'
                onChange={(value) => update(modelName, 'input_price', value)}
              />
              <Input
                type='number'
                min={0}
                step='0.0001'
                value={editing[modelName].output_price}
                placeholder='输出价格'
                suffix='输出'
                onChange={(value) => update(modelName, 'output_price', value)}
              />
            </div>
          ))
        )}
      </div>
    </Modal>
  );
};

export default ModelPriceModal;
