package user_domain

type UserPrototype struct {
	Id       string `json:"id"`
	ClientId string `json:"client_id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}
