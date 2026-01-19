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
	event := make(map[string]any)
	if err := json.Unmarshal([]byte(eventText), &event); err != nil {
		return "", err
	}

	channels := event["channels"].([]any)
	tv.Channel = make([]domain.Channel, 0, len(channels))
	for _, ch := range channels {
		channel := ch.(map[string]any)
		slog.Debug("Processing", "channel", channel)

		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel["id"].(string),
			DisplayName: []domain.DisplayName{
				{CharData: channel["name"].(string)},
			},
		})
	}

	events := event["items"].([]any)
	tv.Programme = make([]domain.Programme, 0, len(events))
	for _, e := range events {
		event := e.(map[string]any)
		slog.Debug("Processing", "event", event)

		tv.Programme = append(tv.Programme, domain.Programme{
			Channel:  event["channel"].(string),
			Start:    *millisToXmlTvTime(int64(event["start_ut"].(float64))),
			Stop:     millisToXmlTvTime(int64(event["stop_ut"].(float64))),
			Title:    programmeTitle(event),
			SubTitle: programmeSubtitle(event),
		})
	}

	result, err := xml.Marshal(tv)
	return xmlTvHeader + string(result), err
}

func programmeTitle(event map[string]any) []domain.Title {
	titleJson := event["title"].(map[string]any)
	titles := make([]domain.Title, 0, len(titleJson))
	for language, title := range titleJson {
		titles = append(titles, domain.Title{
			Lang:     &language,
			CharData: title.(string),
		})
	}
	return titles
}

func programmeSubtitle(event map[string]any) []domain.SubTitle {
	subtitleJson := event["subtitle"].(map[string]any)
	subtitleArray := make([]domain.SubTitle, 0, len(subtitleJson))
	for language, subtitle := range subtitleJson {
		subtitleArray = append(subtitleArray, domain.SubTitle{
			Lang:     language,
			CharData: subtitle.(string),
		})
	}
	return subtitleArray
}

func millisToXmlTvTime(timestamp int64) *string {
	result := time.UnixMilli(timestamp).Format(timeFormat)
	return &result
}
