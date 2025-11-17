package connect_domain

type ConnectPrototype struct {
	AccountId            string `json:"account_id"`
	ScopeId              string `json:"scope_id"`
	Title                string `json:"title"`
	HookApiVersion       string `json:"hook_api_version"`
	IsTimeWindowDisabled bool   `json:"is_time_window_disabled"`
}
