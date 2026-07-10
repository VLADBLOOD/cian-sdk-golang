package cian

import (
	"context"
	"encoding/json"
	"fmt"
)

// CallsByPeriodResponse - ответ API с отчётом по звонкам за период
type CallsResponse struct {
	Calls []struct {
		SourcePhone       string `json:"sourcePhone"`       // исходящий номер
		CalltrackingPhone string `json:"calltrackingPhone"` // номер трекинга
		DestinationPhone  string `json:"destinationPhone"`  // целевой номер
		Duration          int64  `json:"duration"`          // длительность в секундах
		Status            string `json:"status"`            // статус звонка: "success", "failed" и т.д.
		CallID            int64  `json:"callId"`            // ID звонка
		EmployeeID        int64  `json:"employeeId"`        // ID сотрудника
		Date              string `json:"date"`              // дата в формате YYYY-MM-DD
		DateTime          string `json:"datetime"`          // дата и время с таймзоной
		Offer             struct {
			ID         int64   `json:"id"`         // ID объявления
			ExternalID *string `json:"externalId"` // может быть null
			URL        *string `json:"url"`        // может быть null
		} `json:"offer"` // привязка к объявлению (если есть)
	} `json:"calls"`
}

// GetCallsByPeriod - возвращает звонки за период.
func (c *Cian) GetCallsByPeriod(ctx context.Context, token, dateFrom, dateTo string, page, pageSize, employeeID int64) (*CallsResponse, error) {
	_res, err := c.get(ctx, token, "/v2/get-calls-report", map[string]string{
		"dateFrom":   dateFrom,
		"dateTo":     dateTo,
		"page":       fmt.Sprint(page),
		"pageSize":   fmt.Sprint(pageSize),
		"employeeId": fmt.Sprint(employeeID),
	})
	if err != nil {
		return nil, err
	}

	res := CallsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
