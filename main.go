package main 
import"fmt"
func findMax(nums[]int)int{
	maxVal:=nums[0]
 for _, v :=range nums{
	if v > maxVal{
		maxVal = v
	}
 }
 return maxVal
}
func main(){
	data := []int{10,50,20,8,33}
	result := findMax(data)
	fmt.Println("最大值是；",result)
}
