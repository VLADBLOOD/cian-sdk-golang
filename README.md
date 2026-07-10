# Cian SDK for Go 🚀

**Простой и типобезопасный Go SDK** для взаимодействия с публичным API Cian. Предназначен для получения объявлений, статистики просмотров, отчётов по звонкам и работы с чатами.

---

## Быстрый обзор
- Пакет: `cian`
- Базовый URL: `https://public-api.cian.ru`
- Основной тип: `Cian` (создаётся через `New()`)
- Методы: `GetAds`, `GetAdsInfo`, `GetAdStats`, `GetChats`, `GetChatMessages`, `GetCallsByPeriod`
- Ошибки: `ErrBadRequest`, `ErrUnauthorized`, `ErrInternalServerError`, `ErrUnexpectedResponse`

---

## Установка ✅

```bash
go get github.com/VLADBLOOD/cian-sdk-golang
```

---

## Быстрый пример использования

```go
package main

import (
    "fmt"
    "log"

    "github.com/VLADBLOOD/cian-sdk-golang"
)

func main() {
    client := cian.New()

    // Замените на ваш настоящий токен
    token := "YOUR_TOKEN_HERE"

    // Пример: получить список объявлений
    ads, err := client.GetAds(token, 1, 20, "", nil, nil)
    if err != nil {
        log.Fatalf("GetAds failed: %v", err)
    }

    fmt.Printf("Total: %d, First announcement ID: %v\n", ads.TotalCount, ads.Announcements[0].ID)
}
```

> Примечание: метод `New()` создаёт HTTP-клиент с таймаутом по умолчанию. Для модульных тестов можно подставить `BaseURL` и `Client` через `httptest.Server`.

---

## Основные методы (коротко) 🔧

- GetAds(token string, page, pageSize int64, source string, statuses []string, userIDs []int64) (*AdsResponse, error)
- GetAdsInfo(token string, offerIDs []int64) (*AdsInfoResponse, error)
- GetAdStats(token string, offerIDs []int64, dateFrom, dateTo string) (*AdsInfoResponse, error)
- GetChats(token string, chatsCreatedFrom, chatsCreatedTill string, page, pageSize, employeeID int64, orderBy, orderDir string) (*ChatsResponse, error)
- GetChatMessages(token string, chatId, page, pageSize int64, readChat bool) (*MessagesResponse, error)
- GetCallsByPeriod(token string, dateFrom, dateTo string, page, pageSize, employeeID int64) (*CallsResponse, error)

Каждый метод возвращает структуру-ответ (например, `AdsResponse`) и ошибку.

---

## Обработка ошибок

Функция `request` возвращает одно из предопределённых ошибок при HTTP-кодах:

| HTTP код | Ошибка (в пакете) |
|---:|---|
| 400 | `ErrBadRequest` |
| 401 | `ErrUnauthorized` |
| 429 | `ErrTooManyRequests` |
| 500 | `ErrInternalServerError` |
| другой | `ErrUnexpectedResponse` (с распарсенным `BaseResponse`) |

Обрабатывайте ошибки по значению, например:

```go
res, err := client.GetAds(token, 1, 10, "", nil, nil)
if err == cian.ErrUnauthorized {
    // обновить токен
} else if err != nil {
    // логировать/обрабатывать
}
```

---

## Тестирование 🚦

В проекте есть примеры тестов, использующие `net/http/httptest`. Для запуска тестов выполните:

```bash
go test ./...
```

Пример простого теста:

```go
func TestGetAds(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, `{"operationId":"op","result":{"totalCount":0,"announcements":[]}}`)
    }))
    defer ts.Close()

    u, _ := url.Parse(ts.URL)
    client := &cian.Cian{Client: ts.Client(), BaseURL: u}

    _, err := client.GetAds("TEST", 1, 10, "", nil, nil)
    if err != nil { t.Fatal(err) }
}
```