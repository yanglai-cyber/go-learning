package main 
import"fmt"
func main(){
	score := make(map[string]int)
	score["zhangsan"] = 88
	score["lisi"] = 95
	val,ok:= score["wangwu"]
	if ok {
		fmt.Println("找到了,分数;",val)
	}else{
		fmt.Println("没有找到wangwu")
	}
	delete(score,"zhangsan")
	fmt.Println(score)
}
	
	
