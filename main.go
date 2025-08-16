package main

import "fmt"


func main() {
	// for i := 0; i <= 5; i++{
	// 	fmt.Printf("Hello %d\n", i)
	// }


	// for {
	// 	fmt.Println("Loop")
	// }


	// for i := 0; i <= 100; i++{
	// 	if i % 2 == 0 {
	// 		fmt.Println(i)
	// 	}
	//  }


	// for i := 1; i <= 100; i++{
	// 	if i == 50 {
	// 		break
	// 	}
	//  	fmt.Println(i)
	//  }

 //cycle while:
    // i := 0
	// for i < 5 {
	// 	fmt.Println(i)
	// 	i++
	// 	}
	// }


	// nums := []int{1,2,3,4,5}
	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// }


	matrix := [][]int{{1,2,3}, {4,5,6}, {7,8,9}}

	for _, row := range matrix {
		for _, col := range row {
			fmt.Printf("%d ", col)
		}
		fmt.Println()
	}

}