# Аггрегатор EPG

## Запуск
После сборки
```sh
bin/epg-aggregator
```

Информация о дополнительных параметрах:
```sh
bin/epg-aggregator --help
```

## Сборка, запуск и работа с данными
Все варианты взаимодействия с программой перечислены в каталоге [scripts](./scripts/README.md)

## Возможные вопросы

### Где можно посмотреть, как JSON маппится в XmlTV?
Данные получаются в [get_xmltv.go](./internal/processing/get_xmltv.go).

И форматируются в [xmltv_mapper.go](./internal/processing/xmltv_mapper.go)

### Как происходит автоудаление данных?
[autoremove.go](./internal/cron/autoremove.go)

### Где настраиваются HTTP эндпоинты?
[init.go](./internal/http/init.go)

---

## Полезные ссылки

### XMLTV
https://wiki.xmltv.org/index.php/XMLTVFormat

#### Официальный, исчерпывающий пример XMLTV
https://raw.githubusercontent.com/XMLTV/xmltv/refs/heads/master/xmltv.dtd

#### Пример XMLTV от EPG.ONE
http://epg.one/epg2.xml.gz
