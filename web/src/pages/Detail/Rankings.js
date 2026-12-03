import React from 'react';
import { Card, Col, Row, Table } from '@douyinfe/semi-ui';
import { renderQuota } from '../../helpers/render';
import { formatTokens, requestsOf } from './format';

const columns = [
  { title: '#', width: 50, render: (_, __, index) => index + 1 },
  { title: '名称', dataIndex: 'name' },
  { title: '请求数', dataIndex: 'requests' },
  { title: '消耗额度', dataIndex: 'quota', render: (quota) => renderQuota(quota, 4) },
  { title: 'Tokens', dataIndex: 'tokens', render: formatTokens },
];

const TOP_N = 10;

// 模型和渠道排行由统计表数据生成，字段与用户、令牌排行保持一致
const toRanks = (rows, sortBy) =>
  rows
    .map((row) => ({
      name: row.name,
      requests: requestsOf(row),
      quota: row.quota,
      tokens: row.prompt_tokens + row.completion_tokens + row.cache_tokens + row.cache_creation_tokens,
    }))
    .sort((a, b) => b[sortBy] - a[sortBy])
    .slice(0, TOP_N);

const RankCard = ({ title, items, span }) => (
  <Col span={span} style={{ marginBottom: 16 }}>
    <Card title={title} bodyStyle={{ padding: 0 }}>
      <Table
        columns={columns}
        dataSource={items.map((item, index) => ({ ...item, key: index }))}
        rowKey='key'
        pagination={false}
        size='small'
      />
    </Card>
  </Col>
);

const Rankings = ({ data, isAdmin, isMobile }) => {
  const span = isMobile ? 24 : 12;
  const { rankings, models, channels } = data;
  return (
    <Row gutter={16}>
      {isAdmin && <RankCard span={span} title='用户 · 按额度' items={rankings.users_by_quota} />}
      {isAdmin && <RankCard span={span} title='用户 · 按请求数' items={rankings.users_by_requests} />}
      <RankCard span={span} title='令牌 · 按额度' items={rankings.tokens_by_quota} />
      <RankCard span={span} title='令牌 · 按请求数' items={rankings.tokens_by_requests} />
      <RankCard span={span} title='模型 · 按额度' items={toRanks(models, 'quota')} />
      <RankCard span={span} title='模型 · 按请求数' items={toRanks(models, 'requests')} />
      {isAdmin && <RankCard span={span} title='渠道 · 按额度' items={toRanks(channels, 'quota')} />}
      {isAdmin && <RankCard span={span} title='渠道 · 按请求数' items={toRanks(channels, 'requests')} />}
    </Row>
  );
};

export default Rankings;
