package model

type Group struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Short string `json:"short,omitempty"`
}

type Groups struct {
	AccountId    string  `json:"account_id"`
	AccountName  string  `json:"account_name"`
	AccountAlias string  `json:"account_alias"`
	Groups       []Group `json:"groups"`
}
