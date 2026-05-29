package model

type Contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Short string `json:"short,omitempty"`
}

type Contacts struct {
	AccountId     string    `json:"account_id"`
	AccountName   string    `json:"account_name"`
	AccountAlias  string    `json:"account_alias"`
	ConnectStatus string    `json:"connect_status"`
	Contacts      []Contact `json:"contacts"`
}
