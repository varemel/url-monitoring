package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"gopkg.in/telebot.v4"
)

type config struct {
	ChatId                  string `env:"CHAT_ID"`
	Token                   string `env:"TOKEN"`
	CheckEveryNSeconds      uint   `env:"CHECK_EVERY_N_SECONDS" envDefault:"60"`
	NotifyFailedNTimesInRow uint   `env:"NOTIFY_FAILED_N_TIMES_IN_ROW" envDefault:"3"`
	Url                     string `env:"URL"`
	UserAgent               string `env:"USER_AGENT" envDefault:"Url monitoring"`
}

func main() {

	var cfg config
	if err := env.Parse(&cfg); err != nil {
		log.Fatal(err)
		return
	}

	// documentation - https://github.com/tucnak/telebot
	pref := telebot.Settings{
		Token: cfg.Token,
	}

	bot, err := telebot.NewBot(pref)
	if err != nil {
		log.Fatal(err)
		return
	}

	var errorsInRow uint = 0
	var isNotified = false

	Log("Monitoring "+cfg.Url, "")

	client := &http.Client{}
	req, err := http.NewRequest("GET", cfg.Url, nil)
	if err != nil {
		log.Fatal(err)
		return
	}
	req.Header.Add("User-Agent", cfg.UserAgent)

	for {

		resp, err := client.Do(req)

		if err != nil || resp.StatusCode/200 != 1 {
			errorsInRow++

			var errorMsg string
			if err != nil {
				errorMsg = "Error: " + err.Error()
			} else {
				errorMsg = "Response HTTP Code = " + strconv.Itoa(resp.StatusCode)
			}

			Log(errorMsg, "[ERROR] ")
			if errorsInRow >= cfg.NotifyFailedNTimesInRow && !isNotified {
				msg := "❌ Offline!\n" + cfg.Url + "\n" + errorMsg
				if err := notify(bot, cfg, msg); err == nil {
					isNotified = true
				}
			}
		} else {
			errorsInRow = 0

			if isNotified {
				isNotified = false
				Log("OK", "")
				msg := "✅ Online!\n" + cfg.Url
				_ = notify(bot, cfg, msg)
			}
		}
		time.Sleep(time.Duration(cfg.CheckEveryNSeconds) * time.Second)
	}
}

func Log(msg string, prefix string) {
	l := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	l.Println(prefix + msg)
}
func notify(bot *telebot.Bot, cfg config, msg string) error {
	chatIds := strings.Split(cfg.ChatId, ",")
	for _, chatId := range chatIds {
		id, err := strconv.ParseInt(chatId, 10, 64)
		if err != nil {
			return err
		}
		user := telebot.Chat{
			ID: id,
		}
		_, err = bot.Send(&user, msg)
		if err != nil {
			return err
		}
	}
	return nil
}
