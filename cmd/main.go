package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/mukul-work/Conveyor/internal/db"
	"github.com/mukul-work/Conveyor/internal/dbgen"
	"github.com/mukul-work/Conveyor/internal/handler"
)

func worker(id int, queue <-chan dbgen.Job) {
	for job := range queue {
		fmt.Printf("Worker %d picked Job %d\n", id, job.ID)
		err := process(job)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("Worker %d completed Job %d\n\n", id, job.ID)
	}
}

func process(job dbgen.Job) error {
	job.Attempts++
	fmt.Printf("Attempt no. : %d\n", job.Attempts)
	if job.MaxAttempts < job.Attempts {
		return errors.New("Job removed from queue\n")
	}
	if job.ID == "2" {
		return errors.New("Job failed\n")
	}

	return nil
}

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load the environment variables")
		return
	}

	pool, err := db.Connect(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	queue := make(chan dbgen.Job, 10)
	h := handler.NewHandlerService(queue)

	// start 4 workers
	for i := 0; i < 4; i++ {
		go worker(i, queue)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/create", h.PostJob)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)

}
