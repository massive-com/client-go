package main

import (
	"os"
	"os/signal"

	massivews "github.com/massive-com/client-go/v3/websocket"
	"github.com/massive-com/client-go/v3/websocket/models"
	"github.com/sirupsen/logrus"
)

// Indices business customers open one connection per licensed feed, using
// BusinessFeed (real-time) or DelayedBusinessFeed (15-minute delayed).
//
// Feeds: IndicesCboeMain, IndicesCboeCGI, IndicesCboeFTSE, IndicesCboeMSCI,
// IndicesCboeCCCY, IndicesCboeINAV, IndicesCboeMorningstar, IndicesNasdaqGIDS,
// IndicesCMEDowJones.
func main() {
	log := logrus.New()
	log.SetLevel(logrus.DebugLevel)
	log.SetFormatter(&logrus.JSONFormatter{})
	c, err := massivews.New(massivews.Config{
		APIKey: os.Getenv("MASSIVE_API_KEY"),
		Feed:   massivews.BusinessFeed,
		Market: massivews.IndicesCMEDowJones, // wss://business.massive.com/indices/cme-dow-jones
		Log:    log,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	// Value, plus minute and second aggregates (second aggregates are real-time only)
	_ = c.Subscribe(massivews.IndexValue, "I:DJI")
	_ = c.Subscribe(massivews.IndexMinAggs, "I:DJI")
	_ = c.Subscribe(massivews.IndexSecAggs, "I:DJI")

	if err := c.Connect(); err != nil {
		log.Error(err)
		return
	}

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt)

	for {
		select {
		case <-sigint:
			return
		case <-c.Error():
			return
		case out, more := <-c.Output():
			if !more {
				return
			}
			switch out.(type) {
			case models.IndexValue:
				log.WithFields(logrus.Fields{"value": out}).Info()
			case models.EquityAgg:
				log.WithFields(logrus.Fields{"agg": out}).Info()
			default:
				log.WithFields(logrus.Fields{"unknown": out}).Info()
			}
		}
	}
}
