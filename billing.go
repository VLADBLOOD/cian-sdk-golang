package cian

import (
	"context"
	"encoding/json"
	"fmt"
)

// OperationsResponse - ответ API со списком биллинговых операций
type OperationsResponse struct {
	Operations []Operation `json:"operations"`
}

// Operation - структура биллинговой операции
type Operation struct {
	Amount                float64  `json:"amount"`                // Сумма операции в рублях
	PointsAmount          float64  `json:"pointsAmount"`          // Сумма в баллах
	DiscountBonusesAmount *float64 `json:"discountBonusesAmount"` // Сумма бонусов скидки (может быть null)
	Comment               string   `json:"comment"`               // Комментарий к операции (может содержать HTML)
	Date                  string   `json:"date"`                  // Дата операции в формате ISO 8601
	Type                  string   `json:"type"`                  // Тип операции: "withdrawal", "deposit", "balance"
	PaymentType           string   `json:"paymentType"`           // Тип оплаты: "points", "money", "bonus"
	OfferID               int64    `json:"offerId"`               // ID объявления (если применимо)
	UserID                int64    `json:"userId"`                // ID пользователя
	LogObjectType         string   `json:"logObjectType"`         // Тип объекта: "suburban", "flat" и др.
}

// GetOperations - получение списка биллинговых операций за период.
// Параметры:
//   - from: начало периода (обязательный), формат: YYYY-MM-DD HH:MM
//   - to: конец периода (обязательный), формат: YYYY-MM-DD HH:MM
//   - operationType: тип операции (обязательный) - "all", "balance", "deposit", "withdrawal"
//   - paymentType: тип оплаты (обязательный) - "all", "bonus", "money", "points"
//   - page: номер страницы (обязательный, начиная с 1)
//   - pageSize: размер страницы (обязательный)
//   - employeeID: ID сотрудника (обязательный). Если 0 - вернёт операции для мастер-аккаунта
func (c *Cian) GetOperations(
	ctx context.Context,
	token, from, to, operationType, paymentType string,
	page, pageSize, employeeID int64,
) (*OperationsResponse, error) {
	_res, err := c.get(ctx, token, "/v1/get-operations", map[string]string{
		"from":          from,
		"to":            to,
		"operationType": operationType,
		"paymentType":   paymentType,
		"page":          fmt.Sprint(page),
		"pageSize":      fmt.Sprint(pageSize),
		"employeeId":    fmt.Sprint(employeeID),
	})
	if err != nil {
		return nil, err
	}

	res := OperationsResponse{}
	if err := json.Unmarshal(_res.Result, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
