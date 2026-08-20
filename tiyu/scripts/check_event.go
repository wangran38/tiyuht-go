package main

import (
	"fmt"
	"tiyu/models"
)

func main() {
	var rules []models.Authrule
	models.GetOrm().Where("title LIKE ?", "%赛事%").Find(&rules)
	
	fmt.Println("赛事相关菜单：")
	for _, r := range rules {
		fmt.Printf("  ID:%d PID:%d Title:%s Pathname:%s Component:%s Status:%s\n", 
			r.Id, r.Pid, r.Title, r.Pathname, r.Component, r.Status)
	}
}
