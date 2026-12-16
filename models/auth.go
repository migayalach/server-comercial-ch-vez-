package models

type Auth struct {
	ID       int    `json:"id"`
	NickName string `json:"nickname"`
	Password string `json:"-"`
	Status   bool   `json:"status"`
}
