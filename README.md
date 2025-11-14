# Cian SDK for Go

Высокоуровневый, типобезопасный Go SDK для работы с публичным Cian API.
Проект предоставляет удобный клиент с сервисами для работы с объявлениями, статистикой, звонками и чатами.

Ключевые идеи:
- Простая, очевидная обёртка над HTTP API Cian
- Типизированные модели запросов/ответов в пакете `model`
- Отдельный HTTP-клиент с поддержкой токена и таймаутов

Совместимость и зависимости
- Go 1.24+
- В go.mod подключена зависимость: `github.com/google/go-querystring` (для формирования query-параметров)

Установка

```bash
go get github.com/VLADBLOOD/cian-sdk-golang
```

Импорты (пример):

```go
import (
    "context"
    "fmt"

    "github.com/VLADBLOOD/cian-sdk-golang/client"
    "github.com/VLADBLOOD/cian-sdk-golang/model"
)
```

Краткое описание архитектуры
- `client` — центральный агрегатор сервисов. Экземпляр `client.Client` содержит сервисы и объект авторизации.
- `api` — реализация сервисов и HTTP-клиента (`api.HTTPClient`).
- `model` — типы запросов/ответов (Ads, Calls, Chats и пр.).

Сервисы
- ADS — работа с объявлениями
  - GetAds(ctx, *model.AdsRequest) (*model.AdsResponse, error)
  - GetAdsInfo(ctx, *model.AdsInfoRequest) (*model.AdsInfoResponse, error)
  - GetAdStats(ctx, *model.AdStatsRequest) (*model.AdStatsResponse, error)
- CallTracking — отчёты по звонкам
  - GetCallsByPeriod(ctx, *model.CallsRequest) (*model.CallsResponse, error)
- Messenger — работа с чатами/сообщениями
  - GetChats(ctx, *model.ChatsRequest) (*model.ChatsResponse, error)
  - GetChatMessages(ctx, *model.MessagesRequest) (*model.MessagesResponse, error)

Как работает авторизация
-----------------------
В репозитории реализован минимальный объект `Authorization` с методами `SetToken`/`GetToken`.
HTTP-клиент (`api.HTTPClient`) требует, чтобы токен был установлен заранее — иначе он вернёт ошибку.

В текущей реализации автоматического получения/обновления токена нет — токен нужно получить извне
и передать в SDK через `client.Auth.SetToken(&token)`.

Базовые константы
- baseURL: `https://public-api.cian.ru`
- Таймауты: `_defaultTimeoutHTTP = 30s`, `_defaultTimeoutToken = 10s`

Примеры использования
---------------------
1) Быстрый старт — создать клиент и задать токен

```go
package main

import (
    "context"
    "fmt"

    "github.com/VLADBLOOD/cian-sdk-golang/client"
    "github.com/VLADBLOOD/cian-sdk-golang/model"
)

func main() {
    // Создаём клиент
    c, err := client.NewClient()
    if err != nil {
        panic(err)
    }

    // Устанавливаем валидный Bearer-токен (получите его отдельно)
    token := "your_bearer_token_here"
    c.Auth.SetToken(&token)

    ctx := context.Background()

    // Запрос списка объявлений (страница 1, по 20 записей)
    adsResp, err := c.ADS.GetAds(ctx, &model.AdsRequest{Page: 1, PageSize: 20})
    if err != nil {
        panic(err)
    }
    fmt.Printf("Got %d announcements, total: %d\n", len(adsResp.Result.Announcements), adsResp.Result.TotalCount)
}
```

2) Получение детальной информации по списку объявлений

```go
infoReq := &model.AdsInfoRequest{OfferIDs: []int64{12345, 67890}}
infoResp, err := c.ADS.GetAdsInfo(ctx, infoReq)
if err != nil {
    // обработка ошибки
}
for _, offer := range infoResp.Result.Offers {
    fmt.Println(offer.ID, offer.Title, offer.Price)
}
```

3) Статистика по просмотрам объявления за диапазон дат

```go
statsReq := &model.AdStatsRequest{OfferID: 12345, DateFrom: "2025-10-01", DateTo: "2025-10-10"}
statsResp, err := c.ADS.GetAdStats(ctx, statsReq)
if err != nil { /* ... */ }
for _, d := range statsResp.Result.ViewsByDays {
    fmt.Println(d.Date, d.Views)
}
```

4) Отчёт по звонкам за период

```go
callsReq := &model.CallsRequest{DateFrom: "2025-10-01", DateTo: "2025-10-31", Page: 1, PageSize: 100}
callsResp, err := c.CallTracking.GetCallsByPeriod(ctx, callsReq)
if err != nil { /* ... */ }
fmt.Printf("Total calls: %d\n", callsResp.Result.TotalCount)
```

5) Чаты и сообщения (Messenger)

```go
chatsReq := &model.ChatsRequest{ChatCreatedFrom: "2025-10-01T00:00:00Z", ChatCreatedTill: "2025-10-31T23:59:59Z", Page: 1, PageSize: 50}
chatsResp, err := c.Messenger.GetChats(ctx, chatsReq)
if err != nil { /* ... */ }
fmt.Printf("Chats: %d\n", chatsResp.Result.TotalCount)
```

Поведение при ошибках
---------------------
- HTTP клиент возвращает ошибку, если токен не установлен: `token is not initialised`.
- Если сервер вернёт код, отличный от 200 OK, SDK возвращает код в ошибке (в текущей реализации — текстовую ошибку).
- Дальнейшее улучшение: централизованный распарсинг тела ошибки и автоматическое обновление токена (в планах).

Советы и ограничения
- Токен необходимо получать и обновлять вне SDK (пока). SDK поддерживает установку токена.
- Модели в `model` подготовлены под JSON-ответы API; проверьте поля перед использованием.
