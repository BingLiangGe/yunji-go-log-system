package tools

func Paging(page int, pageSize int) (int64, int64) {
	skip := (page - 1) * pageSize // 计算要跳过的文档数量
	return int64(skip), int64(pageSize)
}
