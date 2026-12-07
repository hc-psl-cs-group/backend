package model

type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Uid      string `json:"-"` // UserID as specified by OIDC OP
	Username string `json:"username"`
	Group    string `json:"group"`
}
