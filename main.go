package main

import (
	"github.com/gin-gonic/gin"
)

var inBox []Box

func main() {

	r := gin.Default()
	r.GET("/box")            //показать весь ящик
	r.GET("/box/id")         //показать элемент из ящика (по id)
	r.POST("/box", AddToBox) //добаавить элемент в ящик
	r.DELETE("/box/id")      //удалить элемент из ящика (по id)

	r.Run()
}
