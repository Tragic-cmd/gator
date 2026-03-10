package config

type Config struct {
	Url string `json:"db_url"`
	CurrentUser string `json:"current_user_name"`
}
