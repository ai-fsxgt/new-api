package model

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"time"
)

const (
	dashboardSlowFrtMs   = 10000
	dashboardTopN        = 10
	dashboardTopErrorNum = 20
)

type DashboardFilter struct {
	StartTimestamp int64
	EndTimestamp   int64
	UserId         int
	Username       string
	TokenName      string
	Group          string
	ChannelId      int
	ModelNames     []string
	IsAdmin        bool
	// TzOffset 为看板使用者所在时区相对 UTC 的偏移秒数，按天统计时以该时区零点为界
	TzOffset int64
}

// DashboardStat 中 Failed 对模型和总体表示最终失败的请求数，对渠道表示该渠道调用失败的次数
type DashboardStat struct {
	Success             int     `json:"success"`
	Failed              int     `json:"failed"`
	SuccessRate         float64 `json:"success_rate"`
	Quota               int64   `json:"quota"`
	PromptTokens        int64   `json:"prompt_tokens"`
	CompletionTokens    int64   `json:"completion_tokens"`
	CacheTokens         int64   `json:"cache_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	CacheHitRate        float64 `json:"cache_hit_rate"`
	UseTimeP50          float64 `json:"use_time_p50"`
	UseTimeP95          float64 `json:"use_time_p95"`
	UseTimeP99          float64 `json:"use_time_p99"`
	FrtP50              float64 `json:"frt_p50"`
	FrtP95              float64 `json:"frt_p95"`
	FrtP99              float64 `json:"frt_p99"`
	SpeedP50            float64 `json:"speed_p50"`
	SlowRate            float64 `json:"slow_rate"`
}

type DashboardSummary struct {
	DashboardStat
	LocalErrors int     `json:"local_errors"`
	PeakRPM     int     `json:"peak_rpm"`
	AvgRPM      float64 `json:"avg_rpm"`
	PeakTPM     int64   `json:"peak_tpm"`
	AvgTPM      float64 `json:"avg_tpm"`
}

type DashboardTrend struct {
	CreatedAt int64 `json:"created_at"`
	DashboardStat
}

type DashboardModelQuota struct {
	CreatedAt int64  `json:"created_at"`
	ModelName string `json:"model_name"`
	Quota     int64  `json:"quota"`
}

type DashboardRow struct {
	Name      string `json:"name"`
	ChannelId int    `json:"channel_id,omitempty"`
	DashboardStat
}

type DashboardCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DashboardErrorMessage struct {
	StatusCode int    `json:"status_code"`
	ErrorType  string `json:"error_type"`
	Message    string `json:"message"`
	Local      bool   `json:"local"`
	Count      int    `json:"count"`
	LastAt     int64  `json:"last_at"`
}

type DashboardErrors struct {
	ByStatus    []DashboardCount        `json:"by_status"`
	ByType      []DashboardCount        `json:"by_type"`
	ByChannel   []DashboardCount        `json:"by_channel"`
	TopMessages []DashboardErrorMessage `json:"top_messages"`
}

type DashboardRank struct {
	Name     string `json:"name"`
	Requests int    `json:"requests"`
	Quota    int64  `json:"quota"`
	Tokens   int64  `json:"tokens"`
}

type DashboardRankings struct {
	UsersByQuota     []DashboardRank `json:"users_by_quota"`
	UsersByRequests  []DashboardRank `json:"users_by_requests"`
	TokensByQuota    []DashboardRank `json:"tokens_by_quota"`
	TokensByRequests []DashboardRank `json:"tokens_by_requests"`
}

type DashboardData struct {
	BucketSeconds    int64                 `json:"bucket_seconds"`
	Summary          DashboardSummary      `json:"summary"`
	Trends           []DashboardTrend      `json:"trends"`
	ModelQuotaTrends []DashboardModelQuota `json:"model_quota_trends"`
	Models           []DashboardRow        `json:"models"`
	Channels         []DashboardRow        `json:"channels"`
	Errors           DashboardErrors       `json:"errors"`
	Rankings         DashboardRankings     `json:"rankings"`
}

type dashboardLogRow struct {
	Type             int
	CreatedAt        int64
	UserId           int
	Username         string
	TokenId          int
	TokenName        string
	ModelName        string
	ChannelId        int
	Quota            int
	PromptTokens     int
	CompletionTokens int
	UseTime          int
	IsStream         bool
	Content          string
	Other            string
}

type dashboardLogOther struct {
	Frt                 float64 `json:"frt"`
	CacheTokens         int     `json:"cache_tokens"`
	CacheCreationTokens int     `json:"cache_creation_tokens"`
	StatusCode          int     `json:"status_code"`
	ErrorType           string  `json:"error_type"`
	Final               bool    `json:"final"`
	Local               bool    `json:"local"`
	AdminInfo           struct {
		ErrorMessage string `json:"error_message"`
	} `json:"admin_info"`
}

type dashboardAcc struct {
	success             int
	failed              int
	quota               int64
	promptTokens        int64
	completionTokens    int64
	cacheTokens         int64
	cacheCreationTokens int64
	useTimes            []float64
	frts                []float64
	speeds              []float64
	slow                int
}

func (a *dashboardAcc) addSuccess(row *dashboardLogRow, other *dashboardLogOther) {
	a.success++
	a.quota += int64(row.Quota)
	a.promptTokens += int64(row.PromptTokens)
	a.completionTokens += int64(row.CompletionTokens)
	a.cacheTokens += int64(other.CacheTokens)
	a.cacheCreationTokens += int64(other.CacheCreationTokens)
	a.useTimes = append(a.useTimes, float64(row.UseTime))
	if !row.IsStream || other.Frt <= 0 {
		return
	}
	a.frts = append(a.frts, other.Frt)
	if other.Frt > dashboardSlowFrtMs {
		a.slow++
	}
	outputSeconds := float64(row.UseTime) - other.Frt/1000
	if row.CompletionTokens > 0 && outputSeconds > 0 {
		a.speeds = append(a.speeds, float64(row.CompletionTokens)/outputSeconds)
	}
}

func (a *dashboardAcc) stat() DashboardStat {
	sort.Float64s(a.useTimes)
	sort.Float64s(a.frts)
	sort.Float64s(a.speeds)
	s := DashboardStat{
		Success:             a.success,
		Failed:              a.failed,
		Quota:               a.quota,
		PromptTokens:        a.promptTokens,
		CompletionTokens:    a.completionTokens,
		CacheTokens:         a.cacheTokens,
		CacheCreationTokens: a.cacheCreationTokens,
		UseTimeP50:          percentile(a.useTimes, 50),
		UseTimeP95:          percentile(a.useTimes, 95),
		UseTimeP99:          percentile(a.useTimes, 99),
		FrtP50:              roundOneDecimal(percentile(a.frts, 50)),
		FrtP95:              roundOneDecimal(percentile(a.frts, 95)),
		FrtP99:              roundOneDecimal(percentile(a.frts, 99)),
		SpeedP50:            roundOneDecimal(percentile(a.speeds, 50)),
	}
	if total := a.success + a.failed; total > 0 {
		s.SuccessRate = roundRate(float64(a.success) / float64(total))
	}
	if inputTotal := a.promptTokens + a.cacheTokens + a.cacheCreationTokens; inputTotal > 0 {
		s.CacheHitRate = roundRate(float64(a.cacheTokens) / float64(inputTotal))
	}
	if len(a.frts) > 0 {
		s.SlowRate = roundRate(float64(a.slow) / float64(len(a.frts)))
	}
	return s
}

type dashboardModelQuotaKey struct {
	createdAt int64
	modelName string
}

type dashboardErrorKey struct {
	statusCode int
	errorType  string
	message    string
	local      bool
}

type dashboardBuilder struct {
	filter         DashboardFilter
	bucketSeconds  int64
	summary        dashboardAcc
	localErrors    int
	minuteRequests map[int64]int
	minuteTokens   map[int64]int64
	trends         map[int64]*dashboardAcc
	modelQuota     map[dashboardModelQuotaKey]int64
	models         map[string]*dashboardAcc
	channels       map[int]*dashboardAcc
	users          map[int]*DashboardRank
	tokens         map[int]*DashboardRank
	errStatus      map[string]int
	errType        map[string]int
	errChannel     map[int]int
	errMessages    map[dashboardErrorKey]*DashboardErrorMessage
}

func GetDashboardData(filter DashboardFilter) (*DashboardData, error) {
	tx := LOG_DB.Table("logs").
		Select("type, created_at, user_id, username, token_id, token_name, model_name, channel_id, quota, prompt_tokens, completion_tokens, use_time, is_stream, content, other").
		Where("type IN ? AND created_at >= ? AND created_at <= ?", []int{LogTypeConsume, LogTypeError}, filter.StartTimestamp, filter.EndTimestamp)
	if filter.UserId > 0 {
		tx = tx.Where("user_id = ?", filter.UserId)
	}
	if filter.Username != "" {
		tx = tx.Where("username = ?", filter.Username)
	}
	if filter.TokenName != "" {
		tx = tx.Where("token_name = ?", filter.TokenName)
	}
	if filter.Group != "" {
		tx = tx.Where(groupCol+" = ?", filter.Group)
	}
	if filter.ChannelId > 0 {
		tx = tx.Where("channel_id = ?", filter.ChannelId)
	}
	if len(filter.ModelNames) > 0 {
		tx = tx.Where("model_name IN ?", filter.ModelNames)
	}
	rows, err := tx.Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	builder := newDashboardBuilder(filter)
	for rows.Next() {
		var row dashboardLogRow
		if err := LOG_DB.ScanRows(rows, &row); err != nil {
			return nil, err
		}
		builder.add(&row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return builder.build()
}

func newDashboardBuilder(filter DashboardFilter) *dashboardBuilder {
	return &dashboardBuilder{
		filter:         filter,
		bucketSeconds:  getDashboardBucketSeconds(filter.EndTimestamp - filter.StartTimestamp),
		minuteRequests: make(map[int64]int),
		minuteTokens:   make(map[int64]int64),
		trends:         make(map[int64]*dashboardAcc),
		modelQuota:     make(map[dashboardModelQuotaKey]int64),
		models:         make(map[string]*dashboardAcc),
		channels:       make(map[int]*dashboardAcc),
		users:          make(map[int]*DashboardRank),
		tokens:         make(map[int]*DashboardRank),
		errStatus:      make(map[string]int),
		errType:        make(map[string]int),
		errChannel:     make(map[int]int),
		errMessages:    make(map[dashboardErrorKey]*DashboardErrorMessage),
	}
}

func getDashboardBucketSeconds(duration int64) int64 {
	if duration <= 6*3600 {
		return 300
	}
	if duration <= 3*86400 {
		return 3600
	}
	return 86400
}

func (b *dashboardBuilder) bucketOf(timestamp int64) int64 {
	offset := b.filter.TzOffset
	return (timestamp+offset)/b.bucketSeconds*b.bucketSeconds - offset
}

func (b *dashboardBuilder) trend(timestamp int64) *dashboardAcc {
	return getOrCreateAcc(b.trends, b.bucketOf(timestamp))
}

func getOrCreateAcc[K comparable](accs map[K]*dashboardAcc, key K) *dashboardAcc {
	acc, ok := accs[key]
	if !ok {
		acc = &dashboardAcc{}
		accs[key] = acc
	}
	return acc
}

func (b *dashboardBuilder) rank(row *dashboardLogRow, quota int64, tokens int64) {
	if b.filter.IsAdmin {
		user, ok := b.users[row.UserId]
		if !ok {
			user = &DashboardRank{Name: row.Username}
			b.users[row.UserId] = user
		}
		user.Requests++
		user.Quota += quota
		user.Tokens += tokens
	}
	token, ok := b.tokens[row.TokenId]
	if !ok {
		name := row.TokenName
		if b.filter.IsAdmin {
			name = row.TokenName + " (" + row.Username + ")"
		}
		token = &DashboardRank{Name: name}
		b.tokens[row.TokenId] = token
	}
	token.Requests++
	token.Quota += quota
	token.Tokens += tokens
}

func (b *dashboardBuilder) add(row *dashboardLogRow) {
	var other dashboardLogOther
	if row.Other != "" {
		// other 为历史日志的扩展字段，个别字段类型不符时其余字段仍可用
		_ = json.Unmarshal([]byte(row.Other), &other)
	}
	if row.Type == LogTypeError {
		b.addError(row, &other)
		return
	}
	tokens := int64(row.PromptTokens + row.CompletionTokens + other.CacheTokens + other.CacheCreationTokens)
	b.summary.addSuccess(row, &other)
	b.trend(row.CreatedAt).addSuccess(row, &other)
	getOrCreateAcc(b.models, row.ModelName).addSuccess(row, &other)
	if b.filter.IsAdmin {
		getOrCreateAcc(b.channels, row.ChannelId).addSuccess(row, &other)
	}
	b.modelQuota[dashboardModelQuotaKey{b.bucketOf(row.CreatedAt), row.ModelName}] += int64(row.Quota)
	b.minuteRequests[row.CreatedAt/60]++
	b.minuteTokens[row.CreatedAt/60] += tokens
	b.rank(row, int64(row.Quota), tokens)
}

func (b *dashboardBuilder) addError(row *dashboardLogRow, other *dashboardLogOther) {
	// 普通用户只能看到最终返回给自己的错误，看不到重试过程中各渠道的失败
	if !b.filter.IsAdmin && !other.Final {
		return
	}
	message := row.Content
	if b.filter.IsAdmin {
		message = other.AdminInfo.ErrorMessage
	}
	errorType := other.ErrorType
	if errorType == "" {
		errorType = "unknown"
	}
	b.errStatus[strconv.Itoa(other.StatusCode)]++
	b.errType[errorType]++
	if b.filter.IsAdmin && row.ChannelId > 0 {
		b.errChannel[row.ChannelId]++
	}
	key := dashboardErrorKey{other.StatusCode, errorType, message, other.Local}
	item, ok := b.errMessages[key]
	if !ok {
		item = &DashboardErrorMessage{StatusCode: other.StatusCode, ErrorType: errorType, Message: message, Local: other.Local}
		b.errMessages[key] = item
	}
	item.Count++
	item.LastAt = max(item.LastAt, row.CreatedAt)

	if other.Local {
		b.localErrors++
		return
	}
	if b.filter.IsAdmin && row.ChannelId > 0 {
		getOrCreateAcc(b.channels, row.ChannelId).failed++
	}
	if !other.Final {
		return
	}
	b.summary.failed++
	b.trend(row.CreatedAt).failed++
	getOrCreateAcc(b.models, row.ModelName).failed++
	b.minuteRequests[row.CreatedAt/60]++
	b.rank(row, 0, 0)
}

func (b *dashboardBuilder) build() (*DashboardData, error) {
	channelNames, err := b.loadChannelNames()
	if err != nil {
		return nil, err
	}
	data := &DashboardData{
		BucketSeconds:    b.bucketSeconds,
		Summary:          b.buildSummary(),
		Trends:           b.buildTrends(),
		ModelQuotaTrends: b.buildModelQuotaTrends(),
		Models:           make([]DashboardRow, 0, len(b.models)),
		Channels:         make([]DashboardRow, 0, len(b.channels)),
		Errors: DashboardErrors{
			ByStatus:    sortCounts(b.errStatus),
			ByType:      sortCounts(b.errType),
			ByChannel:   make([]DashboardCount, 0, len(b.errChannel)),
			TopMessages: b.buildTopErrors(),
		},
		Rankings: DashboardRankings{
			UsersByQuota:     topRanks(b.users, rankByQuota),
			UsersByRequests:  topRanks(b.users, rankByRequests),
			TokensByQuota:    topRanks(b.tokens, rankByQuota),
			TokensByRequests: topRanks(b.tokens, rankByRequests),
		},
	}
	for name, acc := range b.models {
		data.Models = append(data.Models, DashboardRow{Name: name, DashboardStat: acc.stat()})
	}
	for id, acc := range b.channels {
		data.Channels = append(data.Channels, DashboardRow{Name: channelNames[id], ChannelId: id, DashboardStat: acc.stat()})
	}
	for id, count := range b.errChannel {
		data.Errors.ByChannel = append(data.Errors.ByChannel, DashboardCount{Name: channelNames[id], Count: count})
	}
	sortRowsByRequests(data.Models)
	sortRowsByRequests(data.Channels)
	sort.Slice(data.Errors.ByChannel, func(i, j int) bool {
		return data.Errors.ByChannel[i].Count > data.Errors.ByChannel[j].Count
	})
	return data, nil
}

func (b *dashboardBuilder) loadChannelNames() (map[int]string, error) {
	names := make(map[int]string)
	ids := make([]int, 0, len(b.channels)+len(b.errChannel))
	for id := range b.channels {
		ids = append(ids, id)
	}
	for id := range b.errChannel {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return names, nil
	}
	var channels []Channel
	if err := DB.Select("id, name").Where("id IN ?", ids).Find(&channels).Error; err != nil {
		return nil, err
	}
	for _, channel := range channels {
		names[channel.Id] = channel.Name
	}
	for _, id := range ids {
		if _, ok := names[id]; !ok {
			names[id] = "#" + strconv.Itoa(id) + "（已删除）"
		}
	}
	return names, nil
}

func (b *dashboardBuilder) buildSummary() DashboardSummary {
	summary := DashboardSummary{
		DashboardStat: b.summary.stat(),
		LocalErrors:   b.localErrors,
	}
	var totalTokens int64
	for minute, count := range b.minuteRequests {
		summary.PeakRPM = max(summary.PeakRPM, count)
		summary.PeakTPM = max(summary.PeakTPM, b.minuteTokens[minute])
		totalTokens += b.minuteTokens[minute]
	}
	// 结束时间在未来时只统计到当前时刻，避免平均值被拉低
	end := min(b.filter.EndTimestamp, time.Now().Unix())
	if minutes := float64(end-b.filter.StartTimestamp) / 60; minutes > 0 {
		summary.AvgRPM = roundOneDecimal(float64(summary.Success+summary.Failed) / minutes)
		summary.AvgTPM = roundOneDecimal(float64(totalTokens) / minutes)
	}
	return summary
}

func (b *dashboardBuilder) buildTrends() []DashboardTrend {
	trends := make([]DashboardTrend, 0)
	for bucket := b.bucketOf(b.filter.StartTimestamp); bucket <= b.filter.EndTimestamp; bucket += b.bucketSeconds {
		acc := getOrCreateAcc(b.trends, bucket)
		trends = append(trends, DashboardTrend{CreatedAt: bucket, DashboardStat: acc.stat()})
	}
	return trends
}

func (b *dashboardBuilder) buildModelQuotaTrends() []DashboardModelQuota {
	items := make([]DashboardModelQuota, 0, len(b.modelQuota))
	for key, quota := range b.modelQuota {
		items = append(items, DashboardModelQuota{CreatedAt: key.createdAt, ModelName: key.modelName, Quota: quota})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt == items[j].CreatedAt {
			return items[i].ModelName < items[j].ModelName
		}
		return items[i].CreatedAt < items[j].CreatedAt
	})
	return items
}

func (b *dashboardBuilder) buildTopErrors() []DashboardErrorMessage {
	items := make([]DashboardErrorMessage, 0, len(b.errMessages))
	for _, item := range b.errMessages {
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].LastAt > items[j].LastAt
		}
		return items[i].Count > items[j].Count
	})
	return items[:min(len(items), dashboardTopErrorNum)]
}

func rankByQuota(a, b *DashboardRank) bool {
	return a.Quota > b.Quota
}

func rankByRequests(a, b *DashboardRank) bool {
	return a.Requests > b.Requests
}

func topRanks(ranks map[int]*DashboardRank, less func(a, b *DashboardRank) bool) []DashboardRank {
	items := make([]*DashboardRank, 0, len(ranks))
	for _, rank := range ranks {
		items = append(items, rank)
	}
	sort.Slice(items, func(i, j int) bool {
		return less(items[i], items[j])
	})
	result := make([]DashboardRank, 0, dashboardTopN)
	for _, item := range items[:min(len(items), dashboardTopN)] {
		result = append(result, *item)
	}
	return result
}

func sortCounts(counts map[string]int) []DashboardCount {
	items := make([]DashboardCount, 0, len(counts))
	for name, count := range counts {
		items = append(items, DashboardCount{Name: name, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
	return items
}

func sortRowsByRequests(rows []DashboardRow) {
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Success+rows[i].Failed > rows[j].Success+rows[j].Failed
	})
}

func percentile(sortedValues []float64, p float64) float64 {
	if len(sortedValues) == 0 {
		return 0
	}
	rank := int(math.Ceil(p/100*float64(len(sortedValues)))) - 1
	return sortedValues[max(rank, 0)]
}

func roundOneDecimal(value float64) float64 {
	return math.Round(value*10) / 10
}

// roundRate 将比例转为保留两位小数的百分数
func roundRate(value float64) float64 {
	return math.Round(value*10000) / 100
}
