package main 
import"fmt"
type Person struct{
	name string
	age int
}
func(p Person)SayHello(){
	fmt.Println("你好，我是",p.name,",今年",p.age,"岁")
}
func main(){
	p :=Person{
		name:"tom",
		age:20,
	}
	p.SayHello()
}	
	
