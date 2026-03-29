package xrpl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const rpcURL = "https://s.altnet.rippletest.net:51234"

// 🔁 chamada genérica RPC
func rpcCall(method string, params map[string]interface{}) (map[string]interface{}, error) {

	payload := map[string]interface{}{
		"method": method,
		"params": []map[string]interface{}{params},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(rpcURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result["result"] == nil {
		return nil, fmt.Errorf("invalid rpc response: %v", result)
	}

	return result["result"].(map[string]interface{}), nil
}

/////////////////////////////////////////////////////
// 📊 ACCOUNT
/////////////////////////////////////////////////////

func getAccountInfo(account string) (map[string]interface{}, error) {

	res, err := rpcCall("account_info", map[string]interface{}{
		"account": account,
	})
	if err != nil {
		return nil, err
	}

	data, ok := res["account_data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid account_data response")
	}

	return data, nil
}

/////////////////////////////////////////////////////
// 📚 LEDGER
/////////////////////////////////////////////////////

func getCurrentLedger() (int, error) {

	res, err := rpcCall("ledger", map[string]interface{}{
		"ledger_index": "validated",
	})
	if err != nil {
		return 0, err
	}

	ledgerIndex, ok := res["ledger_index"].(float64)
	if !ok {
		return 0, fmt.Errorf("invalid ledger_index")
	}

	return int(ledgerIndex), nil
}

/////////////////////////////////////////////////////
// 💰 FEE
/////////////////////////////////////////////////////

func GetNetworkFee() (string, error) {

	res, err := rpcCall("fee", map[string]interface{}{})
	if err != nil {
		return "", err
	}

	drops, ok := res["drops"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid fee response")
	}

	baseFee, ok := drops["base_fee"].(string)
	if !ok {
		return "", fmt.Errorf("invalid base_fee")
	}

	return baseFee, nil
}

/////////////////////////////////////////////////////
// 💳 BALANCE
/////////////////////////////////////////////////////

func GetAccountBalance(account string) (string, error) {

	data, err := getAccountInfo(account)
	if err != nil {
		return "", err
	}

	balance, ok := data["Balance"].(string)
	if !ok {
		return "", fmt.Errorf("invalid balance")
	}

	return balance, nil
}
