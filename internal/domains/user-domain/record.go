package user_domain

type UserRecord struct {
	Id      string `json:"id"`
	Avatar  string `json:"avatar,omitempty"`
	Name    string `json:"name"`
	Profile struct {
		Phone string `json:"phone,omitempty"`
		Email string `json:"email,omitempty"`
	} `json:"profile,omitempty"`
	ProfileLink string `json:"profile_link,omitempty"`
}
