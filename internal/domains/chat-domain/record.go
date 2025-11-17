package chat_domain

import "github.com/ghost-gopher/amojo/internal/domains/user-domain"

type ChatRecord struct {
	ConversationId string `json:"conversation_id"`
	/*Source         struct {
		ExternalId string `json:"external_id,omitempty"`
	} `json:"source,omitempty"`*/
	User user_domain.UserRecord `json:"user"`
}
