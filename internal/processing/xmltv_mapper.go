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

	sourceInfoUrl     = "https://cesbo.com"
	sourceInfoName    = "Cesbo EPG Aggregator"
	generatorInfoName = "Cesbo EPG Aggregator/1.0"
	generatorInfoUrl  = "https://cesbo.com"
)

func mapToXmlTV(epgEvents []domain.EpgEvent, epgChannels []domain.EpgChannel) (string, error) {
	var tv domain.Tv

	tv.Date = *millisToXmlTvTime(time.Now().Unix())
	tv.SourceInfoUrl = sourceInfoUrl
	tv.SourceInfoName = sourceInfoName
	tv.GeneratorInfoName = generatorInfoName
	tv.GeneratorInfoUrl = generatorInfoUrl

	if len(epgEvents) == 0 {
		result, err := xml.Marshal(tv)
		return xmlTvHeader + string(result), err
	}

	tv.Channel = make([]domain.Channel, 0, len(epgChannels))
	for _, channel := range epgChannels {
		slog.Debug("processing", "channel", channel)

		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel.Id,
			DisplayName: []domain.DisplayName{
				{CharData: channel.Name},
			},
		})
	}
	slog.Debug("channels are processed")

	tv.Programme = make([]domain.Programme, 0, len(epgEvents))
	for _, e := range epgEvents {
		eventText := *e.Payload
		slog.Debug("processing", "event", e, "event json", eventText)
		event := make(map[string]any)
		if err := json.Unmarshal([]byte(eventText), &event); err != nil {
			return "", err
		}

		tv.Programme = append(tv.Programme, domain.Programme{
			Channel:  e.Channel,
			Start:    *millisToXmlTvTime(e.StartUt),
			Stop:     millisToXmlTvTime(e.StopUt),
			Title:    programmeTitle(event),
			SubTitle: programmeSubtitle(event),
		})
	}

	slog.Debug("events are processed")

	result, err := xml.Marshal(tv)
	return xmlTvHeader + string(result), err
}

func programmeTitle(event map[string]any) []domain.Title {
	eventTitle := event["title"]
	if eventTitle == nil {
		return []domain.Title{}
	}
	titleJson := eventTitle.(map[string]any)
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
	eventSubtitle := event["subtitle"]
	if eventSubtitle == nil {
		return []domain.SubTitle{}
	}
	subtitleJson := eventSubtitle.(map[string]any)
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
	result := time.Unix(timestamp, 0).Format(timeFormat)
	return &result
}
