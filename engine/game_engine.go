package engine

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"game/model"
)

type GameEngine struct {
	ResponseChan chan model.UserResponse

	startTime time.Time
	once      sync.Once

	winnerUserID atomic.Int64
	correctCount atomic.Int64
	incorrectCount atomic.Int64
}

func NewGameEngine() *GameEngine {
	return &GameEngine{
		ResponseChan: make(chan model.UserResponse, 2000),
		startTime:    time.Now(),
	}
}

func (g *GameEngine) Start() {
	for resp := range g.ResponseChan {
		if resp.Correct {
			g.correctCount.Add(1)

			// Ignore subsequent correct answers once a winner is set.
			if g.winnerUserID.Load() != 0 {
				continue
			}

			g.once.Do(func() {
				g.winnerUserID.Store(int64(resp.UserID))
				fmt.Println("Winner:", resp.UserID)
				fmt.Println("Time to winner:", time.Since(g.startTime))
			})

			continue
		}

		g.incorrectCount.Add(1)
	}
}

func (g *GameEngine) CorrectCount() int64 { return g.correctCount.Load() }
func (g *GameEngine) IncorrectCount() int64 { return g.incorrectCount.Load() }
func (g *GameEngine) WinnerUserID() int64 { return g.winnerUserID.Load() }