import { timestamp2string } from '../../helpers';
import { renderNumber } from '../../helpers/render';

export const MODEL_PRICE_STORAGE_KEY = 'detail_model_price_config_v1';
export const MODEL_PRICE_MODE_STORAGE_KEY = 'detail_model_price_mode_v1';

export const formatBucketTime = (timestamp, bucketSeconds) => {
  const text = timestamp2string(timestamp);
  return bucketSeconds >= 86400 ? text.slice(5, 10) : text.slice(5, 16);
};

export const formatSeconds = (seconds) => `${Number(seconds || 0).toFixed(1)} s`;

export const formatMs = (ms) => formatSeconds(Number(ms || 0) / 1000);

export const formatRate = (rate) => `${Number(rate || 0).toFixed(2)}%`;

export const formatTokens = (value) => renderNumber(Number(value || 0));

export const formatUsd = (value) => `$${Number(value || 0).toFixed(4)}`;

export const requestsOf = (stat) => (stat.success || 0) + (stat.failed || 0);

// 手动价格单位为 USD / 1M tokens，缓存 tokens 不计费
export const calcManualCost = (stat, price) => {
  if (!price) {
    return 0;
  }
  return (
    (stat.prompt_tokens / 1000000) * Number(price.input_price || 0) +
    (stat.completion_tokens / 1000000) * Number(price.output_price || 0)
  );
};

export const successRateColor = (rate, requests) => {
  if (requests === 0) {
    return 'grey';
  }
  if (rate >= 99) {
    return 'green';
  }
  if (rate >= 95) {
    return 'orange';
  }
  return 'red';
};
