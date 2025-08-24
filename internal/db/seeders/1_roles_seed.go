package seeders

import (
	"fmt"
	"gorm.io/gorm/clause"
	db2 "task-api-golang/internal/db"
	"task-api-golang/internal/model/domain/role"
)

func RolesSeed() {
	roles := []role.Role{
		{Name: "admin", AltName: "Admin"},
		{Name: "user", AltName: "User"},
	}
	db := db2.New()

	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&roles).Error; err != nil {
		panic(fmt.Sprintf("failed seeding roles: %v", err))
	}

	fmt.Println("SEEDING ROLES SUCCESS ✅")
}
