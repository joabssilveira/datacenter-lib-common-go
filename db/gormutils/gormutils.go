package dcenter_gormutils

import (
	"fmt"

	"gorm.io/gorm"
)

type PersistSanitizer interface {
	SanitizeForPersist()
}

func GormCreate[T any](
	payload T,
	db *gorm.DB,
) (*T, error) {

	// 🔴 sanitiza se o tipo suportar
	if s, ok := any(&payload).(PersistSanitizer); ok {
		s.SanitizeForPersist()
	}

	if err := db.Create(&payload).Error; err != nil {
		return nil, err
	}

	return &payload, nil
}

func GormUpdate[T any](
	payload T,
	id any,
	db *gorm.DB,
	keyName string,
) (*T, error) {

	// 🔴 sanitiza se o tipo suportar
	if s, ok := any(&payload).(PersistSanitizer); ok {
		s.SanitizeForPersist()
	}

	if err := db.Where(fmt.Sprintf("%s = ?", keyName), id).Updates(&payload).Error; err != nil {
		return nil, err
	}

	return &payload, nil
}
