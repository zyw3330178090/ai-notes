package service

import (
	"fmt"
	"math/rand"
	"time"

	"ainotes/internal/model"

	"gorm.io/gorm"
)

// NicknameGenerator 昵称生成器
type NicknameGenerator struct {
	adjectives []string
	nouns      []string
}

// NewNicknameGenerator 创建昵称生成器
func NewNicknameGenerator() *NicknameGenerator {
	return &NicknameGenerator{
		adjectives: []string{
			"快乐的", "聪明的", "勇敢的", "温柔的", "活泼的", "可爱的", "机智的", "善良的",
			"优雅的", "热情的", "冷静的", "神秘的", "阳光的", "温暖的", "清新的", "独特的",
			"有趣的", "友好的", "真诚的", "乐观的", "积极的", "创新的", "专注的", "耐心的",
			"细心的", "负责的", "独立的", "自信的", "谦虚的", "宽容的", "坚强的", "灵活的",
		},
		nouns: []string{
			"熊猫", "猫咪", "小狗", "兔子", "小鸟", "蝴蝶", "海豚", "小鹿",
			"星星", "月亮", "太阳", "花朵", "树叶", "彩虹", "雪花", "云朵",
			"山峰", "海洋", "森林", "草原", "沙漠", "河流", "湖泊", "瀑布",
			"宝石", "珍珠", "钻石", "水晶", "黄金", "白银", "青铜", "玉石",
			"学者", "作家", "画家", "音乐家", "诗人", "探险家", "科学家", "工程师",
			"梦想家", "思考者", "观察者", "创造者", "探索者", "发现者", "学习者", "实践者",
		},
	}
}

// GenerateNickname 生成随机昵称
func (g *NicknameGenerator) GenerateNickname() string {
	rand.Seed(time.Now().UnixNano())

	adj := g.adjectives[rand.Intn(len(g.adjectives))]
	noun := g.nouns[rand.Intn(len(g.nouns))]

	return adj + noun
}

// GenerateNicknameWithNumber 生成带数字的昵称（避免重复）
func (g *NicknameGenerator) GenerateNicknameWithNumber() string {
	baseNickname := g.GenerateNickname()
	number := rand.Intn(9999) + 1
	return fmt.Sprintf("%s%d", baseNickname, number)
}

// GenerateUniqueNickname 生成唯一昵称（检查数据库中是否已存在）
func (g *NicknameGenerator) GenerateUniqueNickname(db *gorm.DB) string {
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		nickname := g.GenerateNicknameWithNumber()

		// 检查昵称是否已存在
		var count int64
		if err := db.Model(&model.User{}).Where("username = ?", nickname).Count(&count).Error; err != nil {
			// 如果查询出错，直接返回生成的昵称
			return nickname
		}

		if count == 0 {
			return nickname
		}
	}

	// 如果多次尝试都失败，使用时间戳生成唯一昵称
	timestamp := time.Now().Unix()
	return fmt.Sprintf("用户%d", timestamp)
}
