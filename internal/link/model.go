package link

import (
	"math/rand"

	"github.com/vkohai/short-link/internal/statistic"

	"gorm.io/gorm"
)

type Link struct {
	gorm.Model
	Url   string           `json:"url"`
	Hash  string           `json:"hash" gorm:"uniqueIndex"`
	Stats []statistic.Stat `json:"stats" gorm:"constratints:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

func NewLink(url string) *Link {
	return &Link{
		Url:  url,
		Hash: RandStringRules(6),
	}
}

var letterRunes = []rune("abcdefghijklmnoprstuvwxyzABCDEFGHIJKLMNOPRSTUVWXYZ")

func RandStringRules(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func (link *Link) GenerateHash() {
	link.Hash = RandStringRules(6)
}
