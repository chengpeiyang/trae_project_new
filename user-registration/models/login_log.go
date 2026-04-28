package models

import (
	"time"
)

type LoginLog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"index:idx_login_user_id;not null" json:"user_id"`
	Username       string    `gorm:"type:varchar(50);index:idx_login_username;not null" json:"username"`
	IP             string    `gorm:"type:varchar(50);index:idx_login_ip;not null" json:"ip"`
	UserAgent      string    `gorm:"type:varchar(500)" json:"user_agent"`
	DeviceType     string    `gorm:"type:varchar(50);index:idx_login_device_type" json:"device_type"`
	OS             string    `gorm:"type:varchar(50)" json:"os"`
	Browser        string    `gorm:"type:varchar(50)" json:"browser"`
	Source         string    `gorm:"type:varchar(50)" json:"source"`
	LoginType      string    `gorm:"type:varchar(50);default:password" json:"login_type"`
	LoginStatus    int       `gorm:"type:tinyint;index:idx_login_status;not null" json:"login_status"`
	FailureReason  string    `gorm:"type:varchar(255)" json:"failure_reason"`
	SessionID      string    `gorm:"type:varchar(100);index:idx_login_session_id" json:"session_id"`
	LoginLocation  string    `gorm:"type:varchar(100)" json:"login_location"`
	Referrer       string    `gorm:"type:varchar(255)" json:"referrer"`
	RequestURI     string    `gorm:"type:varchar(255)" json:"request_uri"`
	LoginAt        time.Time `gorm:"index:idx_login_at" json:"login_at"`
	CreatedAt      time.Time `gorm:"index:idx_created_at" json:"created_at"`
}

func (LoginLog) TableName() string {
	return "login_logs"
}
