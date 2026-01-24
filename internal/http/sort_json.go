package transport_http

import "encoding/json"

func jsonWithSortedFields(originalJson []byte) ([]byte, error) {
	dataInJson := make(map[string]any)
	if err := json.Unmarshal(originalJson, &dataInJson); err != nil {
		return nil, err
	}
	return json.Marshal(dataInJson)
}
