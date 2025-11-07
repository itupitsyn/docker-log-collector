package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

var MSG_MAX_LENGTH = 4000

type Request struct {
	ServiceName string
	Logs        []string
}

func main() {
	godotenv.Load()

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	b, err := bot.New(os.Getenv("TG_TOKEN"))
	if err != nil {
		panic(err)
	}

	r.POST("/logs", func(c *gin.Context) {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()

		var data Request
		if err := c.ShouldBindJSON(&data); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		text := fmt.Sprintf("# %s \n%s", data.ServiceName, strings.Join(data.Logs, "\n"))
		if utf8.RuneCountInString(text) > MSG_MAX_LENGTH {
			text = text[:MSG_MAX_LENGTH] + "..."
		}

		text = fmt.Sprintf("```\n%s\n```", text)

		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    os.Getenv("CHAT_ID"),
			Text:      text,
			ParseMode: models.ParseModeMarkdownV1,
		})

		if err != nil {
			log.Println(err)
			c.JSON(http.StatusInternalServerError, "")
			return
		}

		c.JSON(http.StatusOK, "OK")
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
