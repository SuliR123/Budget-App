package User

import "github.com/SuliR123/budget-app/internal/models/BudgetGroup"

type User struct {
	ID           string                     `json:"id"`
	Username     string                     `json:"username"`
	Password     string                     `json:"password"`
	Email        string                     `json:"email"`
	BankInfo     []string                   `json:"bank_info"`
	Income       float32                    `json:"income"`
	BudgetGroups *[]BudgetGroup.BudgetGroup `json:"budget_groups"`
}
