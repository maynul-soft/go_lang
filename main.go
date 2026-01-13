// package main

// import (
// 	"fmt"
// )

// func init() {
// 	fmt.Println("======== Pointer class ========")
// }

// type user struct {
// 	name   string
// 	age    int
// 	salary int
// }

// func main() {

// 	fmt.Printf("\n")

// 	x := 10
// 	arr := []int{1, 2, 3, 4, 7}

// 	fmt.Printf("pointer of x = %p\n", &x)
// 	fmt.Printf("This is arry ref%p\n\n\n", &arr)
// 	fmt.Printf("\n\n\n")

// 	printArry(&arr)

// 	fmt.Printf("\n\n")

// 	maynul := user{
// 		name:   "Maynul",
// 		age:    24,
// 		salary: 20000,
// 	}

// 	playWithStuck(&maynul)

// 	fmt.Printf("\n\n")

// 	fmt.Printf("this is type of list %T",arr)

// call(arr)

// arrRef := &arr
// useArrByPointer(arrRef)

// ptrX := &x
// fmt.Println("Memory address of x:", ptrX)
// fmt.Println("Value of x via pointer:", *ptrX)

// findDataFromMemoryAddress(ptrX)

// }

// func playWithStuck(user *user) {
// 	fmt.Println("Name: ", user.name)

// }

// func printArry(arr *[]int) {
// 	fmt.Printf("This is my arry pinter %p\n", arr)
// 	fmt.Printf("Type of pointer %T\n", arr)
// 	fmt.Println("this my arry from pointer", *arr)
// }

// func call(arr [3]int) {
// 	fmt.Println("Array (by value):", arr)
// }

// func findDataFromMemoryAddress(numAddr *int) {
// 	fmt.Println("Pointer to x:", numAddr)
// 	fmt.Println("Value via pointer:", *numAddr)
// }

// func useArrByPointer(ref *[3]int) {
// 	fmt.Println("Pointer to array:", ref)
// 	fmt.Println("Array via pointer:", *ref)
// }

// package main

// import (
// 	"fmt"
// )

// var y int = 3

// var user myStuck = myStuck{
// 	Name: "Maynul",
// 	Age:  24,
// }

// func add(x int) int {

// 	y = x + y

// 	return y
// }

// func sum() int {
// 	res := add(2)

// 	mul := 2 * res

// 	return mul
// }

// type myStuck struct {
// 	Name string
// 	Age  int
// }

// func main() {

// 	userlist := [3]int{1, 2, 3}

// 	fmt.Println("user list", userlist)
// 	fmt.Println("user list ", userlist[0])

// 	pinterOfx := &y

// 	fmt.Println(pinterOfx)

// 	restultOfMul := sum()

// 	fmt.Println("fisrt result", restultOfMul)
// 	fmt.Println("Second result", restultOfMul)

// 	restultOfMul2 := sum()

// 	fmt.Println("fisrt result", restultOfMul2)
// 	fmt.Println("Second result", restultOfMul2)

// 	dataFromPointer := *pinterOfx

// 	fmt.Println("This is the data of pointer \n", dataFromPointer)

// 	fmt.Printf("Type of my stuck %T", user)

// 	fmt.Println("Print name form stuck", user.Name)

// 	fmt.Println("=========")

// 	printArryByloop(&userlist)

// }

// func printArryByloop(arryAdds *[3]int) {
// 	fmt.Println(arryAdds)
// 	for i := range arryAdds {
// 		fmt.Printf("This is index %d this is value %d\n", i, arryAdds[i])
// 	}

// }
// package main

// import (
// 	"fmt"
// 	"time"
// )

// func add(x int, y int) {
// 	fmt.Println("This is result", x+y)
// }

// func main() {

// 	add(2, 3)
// 	add(3, 5)
// 	go add(4, 6)

// 	time.Sleep(4 * time.Second)

// }

package main

func main() {

}
