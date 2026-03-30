package config

// CategoryInfo 品类信息
type CategoryInfo struct {
	Name        string // 品类名称
	Description string // 品类描述
}

// GetCategories 返回所有支持的品类列表
func GetCategories() []CategoryInfo {
	return []CategoryInfo{
		{
			Name:        "contact",
			Description: "通讯录 — 成员查询和搜索",
		},
		{
			Name:        "doc",
			Description: "文档 — 文档/智能表格创建和管理",
		},
		{
			Name:        "meeting",
			Description: "会议 — 创建/管理/查询视频会议",
		},
		{
			Name:        "msg",
			Description: "消息 — 聊天列表、发送/接收消息、媒体下载",
		},
		{
			Name:        "schedule",
			Description: "日程 — 日程增删改查和可用性查询",
		},
		{
			Name:        "todo",
			Description: "待办事项 — 创建/查询/编辑待办项",
		},
	}
}

// IsValidCategory 检查品类是否有效
func IsValidCategory(name string) bool {
	for _, cat := range GetCategories() {
		if cat.Name == name {
			return true
		}
	}
	return false
}
