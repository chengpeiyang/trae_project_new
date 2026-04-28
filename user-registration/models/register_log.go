package models

import (
	"time"
)

type RegisterLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"index:idx_register_user_id;not null" json:"user_id"`
	Username      string    `gorm:"type:varchar(50);index:idx_register_username;not null" json:"username"`
	IP            string    `gorm:"type:varchar(50);index:idx_register_ip;not null" json:"ip"`
	UserAgent     string    `gorm:"type:varchar(500)" json:"user_agent"`
	Source        string    `gorm:"type:varchar(50)" json:"source"`
	DeviceType    string    `gorm:"type:varchar(50);index:idx_register_device_type" json:"device_type"`
	OS            string    `gorm:"type:varchar(50)" json:"os"`
	Browser       string    `gorm:"type:varchar(50)" json:"browser"`
	Referrer      string    `gorm:"type:varchar(255)" json:"referrer"`
	RequestURI    string    `gorm:"type:varchar(255)" json:"request_uri"`
	CreatedAt     time.Time `gorm:"index:idx_register_created_at" json:"created_at"`
}

func (RegisterLog) TableName() string {
	return "register_logs"
}
