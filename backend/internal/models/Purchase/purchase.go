package purchase

type Purchase struct {
	ID            string
	UserId        string
	PurchaseFrom  string
	Price         float32
	Category      string
	BudgetGroupID string
}
