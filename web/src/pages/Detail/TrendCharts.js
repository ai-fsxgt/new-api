import React, { useMemo } from 'react';
import { Col, Row } from '@douyinfe/semi-ui';
import { VChart } from '@visactor/react-vchart';
import { getQuotaWithUnit, modelToColor, renderQuotaNumberWithDigit } from '../../helpers/render';
import { formatBucketTime, formatRate, formatTokens } from './format';

const CHART_HEIGHT = 320;

const buildRequestSpec = (trends, bucketSeconds) => {
  const requestValues = [];
  const rateValues = [];
  trends.forEach((item) => {
    const time = formatBucketTime(item.created_at, bucketSeconds);
    requestValues.push({ time, type: '成功', value: item.success });
    requestValues.push({ time, type: '失败', value: item.failed });
    rateValues.push({ time, type: '成功率', value: item.success_rate });
  });
  return {
    type: 'common',
    title: { visible: true, text: '请求量与成功率' },
    data: [
      { id: 'requests', values: requestValues },
      { id: 'rate', values: rateValues },
    ],
    series: [
      { type: 'bar', dataIndex: 0, xField: 'time', yField: 'value', seriesField: 'type', stack: true },
      { type: 'line', dataIndex: 1, xField: 'time', yField: 'value', seriesField: 'type', point: { visible: false } },
    ],
    axes: [
      { orient: 'left', seriesIndex: [0] },
      { orient: 'right', seriesIndex: [1], min: 0, max: 100, label: { formatMethod: (v) => `${v}%` } },
      { orient: 'bottom', type: 'band' },
    ],
    color: ['#3ba272', '#ee6666', '#5470c6'],
    legends: { visible: true },
    tooltip: {
      dimension: {
        content: [
          {
            key: (datum) => datum.type,
            value: (datum) => (datum.type === '成功率' ? formatRate(datum.value) : datum.value),
          },
        ],
      },
    },
  };
};

const buildQuotaSpec = (modelQuotaTrends, trends, bucketSeconds) => {
  const models = [...new Set(modelQuotaTrends.map((item) => item.model_name))];
  const quotaMap = new Map(
    modelQuotaTrends.map((item) => [`${item.created_at}-${item.model_name}`, item.quota]),
  );
  const values = [];
  trends.forEach((trend) => {
    const time = formatBucketTime(trend.created_at, bucketSeconds);
    models.forEach((model) => {
      const quota = quotaMap.get(`${trend.created_at}-${model}`) || 0;
      values.push({ time, model, value: parseFloat(getQuotaWithUnit(quota)) });
    });
  });
  return {
    type: 'bar',
    title: { visible: true, text: '消耗额度（按模型）' },
    data: [{ id: 'quota', values }],
    xField: 'time',
    yField: 'value',
    seriesField: 'model',
    stack: true,
    color: { specified: Object.fromEntries(models.map((model) => [model, modelToColor(model)])) },
    legends: { visible: true, selectMode: 'single' },
    tooltip: {
      mark: {
        content: [{ key: (datum) => datum.model, value: (datum) => renderQuotaNumberWithDigit(datum.value, 4) }],
      },
      dimension: {
        content: [{ key: (datum) => datum.model, value: (datum) => datum.value }],
        updateContent: (array) => {
          const rows = array.filter((item) => item.value > 0).sort((a, b) => b.value - a.value);
          const sum = rows.reduce((total, item) => total + item.value, 0);
          return [
            { key: '总计', value: renderQuotaNumberWithDigit(sum, 4) },
            ...rows.map((item) => ({ ...item, value: renderQuotaNumberWithDigit(item.value, 4) })),
          ];
        },
      },
    },
  };
};

const buildTokenSpec = (trends, bucketSeconds) => {
  const values = [];
  trends.forEach((item) => {
    const time = formatBucketTime(item.created_at, bucketSeconds);
    values.push({ time, type: '输入', value: item.prompt_tokens });
    values.push({ time, type: '输出', value: item.completion_tokens });
    values.push({ time, type: '缓存读取', value: item.cache_tokens });
    values.push({ time, type: '缓存创建', value: item.cache_creation_tokens });
  });
  return {
    type: 'bar',
    title: { visible: true, text: 'Tokens' },
    data: [{ id: 'tokens', values }],
    xField: 'time',
    yField: 'value',
    seriesField: 'type',
    stack: true,
    legends: { visible: true },
    axes: [{ orient: 'left', label: { formatMethod: (v) => formatTokens(v) } }, { orient: 'bottom', type: 'band' }],
    tooltip: {
      dimension: { content: [{ key: (datum) => datum.type, value: (datum) => formatTokens(datum.value) }] },
    },
  };
};

const buildLatencySpec = (trends, bucketSeconds) => {
  const values = [];
  trends.forEach((item) => {
    const time = formatBucketTime(item.created_at, bucketSeconds);
    values.push({ time, type: 'P95 耗时', value: item.use_time_p95 });
    values.push({ time, type: 'P95 首字', value: Number((item.frt_p95 / 1000).toFixed(1)) });
  });
  return {
    type: 'line',
    title: { visible: true, text: '延迟（秒）' },
    data: [{ id: 'latency', values }],
    xField: 'time',
    yField: 'value',
    seriesField: 'type',
    point: { visible: false },
    legends: { visible: true },
    tooltip: {
      dimension: { content: [{ key: (datum) => datum.type, value: (datum) => `${datum.value} s` }] },
    },
  };
};

const ChartBox = ({ spec, span }) => (
  <Col span={span} style={{ marginBottom: 16 }}>
    <div style={{ height: CHART_HEIGHT }}>
      <VChart spec={spec} option={{ mode: 'desktop-browser' }} />
    </div>
  </Col>
);

const TrendCharts = ({ data, isMobile }) => {
  const span = isMobile ? 24 : 12;
  // 配置中含格式化函数，每次新建都会被图表视为变更而重绘，因此只在数据变化时重建
  const specs = useMemo(() => {
    const { trends, model_quota_trends: modelQuotaTrends, bucket_seconds: bucketSeconds } = data;
    return [
      buildRequestSpec(trends, bucketSeconds),
      buildQuotaSpec(modelQuotaTrends, trends, bucketSeconds),
      buildTokenSpec(trends, bucketSeconds),
      buildLatencySpec(trends, bucketSeconds),
    ];
  }, [data]);
  return (
    <Row gutter={16}>
      {specs.map((spec, index) => (
        <ChartBox key={index} span={span} spec={spec} />
      ))}
    </Row>
  );
};

export default TrendCharts;
