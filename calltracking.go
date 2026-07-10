package cian

import (
	"context"
	"encoding/json"
	"fmt"
)

// CallsByPeriodRequest - запрос на получение отчёта по звонкам за период
type CallsRequest struct {
	DateFrom   string `url:"dateFrom"`   // Дата начала периода (обязательный)
	DateTo     string `url:"dateTo"`     // Дата конца периода (обязательный)
	EmployeeID int64  `url:"employeeId"` // ID сотрудника
	Page       int64  `url:"page"`       // Номер страницы (обязательный)
	PageSize   int64  `url:"pageSize"`   // Размер страницы (обязательный)
}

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
func (c *Cian) GetCallsByPeriod(ctx context.Context, token string, request *CallsRequest) (*CallsResponse, error) {
	params := map[string]string{
		"page":     fmt.Sprint(request.Page),
		"pageSize": fmt.Sprint(request.PageSize),
	}

	if request.DateFrom != "" {
		params["dateFrom"] = request.DateFrom
	}
	if request.DateTo != "" {
		params["dateTo"] = request.DateTo
	}
	if request.EmployeeID > 0 {
		params["employeeId"] = fmt.Sprint(request.EmployeeID)
	}

	_res, err := c.get(ctx, token, "/v2/get-calls-report", params)
	if err != nil {
		return nil, err
	}

	res := CallsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
