package main 
import"fmt"
func sumNums(arr[]int)int{
	sum:= 0
	for _, v:=range arr{
		sum += v
	}
	return sum
}
func main(){
	data :=[]int{10,20,30,40,50}
	total := sumNums(data)
	fmt.Println("总和 =",total)
}
