package storage

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedCurrencies creates initial currency data
func SeedCurrencies(db *gorm.DB) error {
	currencies := []Currency{
		{Code: "CNY", NameZh: "人民币", NameEn: "Chinese Yuan", Symbol: "¥", DecimalPlaces: 2, IsActive: true},
		{Code: "USD", NameZh: "美元", NameEn: "US Dollar", Symbol: "$", DecimalPlaces: 2, IsActive: true},
		{Code: "EUR", NameZh: "欧元", NameEn: "Euro", Symbol: "€", DecimalPlaces: 2, IsActive: true},
		{Code: "HKD", NameZh: "港币", NameEn: "Hong Kong Dollar", Symbol: "HK$", DecimalPlaces: 2, IsActive: true},
		{Code: "JPY", NameZh: "日元", NameEn: "Japanese Yen", Symbol: "¥", DecimalPlaces: 0, IsActive: true},
		{Code: "GBP", NameZh: "英镑", NameEn: "British Pound", Symbol: "£", DecimalPlaces: 2, IsActive: true},
	}

	for _, currency := range currencies {
		var existing Currency
		result := db.Where("code = ?", currency.Code).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			if err := db.Create(&currency).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// SeedCategories creates initial asset category tree
func SeedCategories(db *gorm.DB) error {
	// Check if categories already exist
	var count int64
	db.Model(&AssetCategory{}).Count(&count)
	if count > 0 {
		return nil // Already seeded
	}

	// Level 1: Top-level categories
	cashEquivalentID := uuid.New()
	fixedIncomeID := uuid.New()
	equityID := uuid.New()
	realEstateID := uuid.New()
	liabilityID := uuid.New()

	level1Categories := []AssetCategory{
		{ID: cashEquivalentID, Name: "现金与等价物", Level: 1, DisplayOrder: 1, Icon: "money", Color: "#52c41a", IsSystem: true},
		{ID: fixedIncomeID, Name: "固定收益", Level: 1, DisplayOrder: 2, Icon: "bank", Color: "#1890ff", IsSystem: true},
		{ID: equityID, Name: "权益类", Level: 1, DisplayOrder: 3, Icon: "stock", Color: "#fa541c", IsSystem: true},
		{ID: realEstateID, Name: "不动产", Level: 1, DisplayOrder: 4, Icon: "home", Color: "#722ed1", IsSystem: true},
		{ID: liabilityID, Name: "负债", Level: 1, DisplayOrder: 5, Icon: "credit-card", Color: "#f5222d", IsSystem: true},
	}

	for _, category := range level1Categories {
		if err := db.Create(&category).Error; err != nil {
			return err
		}
	}

	// Level 2: Sub-categories
	level2Categories := []AssetCategory{
		// Cash & Equivalents
		{Name: "现金", ParentID: &cashEquivalentID, Level: 2, DisplayOrder: 1, IsSystem: true},
		{Name: "活期存款", ParentID: &cashEquivalentID, Level: 2, DisplayOrder: 2, IsSystem: true},
		{Name: "货币基金", ParentID: &cashEquivalentID, Level: 2, DisplayOrder: 3, IsSystem: true},

		// Fixed Income
		{Name: "定期存款", ParentID: &fixedIncomeID, Level: 2, DisplayOrder: 1, IsSystem: true},
		{Name: "债券", ParentID: &fixedIncomeID, Level: 2, DisplayOrder: 2, IsSystem: true},
		{Name: "债券型基金", ParentID: &fixedIncomeID, Level: 2, DisplayOrder: 3, IsSystem: true},

		// Equity
		{Name: "股票", ParentID: &equityID, Level: 2, DisplayOrder: 1, IsSystem: true},
		{Name: "股票型基金", ParentID: &equityID, Level: 2, DisplayOrder: 2, IsSystem: true},
		{Name: "混合型基金", ParentID: &equityID, Level: 2, DisplayOrder: 3, IsSystem: true},

		// Real Estate
		{Name: "住宅", ParentID: &realEstateID, Level: 2, DisplayOrder: 1, IsSystem: true},
		{Name: "商业地产", ParentID: &realEstateID, Level: 2, DisplayOrder: 2, IsSystem: true},

		// Liabilities
		{Name: "短期负债", ParentID: &liabilityID, Level: 2, DisplayOrder: 1, IsSystem: true},
		{Name: "长期负债", ParentID: &liabilityID, Level: 2, DisplayOrder: 2, IsSystem: true},
	}

	for _, category := range level2Categories {
		if err := db.Create(&category).Error; err != nil {
			return err
		}
	}

	return nil
}
