package processing

import (
	"encoding/json"
	"encoding/xml"
	"epg-aggregator/internal/domain"
	"log/slog"
	"time"
)

const (
	timeFormat = "20060102150405"

	xmlTvHeader = `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE tv SYSTEM "xmltv.dtd">`

	sourceInfoUrl     = "https://senta.tv"
	sourceInfoName    = "Senta EPG Aggregator"
	generatorInfoName = "Senta EPG Aggregator/1.0"
	generatorInfoUrl  = "https://senta.tv"
)

func mapToXmlTV(epgEvents []domain.EpgEvent, epgChannels []domain.EpgChannel) (string, error) {
	var tv domain.Tv

	tv.Date = *millisToXmlTvTime(time.Now().UnixMilli())
	tv.SourceInfoUrl = sourceInfoUrl
	tv.SourceInfoName = sourceInfoName
	tv.GeneratorInfoName = generatorInfoName
	tv.GeneratorInfoUrl = generatorInfoUrl

	if len(epgEvents) == 0 {
		result, err := xml.Marshal(tv)
		return xmlTvHeader + string(result), err
	}

	eventText := *epgEvents[0].Payload
	event := make(map[string]interface{})
	if err := json.Unmarshal([]byte(eventText), &event); err != nil {
		return "", err
	}

	channels := event["channels"].([]interface{})
	tv.Channel = make([]domain.Channel, 0, len(channels))
	for _, channel := range channels {
		ch := channel.(map[string]interface{})
		slog.Debug("Processing", "channel", ch)

		tv.Channel = append(tv.Channel, domain.Channel{
			ID: ch["id"].(string),
			DisplayName: []domain.DisplayName{
				{CharData: ch["name"].(string)},
			},
		})
	}

	events := event["items"].([]interface{})
	tv.Programme = make([]domain.Programme, 0, len(events))
	for _, event := range events {
		e := event.(map[string]interface{})
		slog.Debug("Processing", "event", e)

		titleJson := e["title"].(map[string]interface{})
		titles := make([]domain.Title, 0, len(titleJson))
		for language, title := range titleJson {
			titles = append(titles, domain.Title{
				Lang:     &language,
				CharData: title.(string),
			})
		}

		subtitleJson := e["subtitle"].(map[string]interface{})
		subtitleArray := make([]domain.SubTitle, 0, len(subtitleJson))
		for language, subtitle := range subtitleJson {
			subtitleArray = append(subtitleArray, domain.SubTitle{
				Lang:     language,
				CharData: subtitle.(string),
			})
		}

		tv.Programme = append(tv.Programme, domain.Programme{
			Channel:  e["channel"].(string),
			Start:    *millisToXmlTvTime(int64(e["start_ut"].(float64))),
			Stop:     millisToXmlTvTime(int64(e["stop_ut"].(float64))),
			Title:    titles,
			SubTitle: subtitleArray,
		})
	}

	result, err := xml.Marshal(tv)
	return xmlTvHeader + string(result), err
}

func millisToXmlTvTime(timestamp int64) *string {
	result := time.UnixMilli(timestamp).Format(timeFormat)
	return &result
}
