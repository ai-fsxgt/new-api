import React from 'react';
import { Col, Empty, Row, Table, Tag, Typography } from '@douyinfe/semi-ui';
import { VChart } from '@visactor/react-vchart';
import { timestamp2string } from '../../helpers';

const buildPieSpec = (title, items) => ({
  type: 'pie',
  title: { visible: true, text: title },
  data: [{ id: 'errors', values: items }],
  valueField: 'count',
  categoryField: 'name',
  outerRadius: 0.8,
  innerRadius: 0.5,
  legends: { visible: true, orient: 'right' },
  label: { visible: true },
});

const messageColumns = [
  { title: '状态码', dataIndex: 'status_code', width: 90 },
  { title: '错误类型', dataIndex: 'error_type', width: 180 },
  {
    title: '来源',
    dataIndex: 'local',
    width: 90,
    render: (local) => (local ? <Tag color='grey'>本地</Tag> : <Tag color='red'>上游</Tag>),
  },
  { title: '次数', dataIndex: 'count', width: 80 },
  { title: '最近发生', dataIndex: 'last_at', width: 180, render: timestamp2string },
  {
    title: '错误信息',
    dataIndex: 'message',
    render: (message) => (
      <Typography.Paragraph ellipsis={{ rows: 2, showTooltip: { type: 'popover', opts: { style: { width: 480 } } } }}>
        {message}
      </Typography.Paragraph>
    ),
  },
];

const channelColumns = [
  { title: '渠道', dataIndex: 'name' },
  { title: '失败次数', dataIndex: 'count' },
];

const ErrorAnalysis = ({ errors, isAdmin, isMobile }) => {
  if (errors.by_status.length === 0) {
    return <Empty description='所选时间范围内没有错误' style={{ padding: 40 }} />;
  }
  const span = isMobile ? 24 : 12;
  return (
    <>
      <Typography.Text type='tertiary'>
        {isAdmin
          ? '统计每一次渠道调用失败，包括重试后成功的请求中失败的那几次调用；来源为「本地」的是参数错误、余额不足等请求自身的问题，不计入成功率。'
          : '统计返回给你的失败请求；来源为「本地」的是参数错误、余额不足等请求自身的问题，不计入成功率。'}
      </Typography.Text>
      <Row gutter={16} style={{ marginTop: 12 }}>
        <Col span={span}>
          <div style={{ height: 300 }}>
            <VChart spec={buildPieSpec('按状态码', errors.by_status)} option={{ mode: 'desktop-browser' }} />
          </div>
        </Col>
        <Col span={span}>
          <div style={{ height: 300 }}>
            <VChart spec={buildPieSpec('按错误类型', errors.by_type)} option={{ mode: 'desktop-browser' }} />
          </div>
        </Col>
      </Row>
      {isAdmin && (
        <>
          <Typography.Title heading={6} style={{ margin: '16px 0 8px' }}>
            各渠道失败次数
          </Typography.Title>
          <Table
            columns={channelColumns}
            dataSource={errors.by_channel.map((item, index) => ({ ...item, key: index }))}
            rowKey='key'
            pagination={false}
            size='small'
          />
        </>
      )}
      <Typography.Title heading={6} style={{ margin: '16px 0 8px' }}>
        出现最多的错误
      </Typography.Title>
      <Table
        columns={messageColumns}
        dataSource={errors.top_messages}
        rowKey={(row) => `${row.status_code}-${row.error_type}-${row.local}-${row.message}`}
        pagination={false}
        size='small'
      />
    </>
  );
};

export default ErrorAnalysis;
