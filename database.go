package main

type Box struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Quantity    int     `json:"quantity"`
	LiesInBox   bool    `json:"liesInBox"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}



type ListBox struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	LiesInBox bool   `json:"liesInBox"`
}

