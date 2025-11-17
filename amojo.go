package amojo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ghost-gopher/amojo/internal"
	"github.com/ghost-gopher/amojo/internal/domains/chat-domain"
	"github.com/ghost-gopher/amojo/internal/domains/connect-domain"
	"github.com/ghost-gopher/amojo/internal/domains/user-domain"
	"github.com/ghost-gopher/amojo/internal/utils"
	"github.com/ghost-gopher/amojo/pkg"
)

const (
	APIHost       = "https://amojo.amocrm.ru"
	APIVersionTwo = "v2"
)

type AmoJo struct {
	client    internal.Client
	AccountId string
	Name      string
	channel   *utils.Channel
}

func New(host, id, name string, channel *utils.Channel) *AmoJo {
	opt := pkg.ClientOptions{
		internal.HeaderKeyContentType: internal.TypeApplicationJson,
		//internal.HeaderKeyAccept:      internal.TypeApplicationJson,
		//internal.HeaderKeyUserAgent:   "amojo/v1.0",
	}
	return &AmoJo{
		client:    pkg.NewClient(host, opt, 30),
		AccountId: id,
		Name:      name,
		channel:   channel,
	}
}

func (j *AmoJo) Connect(ctx context.Context) (*connect_domain.ConnectPrototype, error) {
	src := connect_domain.ConnectRecord{
		AccountId:            j.AccountId,
		Title:                j.Name,
		HookApiVersion:       APIVersionTwo,
		IsTimeWindowDisabled: true,
	}

	payload, err := internal.Request[connect_domain.ConnectPrototype](ctx, j.client, j.channel.Secret, http.MethodPost, j.ConnectPath(), src)
	if err != nil {
		return nil, err
	}

	return payload.Result, nil
}

func (j *AmoJo) ConnectPath() string {
	return fmt.Sprintf("/v2/origin/custom/%s/connect", j.channel.Id)
}

func (j *AmoJo) Disconnect(ctx context.Context) error {
	src := connect_domain.ConnectRecord{
		AccountId: j.AccountId,
	}
	_, err := internal.Request[utils.Empty](ctx, j.client, j.channel.Secret, http.MethodDelete, j.DisconnectPath(), src)
	return err
}

func (j *AmoJo) DisconnectPath() string {
	return fmt.Sprintf("/v2/origin/custom/%s/disconnect", j.channel.Id)
}

func (j *AmoJo) CreateChats(ctx context.Context, id, scope string, user user_domain.UserRecord) (*chat_domain.ChatPrototype, error) {
	src := chat_domain.ChatRecord{
		ConversationId: id,
		User:           user,
	}

	payload, err := internal.Request[chat_domain.ChatPrototype](ctx, j.client, j.channel.Secret, http.MethodPost, j.ChatsPath(scope), src)
	if err != nil {
		return nil, err
	}

	return payload.Result, nil
}

func (j *AmoJo) ChatsPath(scope string) string {
	return fmt.Sprintf("/v2/origin/custom/%s/chats", scope)
}

func (j *AmoJo) ChatHistory(ctx context.Context, id, scope string) (*utils.Unknown, error) {
	payload, err := internal.Request[utils.Unknown](ctx, j.client, j.channel.Secret, http.MethodPost, j.HistoryPath(scope, id), nil)
	if err != nil {
		return nil, err
	}

	return payload.Result, nil
}

func (j *AmoJo) HistoryPath(scope, id string) string {
	return fmt.Sprintf("/v2/origin/custom/%s/chats/%s/history", scope, id)
}
