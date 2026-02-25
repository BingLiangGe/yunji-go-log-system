package tools

import "math"

// 计算距离（单位：公里）
func CalculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	radius := 6371.0 // 地球半径（单位：公里）
	dLat := DegToRad(lat2 - lat1)
	dLng := DegToRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(DegToRad(lat1))*math.Cos(DegToRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := radius * c

	return distance
}

// 将角度转换为弧度
func DegToRad(deg float64) float64 {
	return deg * (math.Pi / 180)
}
