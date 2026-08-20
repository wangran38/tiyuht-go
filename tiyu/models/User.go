package models

import (
	"time"
)

// User 会员表（前台用户，区别于后台 admin 表）
type User struct {
	Id           int64     `json:"id"`
	Username     string    `json:"username" xorm:"varchar(60) notnull comment('用户名')"`
	Password     string    `json:"-" xorm:"varchar(64) notnull comment('密码 MD5')"`
	Salt         string    `json:"-" xorm:"varchar(20) comment('密码盐')"`
	Nickname     string    `json:"nickname" xorm:"varchar(60) comment('昵称')"`
	Avatar       string    `json:"avatar" xorm:"varchar(255) comment('头像 URL')"`
	Realname     string    `json:"realname" xorm:"varchar(60) comment('真实姓名')"`
	Mobile       string    `json:"mobile" xorm:"varchar(20) comment('手机号')"`
	Email        string    `json:"email" xorm:"varchar(100) comment('邮箱')"`
	Gender       int       `json:"gender" xorm:"notnull default 0 comment('性别 0未知 1男 2女') TINYINT"`
	Birthday     string    `json:"birthday" xorm:"varchar(10) comment('生日 YYYY-MM-DD')"`
	Idcard       string    `json:"idcard" xorm:"varchar(20) comment('身份证号')"`
	Address      string    `json:"address" xorm:"varchar(255) comment('联系地址')"`
	FavoriteTeams    string `json:"favorite_teams" xorm:"varchar(500) comment('支持的球队 多个用逗号分开')"`
	FavoritePlayers  string `json:"favorite_players" xorm:"varchar(500) comment('支持的球员 多个用逗号分开')"`
	Point        int       `json:"point" xorm:"not null default 0 comment('积分')"`
	Level        int       `json:"level" xorm:"not null default 1 comment('会员等级')"`
	LastLoginIp  string    `json:"last_login_ip" xorm:"varchar(60) comment('最后登录 IP')"`
	LastLoginAt  int       `json:"last_login_at" xorm:"comment('最后登录时间戳')"`
	Status       string    `json:"status" xorm:"varchar(40) notnull default 'normal' comment('状态 normal/hidden/banned')"`
	Created      time.Time `json:"created_at" xorm:"created int"`
	Updated      time.Time `json:"updated_at" xorm:"updated int"`
}

func (a *User) TableName() string {
	return "user"
}

// 分页列表
func GetMemberList(limit int, page int, search *User, order string) []*User {
	offset := page - 1
	if offset < 0 {
		offset = 0
	}
	byorder := "id ASC"
	if order == "-id" {
		byorder = "id DESC"
	}
	listdata := []*User{}
	session := orm.Table("user")
	if search.Id > 0 {
		session = session.And("id = ?", search.Id)
	}
	if search.Username != "" {
		session = session.And("username LIKE ?", "%"+search.Username+"%")
	}
	if search.Mobile != "" {
		session = session.And("mobile LIKE ?", "%"+search.Mobile+"%")
	}
	if search.Nickname != "" {
		session = session.And("nickname LIKE ?", "%"+search.Nickname+"%")
	}
	if search.Status != "" {
		session = session.And("status = ?", search.Status)
	}
	session.OrderBy(byorder).Limit(limit, limit*offset).Find(&listdata)
	return listdata
}

func GetMemberTotal(search *User) int64 {
	session := orm.Table("user")
	if search.Id > 0 {
		session = session.And("id = ?", search.Id)
	}
	if search.Username != "" {
		session = session.And("username LIKE ?", "%"+search.Username+"%")
	}
	if search.Mobile != "" {
		session = session.And("mobile LIKE ?", "%"+search.Mobile+"%")
	}
	if search.Nickname != "" {
		session = session.And("nickname LIKE ?", "%"+search.Nickname+"%")
	}
	if search.Status != "" {
		session = session.And("status = ?", search.Status)
	}
	total, err := session.Count(new(User))
	if err != nil {
		return 0
	}
	return total
}

// 新增
func AddMember(a *User) error {
	_, err := orm.Insert(a)
	return err
}

// 修改
func EditMember(a *User) error {
	_, err := orm.ID(a.Id).Update(a)
	return err
}

// 删除
func DelMember(id int64) int {
	outnum, _ := orm.ID(id).Delete(new(User))
	return int(outnum)
}

// 根据用户名查询（登录校验）
func SelectMemberByUsername(username string) (*User, error) {
	u := new(User)
	has, err := orm.Where("username = ?", username).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return u, nil
}

// 根据 ID 查询（积分/等级调整用）
func SelectMemberById(id int64) (*User, error) {
	u := new(User)
	has, err := orm.ID(id).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return u, nil
}
