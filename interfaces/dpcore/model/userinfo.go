package model

// UserInfo mirrors Java DP's persisted user_info record.
type UserInfo struct {
	UserName         string  `gorm:"column:username;primaryKey" json:"userName"`
	UserID           int     `gorm:"column:user_id;uniqueIndex;not null" json:"userId"`
	Password         string  `gorm:"column:password;not null" json:"-"`
	Mobile           *string `gorm:"column:mobile" json:"mobile"`
	Phone            *string `gorm:"column:phone" json:"phone"`
	Email            *string `gorm:"column:email" json:"email"`
	CreateTime       int64   `gorm:"column:create_time" json:"createTime"`
	UpdateTime       int64   `gorm:"column:update_time" json:"updateTime"`
	PasswordStrategy *string `gorm:"column:password_strategy" json:"passwordStrategy"`
	UserNameStrategy *string `gorm:"column:username_strategy" json:"userNameStrategy"`
	Status           string  `gorm:"column:status" json:"-"`
	RoleName         string  `gorm:"column:role_name;not null" json:"-"`
}

func (UserInfo) TableName(namer Namer) string { return tableName(namer, "user_info") }

type IUserRepository interface {
	CreateUser(user *UserInfo) error
	GetAllUsers() ([]UserInfo, error)
	GetUserByName(username string) (*UserInfo, error)
	GetUserByID(userID int) (*UserInfo, error)
	UpdateUser(oldUsername string, user *UserInfo) error
	UpdateUserPassword(username, password string, updateTime int64) error
	DeleteUser(username string) error
}
