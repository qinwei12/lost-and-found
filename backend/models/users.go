package models

import "gorm.io/gorm"

// User 用户实体
type User struct {
	gorm.Model
	Username     string `json:"username" gorm:"unique;not null"`
	PasswordHash string `json:"password_hash" gorm:"not null"`
	Nickname     string `json:"nickname" gorm:"not null"`
	Phone        string `json:"phone" gorm:"not null"`
	Email        string `json:"email" gorm:"not null"`
	Role         string `json:"role" gorm:"not null; default:'user'"`
	Status       string `json:"status" gorm:"not null; default: '1'"`
}

//id              BIGSERIAL       PRIMARY KEY,
//username        VARCHAR(50)     NOT NULL UNIQUE,
//password_hash   VARCHAR(255)    NOT NULL,
//nickname        VARCHAR(50)     NOT NULL,
//avatar_url      VARCHAR(500),
//phone           VARCHAR(20),
//email           VARCHAR(100),
//role            VARCHAR(20)     NOT NULL DEFAULT 'user',   -- 'user' | 'admin'
//status          SMALLINT        NOT NULL DEFAULT 1,        -- 0=禁用 1=正常
//created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
//updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
