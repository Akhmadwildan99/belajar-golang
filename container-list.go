package main

import (
	"container/list"
	"fmt"
)

func main() {
	listData := list.New()
	akhmad := listData.PushBack("Akhmad")
	widlan := listData.PushBack("Wildan")
	listData.PushBack("Aliful")
	listData.PushBack("Arya")

	listData.InsertBefore("Aril", widlan)
	listData.InsertAfter("Sukarni", akhmad)

	for e := listData.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}