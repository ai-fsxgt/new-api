import React, { useContext, useEffect, useState } from 'react';
import { initVChartSemiTheme } from '@visactor/vchart-semi-theme';
import {
  Button,
  Card,
  Col,
  DatePicker,
  Descriptions,
  Input,
  Layout,
  RadioGroup,
  Row,
  Select,
  Spin,
  Switch,
  Tabs,
  Typography,
} from '@douyinfe/semi-ui';
import { API, isAdmin, showError } from '../../helpers';
import { renderQuota } from '../../helpers/render';
import { StyleContext } from '../../context/Style/index.js';
import {
  MODEL_PRICE_MODE_STORAGE_KEY,
  MODEL_PRICE_STORAGE_KEY,
  calcManualCost,
  formatMs,
  formatRate,
  formatSeconds,
  formatTokens,
  formatUsd,
  requestsOf,
} from './format';
import TrendCharts from './TrendCharts';
import StatTable from './StatTable';
import ErrorAnalysis from './ErrorAnalysis';
import Rankings from './Rankings';
import ModelPriceModal from './ModelPriceModal';

const RANGE_PRESETS = [
  { label: '近 1 小时', value: '1h', seconds: 3600 },
  { label: '近 6 小时', value: '6h', seconds: 6 * 3600 },
  { label: '近 24 小时', value: '24h', seconds: 86400 },
  { label: '近 7 天', value: '7d', seconds: 7 * 86400 },
  { label: '近 30 天', value: '30d', seconds: 30 * 86400 },
  { label: '自定义', value: 'custom' },
];

const loadModelPrices = () => {
  try {
    return JSON.parse(localStorage.getItem(MODEL_PRICE_STORAGE_KEY)) || {};
  } catch (e) {
    return {};
  }
};

const FilterItem = ({ label, children }) => (
  <div style={{ display: 'flex', flexDirection: 'column', marginRight: 16, marginBottom: 12 }}>
    <Typography.Text style={{ marginBottom: 6 }}>{label}</Typography.Text>
    {children}
  </div>
);

const SummaryCard = ({ title, items, span }) => (
  <Col span={span} style={{ marginBottom: 16 }}>
    <Card title={title} style={{ height: '100%' }}>
      <Descriptions row size='small' data={items} />
    </Card>
  </Col>
);

const Detail = () => {
  const [styleState] = useContext(StyleContext);
  const isMobile = styleState.isMobile;
  const isAdminUser = isAdmin();
  const [preset, setPreset] = useState('24h');
  const [customRange, setCustomRange] = useState([new Date(Date.now() - 86400 * 1000), new Date()]);
  const [filters, setFilters] = useState({ group: '', model_names: [], token_name: '', username: '', channel: '' });
  const [groupOptions, setGroupOptions] = useState([]);
  const [modelOptions, setModelOptions] = useState([]);
  const [loading, setLoading] = useState(false);
  const [data, setData] = useState(null);
  const [modelPrices, setModelPrices] = useState(loadModelPrices);
  const [manualPriceEnabled, setManualPriceEnabled] = useState(
    () => localStorage.getItem(MODEL_PRICE_MODE_STORAGE_KEY) === 'true',
  );
  const [priceModalVisible, setPriceModalVisible] = useState(false);

  const updateFilter = (name, value) => {
    setFilters((prev) => ({ ...prev, [name]: value }));
  };

  const getRange = () => {
    if (preset === 'custom') {
      return [Math.floor(customRange[0].getTime() / 1000), Math.floor(customRange[1].getTime() / 1000)];
    }
    const now = Math.floor(Date.now() / 1000);
    return [now - RANGE_PRESETS.find((item) => item.value === preset).seconds, now];
  };

  const loadData = async () => {
    const [start, end] = getRange();
    const params = new URLSearchParams({
      start_timestamp: start,
      end_timestamp: end,
      group: filters.group,
      token_name: filters.token_name,
      model_names: filters.model_names.join(','),
      tz_offset: -new Date().getTimezoneOffset() * 60,
    });
    if (isAdminUser) {
      params.set('username', filters.username);
      params.set('channel', filters.channel);
    }
    setLoading(true);
    try {
      const res = await API.get(`${isAdminUser ? '/api/data/' : '/api/data/self'}?${params.toString()}`);
      const { success, message, data } = res.data;
      if (success) {
        setData(data);
      } else {
        showError(message);
      }
    } finally {
      setLoading(false);
    }
  };

  const loadOptions = async () => {
    const groupRes = await API.get(isAdminUser ? '/api/group/' : '/api/user/self/groups');
    const groups = isAdminUser ? groupRes.data?.data || [] : Object.keys(groupRes.data?.data || {});
    setGroupOptions(groups.map((g) => ({ label: g, value: g })));
    const modelRes = await API.get('/api/user/models');
    const models = (modelRes.data?.data || []).filter(Boolean).sort();
    setModelOptions(models.map((m) => ({ label: m, value: m })));
  };

  useEffect(() => {
    initVChartSemiTheme({ isWatchingThemeSwitch: true });
    loadOptions().then();
    loadData().then();
  }, []);

  const saveModelPrices = (prices) => {
    setModelPrices(prices);
    localStorage.setItem(MODEL_PRICE_STORAGE_KEY, JSON.stringify(prices));
    setPriceModalVisible(false);
  };

  const toggleManualPrice = (enabled) => {
    setManualPriceEnabled(enabled);
    localStorage.setItem(MODEL_PRICE_MODE_STORAGE_KEY, enabled ? 'true' : 'false');
  };

  const renderSummary = () => {
    const { summary, models } = data;
    const span = isMobile ? 24 : 12;
    const requests = requestsOf(summary);
    const cost = manualPriceEnabled
      ? formatUsd(models.reduce((total, row) => total + calcManualCost(row, modelPrices[row.name]), 0))
      : renderQuota(summary.quota, 4);
    return (
      <Row gutter={16}>
        <SummaryCard
          span={span}
          title='可用性'
          items={[
            { key: '请求数', value: requests },
            { key: '成功率', value: requests > 0 ? formatRate(summary.success_rate) : '-' },
            { key: '失败', value: summary.failed },
            { key: '本地错误', value: summary.local_errors },
          ]}
        />
        <SummaryCard
          span={span}
          title='流量'
          items={[
            { key: '峰值 RPM', value: summary.peak_rpm },
            { key: '平均 RPM', value: summary.avg_rpm },
            { key: '峰值 TPM', value: formatTokens(summary.peak_tpm) },
            { key: '平均 TPM', value: formatTokens(summary.avg_tpm) },
          ]}
        />
        <SummaryCard
          span={span}
          title='成本'
          items={[
            { key: manualPriceEnabled ? '手动价格费用' : '消耗额度', value: cost },
            { key: '输入 / 输出', value: `${formatTokens(summary.prompt_tokens)} / ${formatTokens(summary.completion_tokens)}` },
            { key: '缓存读 / 写', value: `${formatTokens(summary.cache_tokens)} / ${formatTokens(summary.cache_creation_tokens)}` },
            { key: '缓存命中率', value: formatRate(summary.cache_hit_rate) },
          ]}
        />
        <SummaryCard
          span={span}
          title='性能'
          items={[
            {
              key: '耗时 P50 / P95 / P99',
              value: [summary.use_time_p50, summary.use_time_p95, summary.use_time_p99].map(formatSeconds).join(' / '),
            },
            {
              key: '首字 P50 / P95 / P99',
              value: [summary.frt_p50, summary.frt_p95, summary.frt_p99].map(formatMs).join(' / '),
            },
            { key: '输出速度中位数', value: `${summary.speed_p50} tok/s` },
            { key: '慢请求（首字 > 10s）', value: formatRate(summary.slow_rate) },
          ]}
        />
      </Row>
    );
  };

  return (
    <Layout>
      <Layout.Header>
        <h3>数据看板</h3>
      </Layout.Header>
      <Layout.Content>
        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'flex-end', marginTop: 10 }}>
          <FilterItem label='时间范围'>
            <RadioGroup
              type='button'
              value={preset}
              options={RANGE_PRESETS.map(({ label, value }) => ({ label, value }))}
              onChange={(e) => setPreset(e.target.value)}
            />
          </FilterItem>
          {preset === 'custom' && (
            <FilterItem label='自定义时间（最长 31 天）'>
              <DatePicker
                type='dateTimeRange'
                value={customRange}
                style={{ width: 360 }}
                onChange={(value) => value && setCustomRange(value)}
              />
            </FilterItem>
          )}
          <FilterItem label='分组'>
            <Select
              style={{ width: 160 }}
              value={filters.group}
              optionList={[{ label: '全部分组', value: '' }, ...groupOptions]}
              onChange={(value) => updateFilter('group', value)}
            />
          </FilterItem>
          <FilterItem label='模型'>
            <Select
              placeholder='全部模型'
              style={{ width: 260 }}
              multiple
              filter
              maxTagCount={2}
              value={filters.model_names}
              optionList={modelOptions}
              onChange={(value) => updateFilter('model_names', value || [])}
            />
          </FilterItem>
          <FilterItem label='令牌名称'>
            <Input
              style={{ width: 160 }}
              value={filters.token_name}
              placeholder='全部令牌'
              onChange={(value) => updateFilter('token_name', value)}
            />
          </FilterItem>
          {isAdminUser && (
            <>
              <FilterItem label='用户名称'>
                <Input
                  style={{ width: 160 }}
                  value={filters.username}
                  placeholder='全部用户'
                  onChange={(value) => updateFilter('username', value)}
                />
              </FilterItem>
              <FilterItem label='渠道 ID'>
                <Input
                  style={{ width: 120 }}
                  value={filters.channel}
                  placeholder='全部渠道'
                  onChange={(value) => updateFilter('channel', value)}
                />
              </FilterItem>
            </>
          )}
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 12 }}>
            <Button type='primary' loading={loading} onClick={loadData}>
              查询
            </Button>
            <Button style={{ marginLeft: 8 }} onClick={() => setPriceModalVisible(true)}>
              模型价格设置
            </Button>
            <Typography.Text style={{ margin: '0 8px 0 12px' }}>使用手动模型价格</Typography.Text>
            <Switch checked={manualPriceEnabled} onChange={toggleManualPrice} />
          </div>
        </div>
        <Spin spinning={loading}>
          {data && (
            <>
              {renderSummary()}
              <Card>
                <Tabs type='line' defaultActiveKey='trend'>
                  <Tabs.TabPane tab='趋势' itemKey='trend'>
                    <TrendCharts data={data} isMobile={isMobile} />
                  </Tabs.TabPane>
                  <Tabs.TabPane tab='模型' itemKey='models'>
                    <StatTable
                      rows={data.models}
                      nameTitle='模型'
                      failedTitle='失败'
                      modelPrices={manualPriceEnabled ? modelPrices : null}
                    />
                  </Tabs.TabPane>
                  {isAdminUser && (
                    <Tabs.TabPane tab='渠道' itemKey='channels'>
                      <Typography.Text type='tertiary'>
                        成功率按渠道调用次数计算：重试前失败的调用也计入原渠道的失败次数。
                      </Typography.Text>
                      <StatTable
                        rows={data.channels.map((row) => ({ ...row, name: `#${row.channel_id} ${row.name}` }))}
                        nameTitle='渠道'
                        failedTitle='调用失败'
                        modelPrices={null}
                      />
                    </Tabs.TabPane>
                  )}
                  <Tabs.TabPane tab='错误分析' itemKey='errors'>
                    <ErrorAnalysis errors={data.errors} isAdmin={isAdminUser} isMobile={isMobile} />
                  </Tabs.TabPane>
                  <Tabs.TabPane tab='排行' itemKey='rankings'>
                    <Rankings data={data} isAdmin={isAdminUser} isMobile={isMobile} />
                  </Tabs.TabPane>
                </Tabs>
              </Card>
            </>
          )}
        </Spin>
        <ModelPriceModal
          visible={priceModalVisible}
          models={(data?.models || []).map((row) => row.name)}
          prices={modelPrices}
          isMobile={isMobile}
          onSave={saveModelPrices}
          onCancel={() => setPriceModalVisible(false)}
        />
      </Layout.Content>
    </Layout>
  );
};

export default Detail;
