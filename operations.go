package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// функция добавления
func AddToBox(c *gin.Context) {
	var data Box //переменная для сохранения данных, которые передал клиент
	if err := c.ShouldBind(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"Ошибка": "неверный формат данных: " + err.Error(),
		}) //перобразование JSON данных клиента в обычный формат
	}
	//елси длина inBox больше нуля то последнему ID добавляется 1
	if len(inBox) > 0 {
		data.ID = inBox[len(inBox)-1].ID + 1
	} else { //если длина inBox == 0 то ID = 1
		data.ID = 1
	}
	//добавить срез data в структуру из срезов inBox
	inBox = append(inBox, data)

}
