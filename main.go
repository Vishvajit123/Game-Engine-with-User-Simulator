package main

import (
	"fmt"
	"net/http"
	"time"

	"game/api"
	"game/engine"
	"game/simulator"
)

func waitForServer(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		r, err := http.Get("http://127.0.0.1:8080/health")
		if err == nil {
			_ = r.Body.Close()
			if r.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	return fmt.Errorf("server not ready after %s", timeout)
}

func main() {
	gameEngine := engine.NewGameEngine()
	go gameEngine.Start()

	server := api.NewServer(gameEngine)
	go server.Start()

	if err := waitForServer(2 * time.Second); err != nil {
		panic(err)
	}

	fmt.Println("Starting user simulation")
	simulator.StartSimulation(1000)

	// Give the engine a brief moment to drain the channel.
	time.Sleep(200 * time.Millisecond)

	fmt.Println("Correct answers:", gameEngine.CorrectCount())
	fmt.Println("Incorrect answers:", gameEngine.IncorrectCount())
	fmt.Println("Winner user_id:", gameEngine.WinnerUserID())
}
