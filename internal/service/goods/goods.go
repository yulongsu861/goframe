package goods

import (
	"context"

	"GoFrame/internal/model"
)

// 第一步先用固定数据跑通链路，第二步换成数据库查询
var mockGoods = []*model.Goods{
	{Id: 1, Name: "无线鼠标", Price: 99.00, Stock: 120},
	{Id: 2, Name: "机械键盘", Price: 329.00, Stock: 45},
	{Id: 3, Name: "显示器支架", Price: 159.00, Stock: 80},
	{Id: 4, Name: "USB-C 数据线", Price: 39.00, Stock: 300},
}

func List(ctx context.Context) (list []*model.Goods, err error) {
	return mockGoods, nil
}
