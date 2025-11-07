package main

import (
	"bufio"
	"slices"
	"strings"

	"bytes"
	"context"
	"encoding/json"

	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/moby/moby/client"
)

type Request struct {
	ServiceName string
	Logs        []string
}

func main() {
	log.Println("Checking")
	for {
		checkContainerLogs()
		time.Sleep(5 * time.Minute)
	}
}

func checkContainerLogs() {
	godotenv.Load()

	ctx := context.Background()
	// Создаем клиента
	cli, err := client.NewClientWithOpts(client.FromEnv)
	// проверяем на ошибку
	if err != nil {
		log.Fatal(err)
	}
	// в конце программы закрываем клиента
	defer cli.Close()

	listResult, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})

	if err != nil {
		log.Fatal(err)
	}

	now := time.Now()
	duration, _ := time.ParseDuration("-5m")
	since := now.Add(duration)

	options := client.ContainerLogsOptions{
		ShowStdout: false,
		ShowStderr: true,
		Follow:     false, // Set to true to stream logs in real-time
		Timestamps: false,
		Tail:       "all", // Or a specific number like "100" for the last 100 lines
		Since:      since.Format(time.RFC3339),
	}

	url := fmt.Sprintf("%s/logs", os.Getenv("API_URL"))
	ignoredContainers := os.Getenv("IGNORE_CONTAINERS")
	ignoredNames := strings.Split(ignoredContainers, ",")

	for _, val := range listResult.Items {
		for _, name := range val.Names {
			name = strings.TrimPrefix(name, "/")

			if slices.Contains(ignoredNames, name) {
				continue
			}

			reader, err := cli.ContainerLogs(ctx, name, options)
			if err != nil {
				log.Fatal(err)
				continue
			}
			defer reader.Close()

			scanner := bufio.NewScanner(reader)

			var lines []string
			for scanner.Scan() {
				line := scanner.Text() // Get the current line as a string
				lines = append(lines, line[8:])
			}

			if len(lines) == 0 {
				continue
			}

			data := Request{
				ServiceName: name,
				Logs:        lines,
			}

			jsonBody, err := json.Marshal(data)
			if err != nil {
				log.Fatal(err)
				continue
			}

			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
			if err != nil {
				log.Fatal(err)
				continue
			}

			log.Println(name, resp.StatusCode)
		}
	}
}
