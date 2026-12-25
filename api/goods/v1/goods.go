package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GoodsItem struct {
	Id    uint    `json:"id" dc:"商品ID"`
	Name  string  `json:"name" dc:"商品名称"`
	Price float64 `json:"price" dc:"售价"`
	Stock int     `json:"stock" dc:"库存"`
}

type GoodsListReq struct {
	g.Meta `path:"/goods" method:"get" tags:"Goods" summary:"商品列表"`
}

type GoodsListRes struct {
	List  []*GoodsItem `json:"list" dc:"商品列表"`
	Total int          `json:"total" dc:"总数"`
}
