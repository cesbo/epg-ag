package processing

import (
	"encoding/xml"
	"epg-aggregator/internal/domain"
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

func mapToXmlTV(events []domain.EpgEvent, channels []domain.EpgChannel) (string, error) {
	var tv domain.Tv

	tv.Date = *millisToXmlTvTime(time.Now().UnixMilli())
	tv.SourceInfoUrl = sourceInfoUrl
	tv.SourceInfoName = sourceInfoName
	tv.GeneratorInfoName = generatorInfoName
	tv.GeneratorInfoUrl = generatorInfoUrl

	tv.Channel = make([]domain.Channel, 0, len(channels))
	for _, channel := range channels {
		tv.Channel = append(tv.Channel, domain.Channel{
			ID: channel.Id,
			DisplayName: []domain.DisplayName{
				{CharData: channel.Name},
			},
		})
	}

	tv.Programme = make([]domain.Programme, 0, len(events))
	for _, event := range events {
		tv.Programme = append(tv.Programme, domain.Programme{
			Channel: event.Channel,
			Start:   *millisToXmlTvTime(event.StartUt),
			Stop:    millisToXmlTvTime(event.StopUt),
		})
	}

	result, err := xml.Marshal(tv)
	return xmlTvHeader + string(result), err
}

func millisToXmlTvTime(timestamp int64) *string {
	result := time.UnixMilli(timestamp).Format(timeFormat)
	return &result
}
