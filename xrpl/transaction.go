package xrpl

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func SubmitTransaction(txBlob string) (map[string]interface{}, error) {

	payload := map[string]interface{}{
		"method": "submit",
		"params": []map[string]interface{}{
			{
				"tx_blob": txBlob,
			},
		},
	}

	body, _ := json.Marshal(payload)

	resp, err := http.Post("https://s.altnet.rippletest.net:51234/", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	res := result["result"].(map[string]interface{})

	return res, nil
}
