package main 
import"fmt"
type Person struct{
	name string
	age int
}
func main(){
	var p1 Person
	p1.name = "tom"
	p1.age = 20
	p2 := Person{
		name:"jack",
		age : 22,
	}
	fmt.Println(p1)
    fmt.Println(p2)
	fmt.Println(p1.name,p1.age)
}
	
	
