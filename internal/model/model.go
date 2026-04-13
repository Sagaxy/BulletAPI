package model

type Secret struct {
	ID           uint   `gorm:"primaryKey"`
	Nickname     string `json:"nickname"`
	KeyEncrypted string `json:"key_encrypted"`
}
