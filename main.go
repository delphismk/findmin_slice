package main

import (
	"fmt"
)

// Q1 . 以下のスライスから一番小さい数を探して出力するコードを書いてください。
func ErrHandleBC(list []int) error {
	if len(list) == 0 {
		return fmt.Errorf("empty slice")
	}
	return nil
}

func smallerChoiseIndexUse(list []int) (int, error) {
	if err := ErrHandleBC(list); err != nil {
		return 0, err
	}
	s := list[0]
	for i := 0; i < len(list); i++ {
		if s > list[i] {
			s = list[i]
		}
	}
	return s, nil
}

func smallerChoiseRangeUse(list []int) (int, error) {
	if err := ErrHandleBC(list); err != nil {
		return 0, err
	}
	s := list[0]
	for _, v := range list {
		if s > v {
			s = v
		}
	}
	return s, nil
}

func main() {
	// l := []int{100, 300, 23, 11, 23, 2, 4, 6, 4}
	l := []int{}

	answer1, err1 := smallerChoiseIndexUse(l)
	answer2, err2 := smallerChoiseRangeUse(l)
	if err1 != nil {
		fmt.Printf("Error cause in biggerChoiseIndexUse :%v\n", err1)
	}
	fmt.Println(answer1)

	if err2 != nil {
		fmt.Printf("Error cause in biggerChoiseRangeUse :%v\n", err2)
	}
	fmt.Println(answer2)
}
