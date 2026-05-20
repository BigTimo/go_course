package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("hello world")

	// os.Args 包含命令行参数。os.Args[0] 是程序本身的路径/名称。
	// 如果运行 go run hello.go 时没有提供额外参数，len(os.Args) 将为 1。
	// 此时循环条件 i < 1 (因为 i 从 1 开始) 不成立，循环体不会执行。
	// 因此 s 保持为空字符串，fmt.Println(s) 将打印一个空行。
	// 若要看到内容，需在运行时提供参数，例如: go run hello.go arg1 arg2
	var s, sep string

	for i := 0; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}
	fmt.Println(os.Args)

	u := User{Name: "Tom", Age: 18}

	fmt.Println(u)

	d := &u
	fmt.Println(d)
	fmt.Println(*d)

	*d = User{Name: "Jerry", Age: 20}

	fmt.Println(u)
	u = User{Name: "b", Age: 1}

	fmt.Println(u)

	a := [5]int{0, 1, 2, 3, 4}

	for i, v := range a {
		fmt.Println(i, v)
	}
	c := cap(a)
	l := len(a)
	fmt.Println(c, l)

	b := make([]int, 5, 10)

	fmt.Print(b)

	fmt.Print(cap(b), len(b))

}

type User struct {
	Name string
	Age  int
}
