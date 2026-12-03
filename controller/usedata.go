package controller

import (
	"errors"
	"net/http"
	"one-api/model"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxDashboardRangeSeconds = 31 * 86400

func GetDashboard(c *gin.Context) {
	filter, err := parseDashboardFilter(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	filter.IsAdmin = true
	filter.Username = c.Query("username")
	filter.ChannelId, _ = strconv.Atoi(c.Query("channel"))
	respondDashboard(c, filter)
}

func GetSelfDashboard(c *gin.Context) {
	filter, err := parseDashboardFilter(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	filter.UserId = c.GetInt("id")
	respondDashboard(c, filter)
}

func respondDashboard(c *gin.Context, filter model.DashboardFilter) {
	data, err := model.GetDashboardData(filter)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": data})
}

func parseDashboardFilter(c *gin.Context) (model.DashboardFilter, error) {
	startTimestamp, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	endTimestamp, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	tzOffset, _ := strconv.ParseInt(c.Query("tz_offset"), 10, 64)
	if startTimestamp <= 0 || endTimestamp <= startTimestamp {
		return model.DashboardFilter{}, errors.New("结束时间必须晚于起始时间")
	}
	if endTimestamp-startTimestamp > maxDashboardRangeSeconds {
		return model.DashboardFilter{}, errors.New("时间跨度不能超过 31 天")
	}
	return model.DashboardFilter{
		StartTimestamp: startTimestamp,
		EndTimestamp:   endTimestamp,
		TokenName:      c.Query("token_name"),
		Group:          c.Query("group"),
		ModelNames:     parseModelNames(c.Query("model_names")),
		TzOffset:       tzOffset,
	}, nil
}

func parseModelNames(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	modelNames := make([]string, 0, len(parts))
	for _, item := range parts {
		modelName := strings.TrimSpace(item)
		if modelName == "" {
			continue
		}
		modelNames = append(modelNames, modelName)
	}
	return modelNames
}
