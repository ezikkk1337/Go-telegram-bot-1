package main

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/robfig/cron/v3"
	"gopkg.in/telebot.v3"
)

var cities = []string{"Novokuznetsk", "Novosibirsk"}
var chatID int64 = 7917841046

func getWeather(city string) string {
	url := fmt.Sprintf("https://wttr.in/%s?format=3", city)
	resp, err := http.Get(url)
	if err != nil {
		return "Ошибка запроса"
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return string(body)
}

func main() {
	pref := telebot.Settings{
		Token:  "8189974426:AAG-ay0xNNGtck4vElOg0Vddh3ix3tTU5D4",
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := telebot.NewBot(pref)
	if err != nil {
		fmt.Println(err)
		return
	}

	c := cron.New()

	c.AddFunc("0 9 * * *", func() {
		for _, city := range cities {
			bot.Send(&telebot.Chat{ID: chatID}, getWeather(city))
		}
	})

	c.Start()
	defer c.Stop()

	bot.Start()
}
