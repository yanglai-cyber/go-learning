package main 
import"fmt"
func main(){
	nums :=[]int{10,20,30}
	nums = append(nums, 40,50)
	sum :=0
	for _, value := range nums {
		fmt.Println(value)
		sum += value 
	}
	fmt.Println("总和:",sum)
} 