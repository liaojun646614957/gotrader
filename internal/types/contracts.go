package types

import "math"

// swapCtVal OKX 永续合约面值。1 张 = ctVal 个基础币。
//
// 这是个静态快照。OKX 偶尔会改面值，漏配的标的会退化成 1:1。
// 策略判断“要不要调仓”和下单换算都必须走这里，否则基础币数量过了阈值、
// 取整后张数却没变，会出现平 3 张再开 3 张的空操作。
var swapCtVal = map[string]float64{
	"BTC-USDT-SWAP":   0.01,
	"ETH-USDT-SWAP":   0.1,
	"SOL-USDT-SWAP":   1.0,
	"DOGE-USDT-SWAP":  1000.0,
	"XRP-USDT-SWAP":   100.0,
	"BNB-USDT-SWAP":   0.01,
	"LTC-USDT-SWAP":   1.0,
	"BCH-USDT-SWAP":   0.1,
	"ADA-USDT-SWAP":   100.0,
	"AVAX-USDT-SWAP":  1.0,
	"MATIC-USDT-SWAP": 10.0,
	"TRX-USDT-SWAP":   1000.0,
}

// CtVal 返回合约面值。现货或未登记的合约 ok=false，调用方按 1:1 退化。
func CtVal(instID string) (float64, bool) {
	ct, ok := swapCtVal[instID]
	return ct, ok
}

// OrderSize 把基础币数量换成交易所实际接受的下单数量。
// 合约按面值向下取整到整数张；不足 1 张返回 0。现货原样返回。
// known=false 表示面值表没有该合约，size 退化为 baseQty。
func OrderSize(instID string, instType InstType, baseQty float64) (size float64, known bool) {
	if instType != InstSwap && instType != InstFutures {
		return baseQty, true
	}
	ct, ok := swapCtVal[instID]
	if !ok {
		return baseQty, false
	}
	// 0.3/0.1 在浮点里是 2.9999999999999996。直接截断会少 1 张，
	// 于是 0.300 和 0.388 被看成 2 张和 3 张，空平开又回来了。
	contracts := math.Floor(baseQty/ct + 1e-8)
	if contracts < 1 {
		return 0, true
	}
	return contracts, true
}
