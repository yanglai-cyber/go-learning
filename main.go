package main 
import"fmt"
func main(){
	wordCount := make(map[string]int)
	words :=[]string{"go","is","fun","go","is","simple"}
	for _, w := range words {
		wordCount[w]++
	}
	fmt.Println(wordCount)
}
	
	
