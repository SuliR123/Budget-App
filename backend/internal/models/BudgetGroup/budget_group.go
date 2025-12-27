package BudgetGroup

type BudgetGroup struct {
	ID                  string         `json:"id"`
	Users               []string       `json:"users"`
	GroupTotalBalance   float32        `json:"group_balance"`
	GroupCurrentBalance float32        `json:"group_total_balance"`
	GroupName           string         `json:"group_name"`
	SubGroups           *[]BudgetGroup `json:"sub_groups"`
	Purchases           *[]string      `json:"purchases"` // purchases associated with this group
}
