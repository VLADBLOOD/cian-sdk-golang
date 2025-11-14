package model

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
	OperationID string `json:"operationId"`
	Result      struct {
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
		TotalCount int64 `json:"totalCount"` // общее количество звонков за период
	} `json:"result"`
}
