package main 
import"fmt"
func main(){
	socre := make(map[string]int)
	socre["zhangsan"] = 88
	socre["lisi"] = 95
	fmt.Println("lisi的分数",socre["lisi"])
	for k,v :=range socre {
		fmt.Println("敏智：",k,"分数；",v)
	}
}
