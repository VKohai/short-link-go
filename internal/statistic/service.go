package statistic

import (
	"log"

	"github.com/vkohai/short-link/pkg/di"
	"github.com/vkohai/short-link/pkg/event"
)

type Service struct {
	eventBus event.EventBus
	repos    di.IStatsRepository
}

func NewService(repos di.IStatsRepository, eventBus event.EventBus) *Service {
	return &Service{
		eventBus: eventBus,
		repos:    repos,
	}
}

func (s *Service) AddClick() {
	for msg := range s.eventBus.Subscribe() {
		switch msg.Type {
		case event.LinkVisistedEvent:
			if linkId, ok := msg.Data.(uint); !ok {
				log.Fatalln("Bad LinkVisistedEvent Data: ", msg.Data)
			} else {
				s.repos.AddClick(linkId)
			}
		}
	}
}
