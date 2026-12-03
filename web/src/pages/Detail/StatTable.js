import React from 'react';
import { Table, Tag } from '@douyinfe/semi-ui';
import { renderQuota } from '../../helpers/render';
import {
  calcManualCost,
  formatMs,
  formatRate,
  formatSeconds,
  formatTokens,
  formatUsd,
  requestsOf,
  successRateColor,
} from './format';

const numberSorter = (getter) => (a, b) => getter(a) - getter(b);

const StatTable = ({ rows, nameTitle, failedTitle, modelPrices }) => {
  const columns = [
    { title: nameTitle, dataIndex: 'name', fixed: 'left', width: 220 },
    {
      title: '请求数',
      render: (_, row) => requestsOf(row),
      sorter: numberSorter(requestsOf),
    },
    {
      title: '成功率',
      dataIndex: 'success_rate',
      render: (rate, row) => (
        <Tag color={successRateColor(rate, requestsOf(row))}>{formatRate(rate)}</Tag>
      ),
      sorter: numberSorter((row) => row.success_rate),
    },
    {
      title: failedTitle,
      dataIndex: 'failed',
      sorter: numberSorter((row) => row.failed),
    },
    {
      title: '消耗额度',
      dataIndex: 'quota',
      render: (quota) => renderQuota(quota, 4),
      sorter: numberSorter((row) => row.quota),
    },
    ...(modelPrices
      ? [
          {
            title: '手动价格费用',
            render: (_, row) => formatUsd(calcManualCost(row, modelPrices[row.name])),
            sorter: numberSorter((row) => calcManualCost(row, modelPrices[row.name])),
          },
        ]
      : []),
    {
      title: '输入',
      dataIndex: 'prompt_tokens',
      render: formatTokens,
      sorter: numberSorter((row) => row.prompt_tokens),
    },
    {
      title: '输出',
      dataIndex: 'completion_tokens',
      render: formatTokens,
      sorter: numberSorter((row) => row.completion_tokens),
    },
    {
      title: '缓存读 / 写',
      render: (_, row) =>
        `${formatTokens(row.cache_tokens)} / ${formatTokens(row.cache_creation_tokens)}`,
    },
    {
      title: '缓存命中率',
      dataIndex: 'cache_hit_rate',
      render: formatRate,
      sorter: numberSorter((row) => row.cache_hit_rate),
    },
    {
      title: 'P95 耗时',
      dataIndex: 'use_time_p95',
      render: formatSeconds,
      sorter: numberSorter((row) => row.use_time_p95),
    },
    {
      title: 'P95 首字',
      dataIndex: 'frt_p95',
      render: formatMs,
      sorter: numberSorter((row) => row.frt_p95),
    },
    {
      title: '输出速度中位数',
      dataIndex: 'speed_p50',
      render: (speed) => `${speed} tok/s`,
      sorter: numberSorter((row) => row.speed_p50),
    },
    {
      title: '慢请求',
      dataIndex: 'slow_rate',
      render: formatRate,
      sorter: numberSorter((row) => row.slow_rate),
    },
  ];

  return (
    <Table
      columns={columns}
      dataSource={rows}
      rowKey={(row) => row.channel_id || row.name}
      pagination={false}
      scroll={{ x: 1500 }}
      size='small'
    />
  );
};

export default StatTable;
