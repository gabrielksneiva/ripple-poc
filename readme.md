# ripple-poc

Prova de conceito em Go para criar, assinar e submeter transações XRPL localmente usando a testnet Ripple. O programa obtém saldo e taxa de rede, constrói a transação de pagamento, assina com a seed local e confirma a inclusão em ledger via websocket.

## O que este projeto faz

- lê secret e destino de variáveis de ambiente
- consulta `account_info` para obter sequence e saldo
- consulta `fee` para obter taxa de rede atual
- cria uma transação `Payment` XRPL
- assina localmente usando `xrpl-go`
- submete a transação para `wss://s.altnet.rippletest.net:51233`
- aguarda confirmação via websocket
- imprime saldo antes e depois, incluindo delta e detalhes de fee

## Estrutura do projeto

- `main.go` - orquestra o fluxo principal
- `xrpl/rpc.go` - chamadas RPC para `account_info`, `fee`, `submit`, consulta de saldo e sequência
- `xrpl/transaction.go` - derivação de endereço e assinatura local de transações
- `xrpl/websocket.go` - inscrição e escuta de eventos via WebSocket
- `ui/console.go` - formatação de saída no terminal
- `go.mod` / `go.sum` - dependências do projeto

## Dependências

- Go 1.25+
- github.com/Peersyst/xrpl-go v0.1.17
- github.com/gorilla/websocket v1.5.0

## Como rodar

1. Defina as variáveis de ambiente:

```bash
export XRPL_SECRET="sua_seed_aqui"
export XRPL_DESTINATION="rDestinationAddress"
```

2. Execute:

```bash
go run main.go
```

## Observações importantes

- Este projeto usa a testnet XRPL (`altnet`), não a mainnet.
- A transação é assinada localmente para evitar rejeição de `signers` remotos.
- O fluxo foi implementado para evitar castings inseguros e lidar com respostas JSON de forma segura.

## Resultado esperado

O programa deve exibir:

- endereço da carteira derivado da secret
- saldo antes da transação
- fee estimada e valor em XRP
- ID da transação submetida
- status de confirmação
- saldo final e delta do envio

## Uso

O projeto é um ponto de partida para integração com XRPL em Go, especialmente para:

- testar assinaturas offline
- automatizar pagamentos na testnet
- validar transações via websocket após submissão

---

Feito em Go com assinatura local XRPL e validação de transações via websocket.

