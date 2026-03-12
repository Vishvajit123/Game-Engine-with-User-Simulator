package simulator

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"net"
	"net/http"
	"sync"
	"time"

	"game/model"
)

func StartSimulation(n int) {
	rand.Seed(time.Now().UnixNano())

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	var wg sync.WaitGroup

	for i := 1; i <= n; i++ {
		wg.Add(1)

		go func(userID int) {
			defer wg.Done()

			delay := rand.Intn(991) + 10 // 10-1000ms
			time.Sleep(time.Duration(delay) * time.Millisecond)

			resp := model.UserResponse{
				UserID:  userID,
				Correct: rand.Intn(2) == 1,
			}

			data, err := json.Marshal(resp)
			if err != nil {
				log.Printf("marshal failed: %v", err)
				return
			}

			var lastErr error
			for attempt := 0; attempt < 5; attempt++ {
				r, err := client.Post(
					"http://127.0.0.1:8080/submit",
					"application/json",
					bytes.NewBuffer(data),
				)
				if err == nil {
					_ = r.Body.Close()
					return
				}

				lastErr = err
				// Under high fan-out on Windows, connection bursts can briefly get refused.
				// Retry quickly to keep the simulation stable.
				var netErr net.Error
				if errors.As(err, &netErr) {
					time.Sleep(time.Duration(15*(attempt+1)) * time.Millisecond)
					continue
				}
				time.Sleep(time.Duration(15*(attempt+1)) * time.Millisecond)
			}

			log.Printf("post failed (user %d): %v", userID, lastErr)
		}(i)
	}
	wg.Wait()
}