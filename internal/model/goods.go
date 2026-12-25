package model

// Goods 商品业务模型（暂用内存数据，后续对应数据库 goods 表）
type Goods struct {
	Id    uint
	Name  string
	Price float64
	Stock int
}
