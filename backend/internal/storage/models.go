package storage

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user account
type User struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Username           string         `gorm:"uniqueIndex;not null;size:50" json:"username"`
	PasswordHash       string         `gorm:"not null;size:128" json:"-"`
	Email              string         `gorm:"uniqueIndex;size:100" json:"email,omitempty"`
	EncryptionKeyHash  string         `gorm:"not null;size:64" json:"-"`
	CreatedAt          time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"not null" json:"updated_at"`
	LastLoginAt        *time.Time     `json:"last_login_at,omitempty"`
	IsActive           bool           `gorm:"not null;default:true" json:"is_active"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

// Asset represents user's assets or liabilities
type Asset struct {
	ID                   uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID               uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Name                 string         `gorm:"not null;size:200" json:"name"` // Encrypted
	NameEncrypted        bool           `gorm:"not null;default:true" json:"-"`
	AssetType            string         `gorm:"not null;size:30" json:"asset_type"`
	CategoryID           uuid.UUID      `gorm:"type:uuid;not null;index" json:"category_id"`
	Amount               string         `gorm:"not null" json:"amount"` // Encrypted, stored as string
	AmountEncrypted      bool           `gorm:"not null;default:true" json:"-"`
	Currency             string         `gorm:"not null;size:3;index" json:"currency"`
	Liquidity            string         `gorm:"not null;size:20" json:"liquidity"`
	RiskLevel            string         `gorm:"not null;size:20" json:"risk_level"`
	Institution          string         `gorm:"size:100" json:"institution,omitempty"`
	AccountNumberHint    string         `gorm:"size:20" json:"account_number_hint,omitempty"`
	Notes                string         `gorm:"type:text" json:"notes,omitempty"` // Encrypted
	RecognitionResultID  *uuid.UUID     `gorm:"type:uuid" json:"recognition_result_id,omitempty"`
	CreatedAt            time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt            time.Time      `gorm:"not null" json:"updated_at"`
	IsLiability          bool           `gorm:"not null;default:false" json:"is_liability"`
	IsDeleted            bool           `gorm:"not null;default:false" json:"-"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Category             *AssetCategory     `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	RecognitionResult    *RecognitionResult `gorm:"foreignKey:RecognitionResultID" json:"-"`
}

// AssetCategory represents multi-level asset classification
type AssetCategory struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name         string         `gorm:"not null;size:50" json:"name"`
	ParentID     *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Level        int            `gorm:"not null" json:"level"`
	DisplayOrder int            `gorm:"default:0" json:"display_order"`
	Icon         string         `gorm:"size:50" json:"icon,omitempty"`
	Color        string         `gorm:"size:7" json:"color,omitempty"`
	IsSystem     bool           `gorm:"not null;default:true" json:"is_system"`
	CreatedAt    time.Time      `gorm:"not null" json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Children     []AssetCategory `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// UserInput represents user's raw input for processing
type UserInput struct {
	ID               uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID           uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	InputType        string         `gorm:"not null;size:20" json:"input_type"` // TEXT, EXCEL, IMAGE
	RawContent       string         `gorm:"type:text;not null" json:"-"` // Text content or file path
	FileName         string         `gorm:"size:255" json:"file_name,omitempty"`
	FileSize         int64          `json:"file_size,omitempty"`
	ProcessingStatus string         `gorm:"not null;size:20;default:'PENDING';index" json:"processing_status"`
	ErrorMessage     string         `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt        time.Time      `gorm:"not null" json:"created_at"`
	ProcessedAt      *time.Time     `json:"processed_at,omitempty"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// RecognitionResult represents AI recognition output
type RecognitionResult struct {
	ID                  uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserInputID         uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_input_id"`
	RecognizedData      string         `gorm:"type:jsonb;not null" json:"recognized_data"` // JSON
	ConfidenceScore     *float64       `json:"confidence_score,omitempty"`
	ModelVersion        string         `gorm:"not null;size:50" json:"model_version"`
	IsConfirmed         bool           `gorm:"not null;default:false;index" json:"is_confirmed"`
	ConfirmedAt         *time.Time     `json:"confirmed_at,omitempty"`
	UserModifications   string         `gorm:"type:jsonb" json:"user_modifications,omitempty"` // JSON
	CreatedAt           time.Time      `gorm:"not null" json:"created_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`
}

// Currency represents supported currency types
type Currency struct {
	Code          string    `gorm:"primaryKey;size:3" json:"code"`
	NameZh        string    `gorm:"not null;size:50" json:"name_zh"`
	NameEn        string    `gorm:"not null;size:50" json:"name_en"`
	Symbol        string    `gorm:"not null;size:10" json:"symbol"`
	DecimalPlaces int       `gorm:"not null;default:2" json:"decimal_places"`
	IsActive      bool      `gorm:"not null;default:true" json:"is_active"`
}

// AuditLog represents security audit trail
type AuditLog struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Action       string         `gorm:"not null;size:20;index" json:"action"`
	ResourceType string         `gorm:"not null;size:50" json:"resource_type"`
	ResourceID   *uuid.UUID     `gorm:"type:uuid" json:"resource_id,omitempty"`
	IPAddress    string         `gorm:"size:45" json:"ip_address,omitempty"`
	UserAgent    string         `gorm:"size:255" json:"user_agent,omitempty"`
	RequestID    *uuid.UUID     `gorm:"type:uuid" json:"request_id,omitempty"`
	Details      string         `gorm:"type:jsonb" json:"details,omitempty"` // JSON, sanitized
	CreatedAt    time.Time      `gorm:"not null;index" json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hook for UUID generation
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (a *Asset) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (ac *AssetCategory) BeforeCreate(tx *gorm.DB) error {
	if ac.ID == uuid.Nil {
		ac.ID = uuid.New()
	}
	return nil
}

func (ui *UserInput) BeforeCreate(tx *gorm.DB) error {
	if ui.ID == uuid.Nil {
		ui.ID = uuid.New()
	}
	return nil
}

func (rr *RecognitionResult) BeforeCreate(tx *gorm.DB) error {
	if rr.ID == uuid.Nil {
		rr.ID = uuid.New()
	}
	return nil
}

func (al *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if al.ID == uuid.Nil {
		al.ID = uuid.New()
	}
	return nil
}
