package models

//城市后端模型
import (
	"errors"

	_ "github.com/go-sql-driver/mysql"
)

type City struct {
	Id        int64
	Pid       int
	Shortname string `xorm:"varchar(200)" json:"shortname"`
	Name      string `xorm:"varchar(200)" json:"name"`
	Mergename string `xorm:"varchar(200)" json:"mergename"`
	Level     int    `json:"status" xorm:"not null default 1 comment('层级 0 1 2 省市区县') TINYINT"`
	Pinyin    string `xorm:"varchar(200)" json:"pingyin"`
	Code      string `xorm:"varchar(200)" json:"code"`
	Zip       string `xorm:"varchar(200)" json:"zip"`
	First     string `xorm:"varchar(200)" json:"first"`
	Lng       string `xorm:"varchar(200)" json:"lng"`
	Lat       string `xorm:"varchar(200)" json:"lat"`
}

func (a *City) TableName() string {
	return "area"
}

//根据用户名密码查询用户
func SelectBycityid(Id int) (*City, error) {
	a := new(City)
	has, err := orm.Where("id = ?", Id).Get(a)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("暂无此条数据！")
	}
	return a, nil

}

// 分页列表：limit 每页条数，page 页码（从1开始），search 按名称模糊匹配，order 排序
func GetCityList(limit int, page int, search string, order string) []*City {
	offset := page - 1
	if offset < 0 {
		offset = 0
	}
	byorder := "id ASC"
	if order == "-id" {
		byorder = "id DESC"
	}
	listdata := []*City{}
	orm.Table("area").
		Where("name like ?", "%"+search+"%").
		OrderBy(byorder).
		Limit(limit, limit*offset).
		Find(&listdata)
	return listdata
}

func GetCityTotal(search string) int64 {
	a := new(City)
	total, err := orm.Cols("id", "name").Where("name like ?", "%"+search+"%").Count(a)
	if err != nil {
		return 0
	}
	return total
}

// 新增地区
func AddCity(a *City) error {
	_, err := orm.Insert(a)
	return err
}

// 修改地区
func EditCity(a *City) error {
	_, err := orm.ID(a.Id).Update(a)
	return err
}

// 删除地区
func DelCity(id int64) int {
	a := new(City)
	outnum, _ := orm.ID(id).Delete(a)
	return int(outnum)
}

//add
