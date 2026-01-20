curl \
    --verbose \
    --data @./assets/example_events/event_1.json \
    --request PUT \
    http://localhost:5000

curl \
    --verbose \
    --data @./assets/example_events/event_2.json \
    --request PUT \
    http://localhost:5000
