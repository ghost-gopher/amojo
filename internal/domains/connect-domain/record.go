package connect_domain

type ConnectRecord struct {
	AccountId            string `json:"account_id"`
	Title                string `json:"title,omitempty"`
	HookApiVersion       string `json:"hook_api_version,omitempty"`
	IsTimeWindowDisabled bool   `json:"is_time_window_disabled,omitempty"`
}
