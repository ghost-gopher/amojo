package chat_domain

import "github.com/ghost-gopher/amojo/internal/domains/user-domain"

type ChatPrototype struct {
	Id   string                    `json:"id"`
	User user_domain.UserPrototype `json:"user"`
}
