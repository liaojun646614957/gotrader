package types

import "testing"

func TestOrderSize(t *testing.T) {
	cases := []struct {
		name      string
		instID    string
		instType  InstType
		baseQty   float64
		wantSize  float64
		wantKnown bool
	}{
		// 0.3/0.1、0.6/0.1、0.7/0.1 在浮点里都略小于整数，int() 截断会少 1 张。
		{"ETH 0.3 = 3 张", "ETH-USDT-SWAP", InstSwap, 0.3, 3, true},
		{"ETH 0.6 = 6 张", "ETH-USDT-SWAP", InstSwap, 0.6, 6, true},
		{"ETH 0.7 = 7 张", "ETH-USDT-SWAP", InstSwap, 0.7, 7, true},
		{"ETH 0.388 向下取整 3 张", "ETH-USDT-SWAP", InstSwap, 0.388, 3, true},
		{"ETH 不足 1 张返回 0", "ETH-USDT-SWAP", InstSwap, 0.09, 0, true},
		{"BTC 0.03 = 3 张", "BTC-USDT-SWAP", InstSwap, 0.03, 3, true},
		{"交割合约同样按面值换算", "ETH-USDT-SWAP", InstFutures, 0.3, 3, true},
		{"现货原样返回", "ETH-USDT", InstSpot, 0.388, 0.388, true},
		{"未登记合约退化为基础币数量", "FOO-USDT-SWAP", InstSwap, 0.388, 0.388, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			size, known := OrderSize(c.instID, c.instType, c.baseQty)
			if size != c.wantSize || known != c.wantKnown {
				t.Fatalf("OrderSize(%s, %s, %v) = (%v, %v), want (%v, %v)",
					c.instID, c.instType, c.baseQty, size, known, c.wantSize, c.wantKnown)
			}
		})
	}
}

// 持仓由张数换回基础币（3 × 0.1 = 0.30000000000000004）后再换回张数，必须还是原张数。
// 否则 ReduceOnly 平仓会少平 1 张，残留旧方向仓位。
func TestOrderSize_RoundTrip(t *testing.T) {
	for contracts := 1.0; contracts <= 100; contracts++ {
		ct, _ := CtVal("ETH-USDT-SWAP")
		size, _ := OrderSize("ETH-USDT-SWAP", InstSwap, contracts*ct)
		if size != contracts {
			t.Fatalf("%v 张 → %v ETH → %v 张", contracts, contracts*ct, size)
		}
	}
}
