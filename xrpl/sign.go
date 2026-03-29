package xrpl

import (
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

// 🔐 SignTransaction - assinatura OFFLINE real
func SignTransaction(
	secret string,
	destination string,
	fee string,
	amount string,
) (string, string, error) {

	// 🔐 wallet
	w, err := wallet.FromSecret(secret)
	if err != nil {
		return "", "", err
	}

	account := w.ClassicAddress.String()

	// 📡 sequence
	accountInfo, err := getAccountInfo(account)
	if err != nil {
		return "", "", err
	}

	sequence := int(accountInfo["Sequence"].(float64))

	// 📡 ledger atual
	ledgerIndex, err := getCurrentLedger()
	if err != nil {
		return "", "", err
	}

	// 🧠 janela segura
	lastLedger := ledgerIndex + 1000

	// 🧾 TX
	tx := map[string]interface{}{
		"TransactionType":    "Payment",
		"Account":            account,
		"Destination":        destination,
		"Amount":             amount,
		"Fee":                fee,
		"Sequence":           sequence,
		"LastLedgerSequence": lastLedger,
	}

	// 🔐 assinatura OFFLINE (AQUI é o segredo)
	txBlob, txHash, err := w.Sign(tx)
	if err != nil {
		return "", "", err
	}

	return txBlob, txHash, nil
}
