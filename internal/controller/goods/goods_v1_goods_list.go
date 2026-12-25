package goods

import (
	"context"

	"GoFrame/api/goods/v1"
	serviceGoods "GoFrame/internal/service/goods"
)

func (c *ControllerV1) GoodsList(ctx context.Context, req *v1.GoodsListReq) (res *v1.GoodsListRes, err error) {
	list, err := serviceGoods.List(ctx)
	if err != nil {
		return nil, err
	}
	res = &v1.GoodsListRes{Total: len(list)}
	for _, item := range list {
		res.List = append(res.List, &v1.GoodsItem{
			Id:    item.Id,
			Name:  item.Name,
			Price: item.Price,
			Stock: item.Stock,
		})
	}
	return res, nil
}
