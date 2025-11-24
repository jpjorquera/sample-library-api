package model

func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&Book{},
		&Role{},
		&Inventory{},
		&Loan{},
		&Access{},
		&RoleAccess{},
	}
}
