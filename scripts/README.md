# Каталог скриптов
Часто выполняемые действия сохранены в скрипты. Для простоты и удобства.

Shell сниппеты выполняются из корня репозитория.

## Сборка
[build.sh](./build.sh)
```sh
bash scripts/build.sh
```

## Отправить события
[send_events.sh](./send_events.sh)
```sh
bash scripts/send_events.sh
```

или

PUT запрос на http://localhost:5000, JSON событий в body запроса

## Получить EPG
[get_xmltv.sh](./get_xmltv.sh)
```sh
bash scripts/get_xmltv.sh
```

или

GET запрос на http://localhost:5000/epg.xml
