# Аггрегатор EPG

## Сборка
```sh
bash scripts/build.sh
```

## Запуск
```sh
bin/epg-aggregator
```

## Отправить тестовое событие
```sh
bash scripts/send_events.sh
```

## Получить XmlTV
```sh
bash scripts/get_xmltv.sh
```

---

## Возможные вопросы

### Где можно посмотреть, как JSON маппится в XmlTV?
В [xmltv_mapper.go](./internal/processing/xmltv_mapper.go)

---

## Полезные ссылки

### XMLTV
https://wiki.xmltv.org/index.php/XMLTVFormat

https://raw.githubusercontent.com/XMLTV/xmltv/refs/heads/master/xmltv.dtd
