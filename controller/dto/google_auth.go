package dto

type UserInfo struct {
	ID        int32   `json:"id"`
	Email     string  `json:"email"`
	FullName  string  `json:"full_name"`
	AliasName string  `json:"alias_name"`
	AvatarURL *string `json:"avatar_url"`
}
