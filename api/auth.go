package api

type IAuthorization interface {
	GetToken() *string
	SetToken(bearer_token *string)
}

// Authorization управляет токенами: их установкой и получением
type Authorization struct {
	token *string
}

// NewHttpClient - конструктор HTTP-клиента с установленным таймаутом и токеном авторизации.
func NewAuthorization() *Authorization {
	return &Authorization{
		token: nil,
	}
}

// SetToken - устанавливаем значение токена
func (a *Authorization) SetToken(bearer_token *string) {
	a.token = bearer_token
}

// Возвращает токен
func (a *Authorization) GetToken() *string {
	return a.token
}
