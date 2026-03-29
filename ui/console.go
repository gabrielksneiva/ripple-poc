package ui

import (
	"fmt"
	"strconv"
)

func FormatDropsAsXRP(drops string) string {
	value, err := strconv.ParseUint(drops, 10, 64)
	if err != nil {
		return drops + " drops"
	}

	whole := value / 1000000
	frac := value % 1000000
	return fmt.Sprintf("%d.%06d XRP (%s drops)", whole, frac, drops)
}

func FormatBalanceDelta(before, after string) string {
	b, err1 := strconv.ParseInt(before, 10, 64)
	a, err2 := strconv.ParseInt(after, 10, 64)
	if err1 != nil || err2 != nil {
		return "n/a"
	}

	delta := a - b
	prefix := "+"
	if delta < 0 {
		prefix = "-"
		delta = -delta
	}

	whole := delta / 1000000
	frac := delta % 1000000
	return fmt.Sprintf("%s%d.%06d XRP (%d drops)", prefix, whole, frac, delta)
}

func PrintAccountBalance(title, account, balance string) {
	fmt.Println(title)
	fmt.Printf("  Account: %s\n", account)
	fmt.Printf("  Balance: %s\n", FormatDropsAsXRP(balance))
}

func PrintTransactionPreparation(account, destination, amount, fee, fromBefore, destBefore string) {
	fmt.Println("========================================")
	fmt.Println("📌 Preparando transação")
	fmt.Printf("From:        %s\n", account)
	fmt.Printf("Destination: %s\n", destination)
	fmt.Printf("Amount:      %s\n", FormatDropsAsXRP(amount))
	fmt.Printf("Fee estimate: %s\n", FormatDropsAsXRP(fee))
	fmt.Println("----------------------------------------")
	PrintAccountBalance("Sender before:", account, fromBefore)
	PrintAccountBalance("Destination before:", destination, destBefore)
	fmt.Println("========================================")
}

func PrintSubmitResult(result map[string]interface{}) {
	fmt.Println("📡 Submit result:")
	fmt.Printf("  accepted: %v\n", result["accepted"])
	fmt.Printf("  engine_result: %v\n", result["engine_result"])
	fmt.Printf("  engine_message: %v\n", result["engine_result_message"])
	if txJson, ok := result["tx_json"].(map[string]interface{}); ok {
		fmt.Printf("  tx fee: %v\n", txJson["Fee"])
		fmt.Printf("  tx sequence: %v\n", txJson["Sequence"])
	}
}

func PrintFinalSummary(fromBefore, fromAfter, destBefore, destAfter, fee string) {
	fmt.Println("========================================")
	PrintAccountBalance("Sender after:", "", fromAfter)
	PrintAccountBalance("Destination after:", "", destAfter)
	fmt.Println("----------------------------------------")
	fmt.Printf("Sender delta: %s\n", FormatBalanceDelta(fromBefore, fromAfter))
	fmt.Printf("Destination delta: %s\n", FormatBalanceDelta(destBefore, destAfter))
	fmt.Printf("Fee paid: %s\n", FormatDropsAsXRP(fee))
	fmt.Println("🏁 Finalizado")
}
